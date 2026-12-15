package main

// badground: invalid configs the spec lets you express. For each one, does it
// reach the wire (raw generated client vs gx)? "SENT" = bad ground leaks to
// runtime (a 400, or worse, silently wrong behavior).

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"

	"google.golang.org/genai"
	ops "google.golang.org/genai/interactions/models/operations"
	dec "google.golang.org/genai/interactions/models/decisions"
	ix "google.golang.org/genai/interactions/models/interactions"
	"github.com/jeffdh5/go-sdk-factory/examples/gx"
)

var sent int64
var lastBody string

func fake() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&sent, 1)
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/decisions"):
			fmt.Fprint(w, `{"answers":{}}`)
		case strings.Contains(lastBody, `"background":true`):
			fmt.Fprint(w, `{"id":"bg1","status":"in_progress"}`)
		default:
			fmt.Fprint(w, `{"id":"i1","status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":"ok"}]}]}`)
		}
	}))
}

type result struct{ raw, gx string }

func probe(f func() error) string {
	before := atomic.LoadInt64(&sent)
	err := f()
	n := atomic.LoadInt64(&sent) - before
	switch {
	case n > 0:
		return fmt.Sprintf("SENT x%d", n)
	case err != nil:
		return "blocked pre-send: " + trim(err.Error())
	default:
		return "nothing sent, no error"
	}
}

func trim(s string) string {
	if len(s) > 70 {
		return s[:70] + "…"
	}
	return s
}

func opts(n int) map[string]string {
	m := map[string]string{}
	for i := 0; i < n; i++ {
		m[fmt.Sprintf("o%d", i)] = ""
	}
	return m
}

