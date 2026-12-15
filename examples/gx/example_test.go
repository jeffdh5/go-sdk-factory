package gx_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/apierrors"
	dec "google.golang.org/genai/interactions/models/decisions"
	ix "google.golang.org/genai/interactions/models/interactions"
	ops "google.golang.org/genai/interactions/models/operations"

	"github.com/jeffdh5/go-sdk-factory/examples/gx"
)

const model = "gemini-3.8-flash"

// ---------------------------------------------------------------- client

func ExampleNew() {
	srv := startFake()
	defer srv.Close()
	ctx := context.Background()
	gc, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:      "fake",
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		log.Fatal(err)
	}
	c := gx.New(gc)
	it, err := c.Interact(ctx, model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleClient() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleClient_Raw() {
	c, done := newClient()
	defer done()
	// The generated client is still there for operations gx does not cover.
	fmt.Println(c.Raw().Interactions != nil, c.Raw().Decisions != nil)
	// Output: true true
}

// Errors from the API can be handled like any other genai error, and still
// unwrap to the generated error type.
func Example_errors() {
	c, done := newClient()
	defer done()
	_, err := c.Interact(context.Background(), "bad-model", gx.Text("hi"))

	var apiErr genai.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("code=%d status=%s message=%q\n", apiErr.Code, apiErr.Status, apiErr.Message)
	}
	var ce *apierrors.CreateInteractionClientError
	fmt.Println("generated error still reachable:", errors.As(err, &ce))
	// Output:
	// code=400 status=INVALID_ARGUMENT message="model not found"
	// generated error still reachable: true
}

// ---------------------------------------------------------------- inputs

func ExampleInput() {
	c, done := newClient()
	defer done()
	var in gx.Input = gx.Text("Why is the sky blue?")
	it, err := c.Interact(context.Background(), model, in)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleDecisionInput() {
	c, done := newClient()
	defer done()
	var in gx.DecisionInput = gx.Text("I love this product")
	d, err := c.Decide(context.Background(), model, in, map[string]gx.Question{
		"sentiment": gx.AskChoice("Classify the sentiment.", map[string]string{"positive": "", "negative": ""}),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Choice("sentiment"))
	// Output: positive true
}

func ExampleText() {
	c, done := newClient()
	defer done()
	_, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("input"))
	// Output: "Why is the sky blue?"
}

func ExampleContents() {
	c, done := newClient()
	defer done()
	in := gx.Contents(
		ix.NewContent(ix.TextContent{Text: "What is in this picture?"}),
		ix.NewContent(ix.ImageContent{URI: genai.Ptr("https://example.com/cat.png")}),
	)
	_, err := c.Interact(context.Background(), model, in)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("input"))
	// Output: [{"text":"What is in this picture?","type":"text"},{"type":"image","uri":"https://example.com/cat.png"}]
}

func ExampleHistory() {
	c, done := newClient()
	defer done()
	user := func(s string) ix.Step {
		return ix.NewStep(ix.UserInputStep{Content: []ix.Content{ix.NewContent(ix.TextContent{Text: s})}})
	}
	model1 := ix.NewStep(ix.ModelOutputStep{Content: []ix.Content{ix.NewContent(ix.TextContent{Text: "Madrid, Barcelona, Valencia."})}})
	in := gx.History(user("Three largest cities in Spain?"), model1, user("Most famous landmark in the second one?"))
	it, err := c.Interact(context.Background(), model, in,
		gx.WithRaw(func(r *ops.CreateInteractionRequest) { r.Body.CreateModelInteraction.Store = genai.Ptr(false) }))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

// ---------------------------------------------------------------- decisions

func ExampleClient_Decide() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("I love this product, it changed my life"),
		map[string]gx.Question{
			"sentiment": gx.AskChoice("Classify the sentiment.", map[string]string{"positive": "", "negative": ""}),
			"spam":      gx.AskYesNo("Is this spam?"),
			"quality":   gx.AskScore("How useful is this review?", "poor", "ok", "great"),
		})
	if err != nil {
		log.Fatal(err)
	}
	choice, _ := d.Choice("sentiment")
	spam, _ := d.YesNo("spam")
	score, _ := d.Score("quality")
	fmt.Println(choice, spam, score)
	fmt.Println("model sent:", sent("model"))
	// Output:
	// positive false 1.8
	// model sent: "models/gemini-3.8-flash"
}

