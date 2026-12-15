package gx_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/apierrors"
	ix "google.golang.org/genai/interactions/models/interactions"
	ops "google.golang.org/genai/interactions/models/operations"

	"github.com/jeffdh5/go-sdk-factory/examples/gx"
)

func TestToolLoopStateless(t *testing.T) {
	c, done := newClient()
	defer done()
	tool := gx.NewTool("schedule_meeting", "", scheduleMeeting)
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule it"), gx.WithTools(tool),
		gx.WithRaw(func(r *ops.CreateInteractionRequest) { r.Body.CreateModelInteraction.Store = genai.Ptr(false) }))
	if err != nil {
		t.Fatal(err)
	}
	if it.Status() != ix.InteractionStatusCompleted {
		t.Fatalf("status = %s", it.Status())
	}
	if got := sent("previous_interaction_id"); got != "null" {
		t.Errorf("stateless loop sent previous_interaction_id %s", got)
	}
	var in []map[string]any
	if err := json.Unmarshal([]byte(sent("input")), &in); err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, s := range in {
		types = append(types, s["type"].(string))
	}
	if got, want := strings.Join(types, ","), "user_input,function_call,function_result"; got != want {
		t.Errorf("resent history = %s, want %s", got, want)
	}
}

func TestToolLoopUnknownToolStops(t *testing.T) {
	c, done := newClient()
	defer done()
	other := gx.NewTool("other", "", scheduleMeeting)
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule it"), gx.WithTools(other))
	if err != nil {
		t.Fatal(err)
	}
	if it.Status() != ix.InteractionStatusRequiresAction || len(it.FunctionCalls()) != 1 {
		t.Fatalf("want requires_action with 1 pending call, got %s %d", it.Status(), len(it.FunctionCalls()))
	}
}

func TestToolErrorIsSentBack(t *testing.T) {
	c, done := newClient()
	defer done()
	tool := gx.NewTool("schedule_meeting", "", func(context.Context, meeting) (string, error) {
		return "", errors.New("calendar is down")
	})
	if _, err := c.Interact(context.Background(), model, gx.Text("Schedule it"), gx.WithTools(tool)); err != nil {
		t.Fatal(err)
	}
	if got, want := sent("input"), `[{"call_id":"c1","is_error":true,"name":"schedule_meeting","result":"calendar is down","type":"function_result"}]`; got != want {
		t.Errorf("input = %s\nwant    %s", got, want)
	}
}

func TestPreSendErrors(t *testing.T) {
	c, done := newClient()
	defer done()
	ctx := context.Background()
	unknown := ix.NewContentUnknown(json.RawMessage(`{"type":"hologram"}`))
	cases := map[string]error{}
	_, cases["empty model"] = c.Interact(ctx, "", gx.Text("x"))
	_, cases["nil input"] = c.Interact(ctx, model, nil)
	_, cases["dup tool"] = c.Interact(ctx, model, gx.Text("x"), gx.WithTools(gx.NewTool("a", "", scheduleMeeting), gx.NewTool("a", "", scheduleMeeting)))
	_, cases["bad tool input"] = c.Interact(ctx, model, gx.Text("x"), gx.WithTools(gx.NewTool("a", "", func(context.Context, int) (int, error) { return 0, nil })))
	_, cases["negative rounds"] = c.Interact(ctx, model, gx.Text("x"), gx.WithMaxToolRounds(-1))
	_, cases["unknown decision content"] = c.Decide(ctx, model, gx.Contents(unknown), map[string]gx.Question{"q": gx.AskYesNo("?")})
	_, cases["zero question"] = c.Decide(ctx, model, gx.Text("x"), map[string]gx.Question{"q": {}})
	_, cases["control char"] = c.Decide(ctx, model, gx.Text("x"), map[string]gx.Question{"q": gx.AskChoice("?", map[string]string{"a\x00": "", "b": ""})})
	_, cases["empty level"] = c.Decide(ctx, model, gx.Text("x"), map[string]gx.Question{"q": gx.AskScore("?", "low", "")})
	for name, err := range cases {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	mu.Lock()
	n := len(requests)
	mu.Unlock()
	if n != 0 {
		t.Errorf("%d requests were sent, want 0", n)
	}
}

func TestDecideErrorMapsToAPIError(t *testing.T) {
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), "bad-model", gx.Text("x"), map[string]gx.Question{"q": gx.AskYesNo("?")})
	var apiErr genai.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 400 || apiErr.Status != "INVALID_ARGUMENT" || apiErr.Message != "model not found" {
		t.Fatalf("got %#v from %v", apiErr, err)
	}
	var ae *apierrors.APIError
	if !errors.As(err, &ae) {
		t.Fatal("generated *apierrors.APIError not reachable")
	}
}

func TestStreamStopEarly(t *testing.T) {
	c, done := newClient()
	defer done()
	n := 0
	for range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		n++
		break
	}
	if n != 1 {
		t.Fatalf("n = %d", n)
	}
}

func TestStreamPreSendError(t *testing.T) {
	c, done := newClient()
	defer done()
	var errs []error
	for _, err := range c.InteractStream(context.Background(), "", gx.Text("x")) {
		errs = append(errs, err)
	}
	if len(errs) != 1 || errs[0] == nil {
		t.Fatalf("errs = %v", errs)
	}
}