func main() {
	srv := fake()
	defer srv.Close()
	ctx := context.Background()
	c, _ := genai.NewClient(ctx, &genai.ClientConfig{APIKey: "f", Backend: genai.BackendGeminiAPI, HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL}})
	g := gx.New(c)
	const M = "gemini-3.8-flash"

	rawDecide := func(qs map[string]dec.Question, model string) error {
		_, err := c.Decisions.Create(ctx, ops.CreateDecisionRequest{Body: dec.CreateDecisionRequest{
			Model: model, Input: dec.NewInput("x"), Questions: qs}})
		return err
	}
	rawChoice := func(n int) dec.Question {
		return dec.NewQuestion(dec.ChoiceQuestion{Criteria: opts(n), Instructions: dec.NewChoiceQuestionInstructions("pick")})
	}
	rawInteract := func(mut func(*ix.CreateModelInteraction)) error {
		b := ix.CreateModelInteraction{Model: M, Input: genai.Ptr(ix.NewInteractionsInput("hi"))}
		mut(&b)
		_, err := c.Interactions.Create(ctx, ops.CreateInteractionRequest{Body: ops.NewCreateInteractionRequestBody(b)})
		return err
	}
	rawHook := func(mut func(*ix.CreateModelInteraction)) gx.RawOption {
		return gx.WithRaw(func(r *ops.CreateInteractionRequest) { mut(r.Body.CreateModelInteraction) })
	}

	type row struct {
		id, what, source string
		raw, gxf         func() error
		gxNote           string
	}
	many := map[string]dec.Question{}
	manyGx := map[string]gx.Question{}
	for i := 0; i < 1001; i++ {
		k := fmt.Sprintf("q%d", i)
		many[k] = dec.NewQuestion(dec.NoulQuestion{Instructions: dec.NewNoulQuestionInstructions("ok?")})
		manyGx[k] = gx.AskYesNo("ok?")
	}

	rows := []row{
		// ---------- Decisions ----------
		{"D1", "choice with 1 option", "spec: 2–255",
			func() error { return rawDecide(map[string]dec.Question{"q": rawChoice(1)}, "models/gemini-decision-1") },
			func() error {
				_, err := g.Decide(ctx, "gemini-decision-1", gx.Text("x"), map[string]gx.Question{"q": gx.AskChoice("pick", opts(1))})
				return err
			}, ""},
		{"D2", "choice with 256 options", "spec: 2–255",
			func() error { return rawDecide(map[string]dec.Question{"q": rawChoice(256)}, "models/gemini-decision-1") },
			func() error {
				_, err := g.Decide(ctx, "gemini-decision-1", gx.Text("x"), map[string]gx.Question{"q": gx.AskChoice("pick", opts(256))})
				return err
			}, ""},
		{"D3", "zero questions", "spec: at least 1",
			func() error { return rawDecide(map[string]dec.Question{}, "models/gemini-decision-1") },
			func() error { _, err := g.Decide(ctx, "gemini-decision-1", gx.Text("x"), nil); return err }, ""},
		{"D4", "1,001 questions", "docs: up to 1,000",
			func() error { return rawDecide(many, "models/gemini-decision-1") },
			func() error { _, err := g.Decide(ctx, "gemini-decision-1", gx.Text("x"), manyGx); return err }, ""},
		{"D5", "decision on a non-decision model", "docs: gemini-decision-1",
			func() error { return rawDecide(map[string]dec.Question{"q": rawChoice(2)}, "models/gemini-3.8-flash") },
			func() error {
				_, err := g.Decide(ctx, M, gx.Text("x"), map[string]gx.Question{"q": gx.AskChoice("pick", opts(2))})
				return err
			}, ""},
		{"D6", "union Type says choice, payload is yes/no", "union invariant",
			func() error {
				q := dec.Question{Type: dec.QuestionTypeChoice, NoulQuestion: &dec.NoulQuestion{Instructions: dec.NewNoulQuestionInstructions("?")}}
				return rawDecide(map[string]dec.Question{"q": q}, "models/gemini-decision-1")
			},
			nil, "not expressible: constructors set Type + payload together"},
		{"D7", "chat history as decision input", "API shape",
			nil, nil, "raw: not expressible either (different input types). gx: compile error by design"},

		// ---------- Interactions: single request ----------
		{"I1", "store=false + background=true", "docs: 400",
			func() error { return rawInteract(func(b *ix.CreateModelInteraction) { b.Store = genai.Ptr(false); b.Background = genai.Ptr(true) }) },
			func() error {
				_, err := g.Interact(ctx, M, gx.Text("hi"), rawHook(func(b *ix.CreateModelInteraction) { b.Store = genai.Ptr(false); b.Background = genai.Ptr(true) }))
				return err
			}, "no WithStore/WithBackground; only reachable via WithRaw"},
		{"I2", "max_output_tokens > 65,536 without background", "docs: 400 on Gemini 4",
			func() error {
				return rawInteract(func(b *ix.CreateModelInteraction) { b.GenerationConfig = &ix.GenerationConfig{MaxOutputTokens: genai.Ptr(200000)} })
			},
			func() error {
				_, err := g.Interact(ctx, M, gx.Text("hi"), rawHook(func(b *ix.CreateModelInteraction) {
					b.GenerationConfig = &ix.GenerationConfig{MaxOutputTokens: genai.Ptr(200000)}
				}))
				return err
			}, "no generation-config options; only via WithRaw"},
		{"I3", "custom safety_settings", "docs: not supported in Interactions",
			func() error { return rawInteract(func(b *ix.CreateModelInteraction) { b.SafetySettings = []ix.SafetySetting{{}} }) },
			func() error {
				_, err := g.Interact(ctx, M, gx.Text("hi"), rawHook(func(b *ix.CreateModelInteraction) { b.SafetySettings = []ix.SafetySetting{{}} }))
				return err
			}, "only via WithRaw"},
		{"I4", "explicit cached_content", "docs: not available yet",
			func() error { return rawInteract(func(b *ix.CreateModelInteraction) { b.CachedContent = genai.Ptr("cachedContents/x") }) },
			func() error {
				_, err := g.Interact(ctx, M, gx.Text("hi"), rawHook(func(b *ix.CreateModelInteraction) { b.CachedContent = genai.Ptr("cachedContents/x") }))
				return err
			}, "only via WithRaw"},
		{"I5", "stream=true, then read the non-stream result", "SDK footgun",
			func() error {
				b := ix.CreateModelInteraction{Model: M, Input: genai.Ptr(ix.NewInteractionsInput("hi")), Stream: genai.Ptr(true)}
				res, err := c.Interactions.Create(ctx, ops.CreateInteractionRequest{Body: ops.NewCreateInteractionRequestBody(b)})
				if err == nil && res.Interaction == nil {
					return fmt.Errorf("compiled fine, res.Interaction is nil at runtime")
				}
				return err
			},
			nil, "not expressible: Interact and InteractStream are separate methods"},
		{"I6", "structured output twice (InteractAs + WithResponseSchema)", "ambiguous",
			nil,
			func() error {
				_, err := gx.InteractAs[struct{ A int }](ctx, g, M, gx.Text("hi"), gx.WithResponseSchema(map[string]any{"type": "object"}))
				return err
			}, ""},
	}

	fmt.Printf("%-3s %-48s | %-30s | %s\n", "id", "invalid config", "raw generated client", "github.com/jeffdh5/go-sdk-factory/examples/gx")
	fmt.Println(strings.Repeat("-", 150))
	for _, r := range rows {
		rawS, gxS := "n/a", "n/a"
		if r.raw != nil {
			rawS = probe(r.raw)
		}
		if r.gxf != nil {
			gxS = probe(r.gxf)
		}
		if r.gxNote != "" {
			gxS += "  [" + r.gxNote + "]"
		}
		fmt.Printf("%-3s %-48s | %-30s | %s\n", r.id, r.what+" ("+r.source+")", trim(rawS), gxS)
	}

	// ---------- Interactions: across requests (state machine) ----------
	fmt.Println("\n--- across requests ---")
	// X1: store=false turn, then chain to it
	t1, _ := g.Interact(ctx, M, gx.Text("hi"), rawHook(func(b *ix.CreateModelInteraction) { b.Store = genai.Ptr(false) }))
	fmt.Println("X1 chain to a store=false turn (docs: can't):", probe(func() error {
		_, err := g.Interact(ctx, M, gx.Text("again"), gx.WithPreviousInteraction(t1.ID()))
		return err
	}))
	// X2: chain to an in_progress background turn
	bg, _ := g.Interact(ctx, M, gx.Text("long job"), rawHook(func(b *ix.CreateModelInteraction) { b.Background = genai.Ptr(true) }))
	fmt.Printf("X2 chain to in_progress turn (status=%s; docs: 400):  %s\n", bg.Status(), probe(func() error {
		_, err := g.Interact(ctx, M, gx.Text("next"), gx.WithPreviousInteraction(bg.ID()))
		return err
	}))
	// X3: turn 1 has tools + system instruction, turn 2 chains and silently drops them
	tool := gx.NewTool("lookup", "look up", func(ctx context.Context, in struct{ Q string }) (string, error) { return "x", nil })
	t3, _ := g.Interact(ctx, M, gx.Text("hi"), gx.WithTools(tool), gx.WithSystemInstruction("be terse"))
	_ = probe(func() error {
		_, err := g.Interact(ctx, M, gx.Text("next"), gx.WithPreviousInteraction(t3.ID()))
		return err
	})
	var sentBody map[string]any
	_ = json.Unmarshal([]byte(lastBody), &sentBody)
	_, hasTools := sentBody["tools"]
	_, hasSys := sentBody["system_instruction"]
	fmt.Printf("X3 chained turn drops interaction-scoped config (docs: must resend): sent, tools=%v system_instruction=%v -> silently wrong\n", hasTools, hasSys)
}