// Limits documented by the API are checked before anything is sent.
func ExampleClient_Decide_validation() {
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("I love it"), map[string]gx.Question{
		"sentiment": gx.AskChoice("Classify the sentiment.", map[string]string{"positive": ""}),
	})
	fmt.Println(err)
	_, err = c.Decide(context.Background(), model, gx.Text("I love it"), nil)
	fmt.Println(err)
	// Output:
	// gx: questions["sentiment"]: choice needs 2–255 options, got 1
	// gx: questions: need at least 1 question, got 0
}

func ExampleQuestion() {
	qs := map[string]gx.Question{
		"spam":      gx.AskYesNo("Is this spam?"),
		"sentiment": gx.AskChoice("Classify.", map[string]string{"positive": "", "negative": ""}),
		"quality":   gx.AskScore("Rate it.", "poor", "ok", "great"),
		"broken":    gx.AskScore("Rate it.", "only one level"),
	}
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("Buy now!!!"), qs)
	fmt.Println(err)
	// Output: gx: questions["broken"]: score needs 2–255 levels, got 1
}

func ExampleAskYesNo() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("Hello, how are you?"),
		map[string]gx.Question{"spam": gx.AskYesNo("Is this message spam?")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.YesNo("spam"))
	// Output: false true
}

func ExampleYesNoOption() {
	opts := []gx.YesNoOption{
		gx.WithTrueDescription("unsolicited advertising"),
		gx.WithFalseDescription("a personal message"),
	}
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("Hello!"),
		map[string]gx.Question{"spam": gx.AskYesNo("Is this spam?", opts...)})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("questions"))
	// Output: {"spam":{"criteria":{"false_description":"a personal message","true_description":"unsolicited advertising"},"instructions":"Is this spam?","type":"noul"}}
}

func ExampleWithTrueDescription() {
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("Hello!"),
		map[string]gx.Question{"spam": gx.AskYesNo("Is this spam?", gx.WithTrueDescription("advertising"))})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("questions"))
	// Output: {"spam":{"criteria":{"true_description":"advertising"},"instructions":"Is this spam?","type":"noul"}}
}

func ExampleWithFalseDescription() {
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("Hello!"),
		map[string]gx.Question{"spam": gx.AskYesNo("Is this spam?", gx.WithFalseDescription("a personal message"))})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("questions"))
	// Output: {"spam":{"criteria":{"false_description":"a personal message"},"instructions":"Is this spam?","type":"noul"}}
}

func ExampleAskChoice() {
	c, done := newClient()
	defer done()
	q := gx.AskChoice("Classify the sentiment.", map[string]string{
		"positive": "the writer is happy",
		"negative": "the writer is unhappy",
	})
	d, err := c.Decide(context.Background(), model, gx.Text("I love it"), map[string]gx.Question{"sentiment": q})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Choice("sentiment"))

	bad := gx.AskChoice("Classify.", map[string]string{"positive ": "", "negative": ""})
	_, err = c.Decide(context.Background(), model, gx.Text("I love it"), map[string]gx.Question{"sentiment": bad})
	fmt.Println(err)
	// Output:
	// positive true
	// gx: questions["sentiment"]: choice option ID "positive " has leading or trailing whitespace
}

func ExampleAskScore() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("Great review, very detailed."),
		map[string]gx.Question{"quality": gx.AskScore("How useful is this review?", "poor", "ok", "great")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Score("quality"))
	// Output: 1.8 true
}

