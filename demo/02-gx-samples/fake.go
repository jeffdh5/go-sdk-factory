package main

// fake.go: a local stand-in for the Gemini API so every sample actually runs.
// Canned responses only. Nothing here is part of the comparison.

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"

	"google.golang.org/genai"
)

func startFake() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		b := string(body)
		p := r.URL.Path
		switch {
		case strings.Contains(p, "bad-model"): // classic API: model is in the URL
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"code":400,"message":"model not found","status":"INVALID_ARGUMENT"}}`)
		case strings.Contains(b, "bad-model"): // interactions API: model is in the body, error.code is a string
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":{"code":"invalid_argument","message":"model not found"}}`)

		case strings.HasSuffix(p, ":generateContent"):
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(b, "functionDeclarations") {
				fmt.Fprint(w, `{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"schedule_meeting","args":{"topic":"Next Gen API","date":"2028-10-06"}}}]}}]}`)
				return
			}
			fmt.Fprint(w, `{"candidates":[{"content":{"role":"model","parts":[{"text":"Rayleigh scattering."}]}}]}`)

		case strings.HasSuffix(p, ":streamGenerateContent"):
			w.Header().Set("Content-Type", "text/event-stream")
			for _, t := range []string{"Once ", "upon ", "a time."} {
				fmt.Fprintf(w, "data: {\"candidates\":[{\"content\":{\"role\":\"model\",\"parts\":[{\"text\":%q}]}}]}\n\n", t)
			}

		case strings.HasSuffix(p, "/interactions") && strings.Contains(b, `"stream":true`):
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event: interaction.created\ndata: {\"event_type\":\"interaction.created\",\"interaction\":{\"id\":\"i1\",\"status\":\"in_progress\"}}\n\n")
			for _, t := range []string{"Once ", "upon ", "a time."} {
				fmt.Fprintf(w, "event: step.delta\ndata: {\"event_type\":\"step.delta\",\"index\":0,\"delta\":{\"type\":\"text\",\"text\":%q}}\n\n", t)
			}
			fmt.Fprint(w, "event: interaction.completed\ndata: {\"event_type\":\"interaction.completed\",\"interaction\":{\"id\":\"i1\",\"status\":\"completed\"}}\n\ndata: [DONE]\n\n")

		case strings.HasSuffix(p, "/interactions"):
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(b, `"tools"`) && !strings.Contains(b, "function_result") {
				fmt.Fprint(w, `{"id":"i2","status":"requires_action","steps":[{"type":"function_call","id":"c1","name":"schedule_meeting","arguments":{"topic":"Next Gen API","date":"2028-10-06"}}]}`)
				return
			}
			fmt.Fprint(w, `{"id":"i1","status":"completed","created":"2026-12-11T19:00:00Z","steps":[{"type":"model_output","content":[{"type":"text","text":"Rayleigh scattering."}]}]}`)

		case strings.HasSuffix(p, "/decisions"):
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"answers":{"sentiment":{"type":"choice","choice":"positive","confidence":0.93,"probabilities":{"positive":0.93,"negative":0.07}}}}`)

		default:
			log.Printf("fake: unhandled %s %s", r.Method, p)
			w.WriteHeader(404)
		}
	}))
}

func newClient(ctx context.Context, url string) *genai.Client {
	c, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:      "fake",
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{BaseURL: url},
	})
	if err != nil {
		log.Fatal(err)
	}
	return c
}
