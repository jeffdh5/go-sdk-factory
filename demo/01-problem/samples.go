package main

// samples.go: the same task written twice. "classic" uses the Models API
// (Google's own generator plus the handwritten layer). "interactions" and
// "decisions" use the Speakeasy-generated packages that ship inside go-genai.

import (
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/apierrors"
	"google.golang.org/genai/interactions/models/decisions"
	ix "google.golang.org/genai/interactions/models/interactions"
	"google.golang.org/genai/interactions/models/operations"
)

// ---------- 1. one prompt, get text back ----------

func classicText(ctx context.Context, c *genai.Client) {
	resp, err := c.Models.GenerateContent(ctx, "gemini-3.8-flash", genai.Text("Why is the sky blue?"), nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(resp.Text())
}

func interactionsText(ctx context.Context, c *genai.Client) {
	body := operations.NewCreateInteractionRequestBody(ix.CreateModelInteraction{
		Model: ix.ModelGemini38Flash,
		Input: genai.Ptr(ix.NewInteractionsInput("Why is the sky blue?")),
	})
	res, err := c.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	// res.Interaction is a pointer. OutputText is a pointer too.
	if res.Interaction != nil && res.Interaction.OutputText != nil {
		fmt.Println(*res.Interaction.OutputText)
	}
	// Created comes back as *string, not time.Time
	fmt.Printf("  created: %T = %v\n", res.Interaction.Created, *res.Interaction.Created)
}

// ---------- 2. streaming ----------

func classicStream(ctx context.Context, c *genai.Client) {
	for chunk, err := range c.Models.GenerateContentStream(ctx, "gemini-3.8-flash", genai.Text("Tell me a story"), nil) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(chunk.Text())
	}
	fmt.Println()
}

func interactionsStream(ctx context.Context, c *genai.Client) {
	body := operations.NewCreateInteractionRequestBody(ix.CreateModelInteraction{
		Model:  ix.ModelGemini38Flash,
		Input:  genai.Ptr(ix.NewInteractionsInput("Tell me a story")),
		Stream: genai.Ptr(true), // a runtime flag decides which field of the response gets filled
	})
	res, err := c.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	stream := res.InteractionSSEStreamEvent // nil unless Stream was true
	if stream == nil {
		log.Fatal("not a stream")
	}
	defer stream.Close()
	for stream.Next() { // Java/Scanner-style cursor, not range-over-func
		if d := stream.Value().GetDataStepDelta(); d != nil {
			if t := d.Delta.TextDelta; t != nil {
				fmt.Print(t.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		log.Fatal(err)
	}
	fmt.Println()
}

// ---------- 3. function calling ----------

func classicTools(ctx context.Context, c *genai.Client) {
	cfg := &genai.GenerateContentConfig{Tools: []*genai.Tool{{
		FunctionDeclarations: []*genai.FunctionDeclaration{{
			Name:        "schedule_meeting",
			Description: "Schedules a meeting.",
			Parameters: &genai.Schema{
				Type: genai.TypeObject,
				Properties: map[string]*genai.Schema{
					"topic": {Type: genai.TypeString},
					"date":  {Type: genai.TypeString},
				},
			},
		}},
	}}}
	resp, err := c.Models.GenerateContent(ctx, "gemini-3.8-flash", genai.Text("Schedule it"), cfg)
	if err != nil {
		log.Fatal(err)
	}
	for _, fc := range resp.FunctionCalls() { // helper flattens parts for you
		fmt.Println(fc.Name, fc.Args)
	}
}

func interactionsTools(ctx context.Context, c *genai.Client) {
	fn := ix.Function{
		Name:        genai.Ptr("schedule_meeting"), // a required field that's still a *string
		Description: genai.Ptr("Schedules a meeting."),
		Parameters: map[string]any{ // untyped JSON schema, genai.Schema doesn't work here
			"type": "object",
			"properties": map[string]any{
				"topic": map[string]any{"type": "string"},
				"date":  map[string]any{"type": "string"},
			},
		},
	}
	body := operations.NewCreateInteractionRequestBody(ix.CreateModelInteraction{
		Model: ix.ModelGemini38Flash,
		Input: genai.Ptr(ix.NewInteractionsInput("Schedule it")),
		Tools: []ix.Tool{ix.NewTool(fn)},
	})
	res, err := c.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})
	if err != nil {
		log.Fatal(err)
	}
	for _, step := range res.Interaction.Steps { // you walk the union yourself
		if step.FunctionCallStep != nil {
			fmt.Println(step.FunctionCallStep.Name, step.FunctionCallStep.Arguments)
		}
	}
}

// ---------- 4. decisions API (no classic equivalent) ----------

func decisionsSample(ctx context.Context, c *genai.Client) {
	res, err := c.Decisions.Create(ctx, operations.CreateDecisionRequest{
		Body: decisions.CreateDecisionRequest{
			Model: "models/gemini-3.8-flash",
			Input: decisions.NewInput("I love this product, it changed my life"),
			Questions: map[string]decisions.Question{
				"sentiment": decisions.NewQuestion(decisions.ChoiceQuestion{
					Criteria:     map[string]string{"positive": "", "negative": ""},
					Instructions: decisions.NewChoiceQuestionInstructions("Classify the sentiment."),
				}),
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	// operations.CreateDecisionResponse wraps decisions.CreateDecisionResponse. Same name, two packages
	ans := res.CreateDecisionResponse.Answers["sentiment"]
	if ans.ChoiceAnswer != nil { // check the union by nil-probing
		fmt.Printf("%s (%.2f)\n", ans.ChoiceAnswer.Choice, ans.ChoiceAnswer.Confidence)
	}
}

// ---------- 5. errors ----------

func classicErr(ctx context.Context, c *genai.Client) {
	_, err := c.Models.GenerateContent(ctx, "bad-model", genai.Text("hi"), nil)
	var apiErr genai.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("genai.APIError code=%d status=%s msg=%q\n", apiErr.Code, apiErr.Status, apiErr.Message)
	} else {
		fmt.Printf("other: %T %v\n", err, err)
	}
}

func interactionsErr(ctx context.Context, c *genai.Client) {
	body := operations.NewCreateInteractionRequestBody(ix.CreateModelInteraction{
		Model: "bad-model",
		Input: genai.Ptr(ix.NewInteractionsInput("hi")),
	})
	_, err := c.Interactions.Create(ctx, operations.CreateInteractionRequest{Body: body})

	var apiErr genai.APIError // the error type you already handle everywhere else
	fmt.Println("errors.As(err, &genai.APIError)?          ", errors.As(err, &apiErr))
	var ce *apierrors.CreateInteractionClientError // a separate error type for each operation
	if errors.As(err, &ce) {
		fmt.Printf("errors.As(err, &CreateInteractionClientError)? true -> code=%v msg=%q\n",
			deref(ce.Error_.Code), deref(ce.Error_.Message))
	} else {
		fmt.Printf("got %T: %v\n", err, err)
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