func ExampleDecideOption() {
	var opts []gx.DecideOption
	opts = append(opts, gx.WithRaw(func(r *ops.CreateDecisionRequest) { r.APIVersion = genai.Ptr("v1beta") }))
	c, done := newClient()
	defer done()
	_, err := c.Decide(context.Background(), model, gx.Text("I love it"),
		map[string]gx.Question{"spam": gx.AskYesNo("Is this spam?")}, opts...)
	fmt.Println(err)
	// Output: <nil>
}

func ExampleDecision() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("I love it"),
		map[string]gx.Question{"sentiment": gx.AskChoice("Classify.", map[string]string{"positive": "", "negative": ""})})
	if err != nil {
		log.Fatal(err)
	}
	choice, _ := d.Choice("sentiment")
	conf, _ := d.Confidence("sentiment")
	fmt.Printf("%s (%.2f)\n", choice, conf)
	// Output: positive (0.93)
}

func ExampleDecision_YesNo() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("Hello"), map[string]gx.Question{"spam": gx.AskYesNo("Spam?")})
	if err != nil {
		log.Fatal(err)
	}
	spam, ok := d.YesNo("spam")
	fmt.Println(spam, ok)
	_, ok = d.YesNo("sentiment") // a choice answer, not a yes/no one
	fmt.Println(ok)
	// Output:
	// false true
	// false
}

func ExampleDecision_Choice() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("I love it"),
		map[string]gx.Question{"sentiment": gx.AskChoice("Classify.", map[string]string{"positive": "", "negative": ""})})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Choice("sentiment"))
	fmt.Println(d.Choice("missing"))
	// Output:
	// positive true
	//  false
}

func ExampleDecision_Score() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("Detailed review"),
		map[string]gx.Question{"quality": gx.AskScore("Rate it.", "poor", "ok", "great")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Score("quality"))
	// Output: 1.8 true
}

func ExampleDecision_Confidence() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("Hello"), map[string]gx.Question{"spam": gx.AskYesNo("Spam?")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(d.Confidence("spam"))
	// Output: 0.96 true
}

func ExampleDecision_Blocked() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("something blocked"), map[string]gx.Question{"spam": gx.AskYesNo("Spam?")})
	if err != nil {
		log.Fatal(err)
	}
	if reason, blocked := d.Blocked(); blocked {
		fmt.Println("blocked:", reason)
	}
	// Output: blocked: safety
}

func ExampleDecision_Raw() {
	c, done := newClient()
	defer done()
	d, err := c.Decide(context.Background(), model, gx.Text("I love it"),
		map[string]gx.Question{"sentiment": gx.AskChoice("Classify.", map[string]string{"positive": "", "negative": ""})})
	if err != nil {
		log.Fatal(err)
	}
	var raw *dec.CreateDecisionResponse = d.Raw()
	fmt.Println(raw.Answers["sentiment"].ChoiceAnswer.Probabilities["negative"])
	// Output: 0.07
}

// ---------------------------------------------------------------- interactions

func ExampleClient_Interact() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.ID(), it.Status(), it.Text())
	// Output: i1 completed Rayleigh scattering.
}

func ExampleInteractOption() {
	opts := []gx.InteractOption{
		gx.WithSystemInstruction("Answer in five words or fewer."),
		gx.WithMaxToolRounds(0),
	}
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"), opts...)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleWithSystemInstruction() {
	c, done := newClient()
	defer done()
	_, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"),
		gx.WithSystemInstruction("Talk like a pirate."))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("system_instruction"))
	// Output: "Talk like a pirate."
}

func ExampleWithPreviousInteraction() {
	c, done := newClient()
	defer done()
	ctx := context.Background()
	first, err := c.Interact(ctx, model, gx.Text("What are the three largest cities in Spain?"))
	if err != nil {
		log.Fatal(err)
	}
	next, err := c.Interact(ctx, model, gx.Text("Most famous landmark in the second one?"),
		gx.WithPreviousInteraction(first.ID()))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(next.Text())
	// Output: The Sagrada Família.
}

