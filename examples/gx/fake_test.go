package gx_test

// A local stand-in for the Gemini API (adapted from the pilot's fake.go) so
// every example runs. Canned responses only.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"google.golang.org/genai"

	"github.com/jeffdh5/go-sdk-factory/examples/gx"
)

var (
	mu       sync.Mutex
	lastBody map[string]any // last request body received, decoded
	requests []string       // bodies of every request, in order
)

// sent returns field key of the last request body, JSON-encoded.
func sent(key string) string {
	mu.Lock()
	defer mu.Unlock()
	b, _ := json.Marshal(lastBody[key])
	return string(b)
}

func startFake() *httptest.Server {
	mu.Lock()
	requests = nil
	mu.Unlock()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		b := string(body)
		p := r.URL.Path
		mu.Lock()
		lastBody = nil
		_ = json.Unmarshal(body, &lastBody)
		requests = append(requests, b)
		mu.Unlock()
		sse := func() { w.Header().Set("Content-Type", "text/event-stream") }
		js := func() { w.Header().Set("Content-Type", "application/json") }
		event := func(typ, data string) { fmt.Fprintf(w, "event: %s\ndata: %s\n\n", typ, data) }
		switch {
		case strings.Contains(b, "bad-model"): // error.code is a string on this API
			js()
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"code":"invalid_argument","message":"model not found"}}`)

		case strings.HasSuffix(p, "/interactions") && strings.Contains(b, `"stream":true`):
			sse()
			switch {
			case strings.Contains(b, "explode"):
				event("interaction.created", `{"event_type":"interaction.created","interaction":{"id":"i9","status":"in_progress"}}`)
				event("error", `{"event_type":"error","error":{"code":"internal","message":"stream broke"}}`)
			case strings.Contains(b, `"tools"`) && !strings.Contains(b, "function_result"):
				event("interaction.created", `{"event_type":"interaction.created","interaction":{"id":"i2","status":"in_progress"}}`)
				event("step.start", `{"event_type":"step.start","index":0,"step":{"type":"function_call","id":"c1","name":"schedule_meeting","arguments":{}}}`)
				for _, part := range []string{`{"topic":"Next Gen API",`, `"date":"2028-10-06"}`} {
					q, _ := json.Marshal(part)
					event("step.delta", fmt.Sprintf(`{"event_type":"step.delta","index":0,"delta":{"type":"arguments_delta","arguments":%s}}`, q))
				}
				event("step.stop", `{"event_type":"step.stop","index":0}`)
				event("interaction.completed", `{"event_type":"interaction.completed","interaction":{"id":"i2","status":"requires_action"}}`)
			default:
				text := []string{"Once ", "upon ", "a time."}
				if strings.Contains(b, "function_result") {
					text = []string{"Meeting ", "booked."}
				}
				event("interaction.created", `{"event_type":"interaction.created","interaction":{"id":"i1","status":"in_progress","created":"2026-12-11T19:00:00Z"}}`)
				event("interaction.status_update", `{"event_type":"interaction.status_update","interaction_id":"i1","status":"in_progress"}`)
				event("step.start", `{"event_type":"step.start","index":0,"step":{"type":"model_output"}}`)
				for _, t := range text {
					event("step.delta", fmt.Sprintf(`{"event_type":"step.delta","index":0,"delta":{"type":"text","text":%q}}`, t))
				}
				event("step.stop", `{"event_type":"step.stop","index":0,"usage":{"total_tokens":12}}`)
				event("interaction.completed", `{"event_type":"interaction.completed","interaction":{"id":"i1","status":"completed"}}`)
			}
			fmt.Fprint(w, "data: [DONE]\n\n")

		case strings.HasSuffix(p, "/interactions"):
			js()
			reply := func(id, text string) {
				q, _ := json.Marshal(text)
				fmt.Fprintf(w, `{"id":%q,"status":"completed","created":"2026-12-11T19:00:00Z","steps":[{"type":"model_output","content":[{"type":"text","text":%s}]}]}`, id, q)
			}
			switch {
			case strings.Contains(b, "function_result"):
				reply("i3", "Booked: Next Gen API on 2028-10-06.")
			case strings.Contains(b, `"tools"`):
				fmt.Fprint(w, `{"id":"i2","status":"requires_action","steps":[{"type":"function_call","id":"c1","name":"schedule_meeting","arguments":{"topic":"Next Gen API","date":"2028-10-06"}}]}`)
			case strings.Contains(b, "response_format"):
				reply("i4", `{"name":"Ada Lovelace","born":1815}`)
			case strings.Contains(b, "previous_interaction_id"):
				reply("i5", "The Sagrada Família.")
			default:
				reply("i1", "Rayleigh scattering.")
			}

		case strings.HasSuffix(p, "/decisions"):
			js()
			if strings.Contains(b, "blocked") {
				fmt.Fprint(w, `{"prompt_feedback":{"block_reason":"safety"}}`)
				return
			}
			fmt.Fprint(w, `{"answers":{`+
				`"sentiment":{"type":"choice","choice":"positive","confidence":0.93,"probabilities":{"positive":0.93,"negative":0.07}},`+
				`"spam":{"type":"noul","noul":0.04,"confidence":0.96},`+
				`"quality":{"type":"score","score":1.8,"confidence":0.81,"probabilities":{"0":0.01,"1":0.18,"2":0.81},"legend":{"0":"poor","1":"ok","2":"great"}}}}`)

		default:
			log.Printf("fake: unhandled %s %s", r.Method, p)
			w.WriteHeader(404)
		}
	}))
}

// newClient starts the fake server and returns a gx client pointed at it.
func newClient() (*gx.Client, func()) {
	srv := startFake()
	c, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:      "fake",
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: srv.URL},
	})
	if err != nil {
		log.Fatal(err)
	}
	return gx.New(c), srv.Close
}