type meeting struct {
	Topic string `json:"topic"`
	Date  string `json:"date"`
}

func scheduleMeeting(ctx context.Context, m meeting) (string, error) {
	return "scheduled " + m.Topic + " on " + m.Date, nil
}

func ExampleTool() {
	var t gx.Tool = gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule the Next Gen API meeting"), gx.WithTools(t))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Booked: Next Gen API on 2028-10-06.
}

func ExampleNewTool() {
	c, done := newClient()
	defer done()
	var calls []string
	tool := gx.NewTool("schedule_meeting", "Schedules a meeting.",
		func(ctx context.Context, m meeting) (map[string]any, error) {
			calls = append(calls, m.Topic+" @ "+m.Date)
			return map[string]any{"ok": true}, nil
		})
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule the Next Gen API meeting"), gx.WithTools(tool))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(calls)
	fmt.Println(sent("input"))
	fmt.Println(sent("previous_interaction_id"))
	fmt.Println(it.Text())
	// Output:
	// [Next Gen API @ 2028-10-06]
	// [{"call_id":"c1","name":"schedule_meeting","result":{"ok":true},"type":"function_result"}]
	// "i2"
	// Booked: Next Gen API on 2028-10-06.
}

func ExampleWithTools() {
	c, done := newClient()
	defer done()
	_, err := c.Interact(context.Background(), model, gx.Text("Schedule it"),
		gx.WithTools(gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)),
		gx.WithMaxToolRounds(0))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("tools"))
	// Output: [{"description":"Schedules a meeting.","name":"schedule_meeting","parameters":{"properties":{"date":{"type":"string"},"topic":{"type":"string"}},"required":["topic","date"],"type":"object"},"type":"function"}]
}

func ExampleWithMaxToolRounds() {
	c, done := newClient()
	defer done()
	// 0 rounds: declare the tool, but let the caller run it.
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule it"),
		gx.WithTools(gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)),
		gx.WithMaxToolRounds(0))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Status())
	for _, call := range it.FunctionCalls() {
		fmt.Println(call.Name, call.Arguments["date"])
	}
	// Output:
	// requires_action
	// schedule_meeting 2028-10-06
}

func ExampleWithResponseSchema() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Who wrote the first program?"),
		gx.WithResponseSchema(map[string]any{
			"type":       "object",
			"properties": map[string]any{"name": map[string]any{"type": "string"}, "born": map[string]any{"type": "integer"}},
		}))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: {"name":"Ada Lovelace","born":1815}
}

type person struct {
	Name string `json:"name"`
	Born int    `json:"born"`
}

func ExampleInteractAs() {
	c, done := newClient()
	defer done()
	p, err := gx.InteractAs[person](context.Background(), c, model, gx.Text("Who wrote the first program?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s, born %d\n", p.Name, p.Born)
	fmt.Println(sent("response_format"))

	// Combining with an explicit schema is rejected before sending.
	_, err = gx.InteractAs[person](context.Background(), c, model, gx.Text("?"), gx.WithResponseSchema(nil))
	fmt.Println(err)
	// Output:
	// Ada Lovelace, born 1815
	// {"mime_type":"application/json","schema":{"properties":{"born":{"type":"integer"},"name":{"type":"string"}},"required":["name","born"],"type":"object"},"type":"text"}
	// gx: WithResponseSchema cannot be combined with InteractAs
}

func ExampleSchemaFor() {
	type address struct {
		City string `json:"city"`
	}
	type user struct {
		Name    string   `json:"name"`
		Tags    []string `json:"tags,omitempty"`
		Address address  `json:"address"`
		secret  string
	}
	s, err := gx.SchemaFor[user]()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(s["required"])
	fmt.Println(s["properties"].(map[string]any)["tags"])

	_, err = gx.SchemaFor[chan int]()
	fmt.Println(err)
	// Output:
	// [name address]
	// map[items:map[type:string] type:array]
	// gx: SchemaFor: unsupported type chan int
}

func ExampleRawOption() {
	var o gx.RawOption = gx.WithRaw(func(r *ops.CreateInteractionRequest) {
		r.Body.CreateModelInteraction.Labels = map[string]string{"team": "github.com/jeffdh5/go-sdk-factory/examples/gx"}
	})
	c, done := newClient()
	defer done()
	_, err := c.Interact(context.Background(), model, gx.Text("hi"), o)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("labels"))
	// Output: {"team":"github.com/jeffdh5/go-sdk-factory/examples/gx"}
}

func ExampleWithRaw() {
	c, done := newClient()
	defer done()
	ctx := context.Background()
	// A field gx has no option for yet, usable on day 0.
	_, err := c.Interact(ctx, model, gx.Text("hi"), gx.WithRaw(func(r *ops.CreateInteractionRequest) {
		r.Body.CreateModelInteraction.GenerationConfig = &ix.GenerationConfig{MaxOutputTokens: genai.Ptr(64)}
	}))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(sent("generation_config"))

	// A hook for the wrong operation is an error before sending.
	_, err = c.Decide(ctx, model, gx.Text("hi"), map[string]gx.Question{"spam": gx.AskYesNo("Spam?")},
		gx.WithRaw(func(r *ops.CreateInteractionRequest) {}))
	fmt.Println(err)
	// Output:
	// {"max_output_tokens":64}
	// gx: WithRaw: got a func(*operations.CreateInteractionRequest) hook, Decide needs func(*operations.CreateDecisionRequest)
}

// ---------------------------------------------------------------- Interaction

func ExampleInteraction() {
	c, done := newClient()
	defer done()
	var it *gx.Interaction
	it, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleInteraction_ID() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("hi"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.ID())
	// Output: i1
}

func ExampleInteraction_Status() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("hi"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Status() == ix.InteractionStatusCompleted)
	// Output: true
}

func ExampleInteraction_Text() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Why is the sky blue?"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Text())
	// Output: Rayleigh scattering.
}

func ExampleInteraction_FunctionCalls() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("Schedule it"),
		gx.WithTools(gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)),
		gx.WithMaxToolRounds(0))
	if err != nil {
		log.Fatal(err)
	}
	for _, fc := range it.FunctionCalls() {
		fmt.Println(fc.ID, fc.Name, fc.Arguments["topic"])
	}
	// Output: c1 schedule_meeting Next Gen API
}

func ExampleInteraction_Created() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("hi"))
	if err != nil {
		log.Fatal(err)
	}
	t, ok := it.Created()
	fmt.Println(t.Year(), t.Month(), ok)
	// Output: 2026 December true
}

func ExampleInteraction_Raw() {
	c, done := newClient()
	defer done()
	it, err := c.Interact(context.Background(), model, gx.Text("hi"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(it.Raw().Steps[0].Type)
	// Output: model_output
}

// ---------------------------------------------------------------- streaming

func ExampleClient_InteractStream() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(ev.Text())
	}
	fmt.Println()
	// Output: Once upon a time.
}

// Streamed function calls run through the same tool loop.
func ExampleClient_InteractStream_tools() {
	c, done := newClient()
	defer done()
	tool := gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)
	var acc gx.Accumulator
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Schedule it"), gx.WithTools(tool)) {
		if err != nil {
			log.Fatal(err)
		}
		acc.Add(ev)
		fmt.Print(ev.Text())
	}
	fmt.Println()
	fmt.Println(sent("input"))
	// Output:
	// Meeting booked.
	// [{"call_id":"c1","name":"schedule_meeting","result":"scheduled Next Gen API on 2028-10-06","type":"function_result"}]
}

// An error event from the server ends the stream as a genai.APIError.
func ExampleClient_InteractStream_errorEvent() {
	c, done := newClient()
	defer done()
	for _, err := range c.InteractStream(context.Background(), model, gx.Text("explode")) {
		var apiErr genai.APIError
		if errors.As(err, &apiErr) {
			fmt.Println(apiErr.Status, apiErr.Message)
		}
	}
	// Output: INTERNAL stream broke
}

func ExampleEvent() {
	c, done := newClient()
	defer done()
	var kinds []string
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		kinds = append(kinds, string(ev.Raw().Data.Type))
	}
	fmt.Println(strings.Join(kinds, " "))
	// Output: interaction.created interaction.status_update step.start step.delta step.delta step.delta step.stop interaction.completed
}

func ExampleEvent_Text() {
	c, done := newClient()
	defer done()
	var sb strings.Builder
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		sb.WriteString(ev.Text())
	}
	fmt.Println(sb.String())
	// Output: Once upon a time.
}

func ExampleEvent_Delta() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if d, ok := ev.Delta(); ok {
			fmt.Printf("step %d: %s\n", d.Index, d.Delta.Type)
		}
	}
	// Output:
	// step 0: text
	// step 0: text
	// step 0: text
}

func ExampleEvent_StepStart() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if s, ok := ev.StepStart(); ok {
			fmt.Println(s.Index, s.Step.Type)
		}
	}
	// Output: 0 model_output
}

func ExampleEvent_StepStop() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if s, ok := ev.StepStop(); ok {
			fmt.Println(s.Index, *s.Usage.TotalTokens)
		}
	}
	// Output: 0 12
}

func ExampleEvent_InteractionCreated() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if i, ok := ev.InteractionCreated(); ok {
			fmt.Println(i.ID, i.Status)
		}
	}
	// Output: i1 in_progress
}

func ExampleEvent_InteractionCompleted() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if i, ok := ev.InteractionCompleted(); ok {
			fmt.Println(i.ID, i.Status)
		}
	}
	// Output: i1 completed
}

func ExampleEvent_StatusUpdate() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if u, ok := ev.StatusUpdate(); ok {
			fmt.Println(u.InteractionID, u.Status)
		}
	}
	// Output: i1 in_progress
}

func ExampleEvent_Raw() {
	c, done := newClient()
	defer done()
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		if ev.Raw().Data.Type == ix.InteractionSSEEventTypeInteractionCompleted {
			fmt.Println("done")
		}
	}
	// Output: done
}

func ExampleAccumulator() {
	c, done := newClient()
	defer done()
	var acc gx.Accumulator
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		acc.Add(ev)
	}
	it := acc.Interaction()
	fmt.Println(it.ID(), it.Status(), it.Text())
	// Output: i1 completed Once upon a time.
}

func ExampleAccumulator_Add() {
	c, done := newClient()
	defer done()
	var acc gx.Accumulator
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Tell me a story")) {
		if err != nil {
			log.Fatal(err)
		}
		acc.Add(ev)
		if ev.Text() != "" {
			fmt.Printf("%q\n", acc.Interaction().Text())
		}
	}
	// Output:
	// "Once "
	// "Once upon "
	// "Once upon a time."
}

func ExampleAccumulator_Interaction() {
	c, done := newClient()
	defer done()
	var acc gx.Accumulator
	for ev, err := range c.InteractStream(context.Background(), model, gx.Text("Schedule it"),
		gx.WithTools(gx.NewTool("schedule_meeting", "Schedules a meeting.", scheduleMeeting)),
		gx.WithMaxToolRounds(0)) {
		if err != nil {
			log.Fatal(err)
		}
		acc.Add(ev)
	}
	it := acc.Interaction()
	fmt.Println(it.Status())
	for _, fc := range it.FunctionCalls() {
		fmt.Println(fc.Name, fc.Arguments["topic"], fc.Arguments["date"])
	}
	// Output:
	// requires_action
	// schedule_meeting Next Gen API 2028-10-06
}

func ExampleDefaultMaxToolRounds() {
	fmt.Println(gx.DefaultMaxToolRounds)
	// Output: 10
}
