package gx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	ix "google.golang.org/genai/interactions/models/interactions"
	ops "google.golang.org/genai/interactions/models/operations"
)

// DefaultMaxToolRounds is how many times Interact runs local tools and sends
// their results back before returning, unless WithMaxToolRounds says
// otherwise.
const DefaultMaxToolRounds = 10

// InteractOption configures Interact, InteractStream and InteractAs.
type InteractOption interface {
	applyInteract(*interactConfig) error
}

type interactOptionFunc func(*interactConfig) error

func (f interactOptionFunc) applyInteract(c *interactConfig) error { return f(c) }

type interactConfig struct {
	body         ix.CreateModelInteraction
	tools        map[string]Tool
	maxRounds    int
	schemaSource string // "" if no response schema; else which option set it
	raw          []func(*ops.CreateInteractionRequest)
}

// WithSystemInstruction sets the system instruction.
func WithSystemInstruction(s string) InteractOption {
	return interactOptionFunc(func(c *interactConfig) error {
		c.body.SystemInstruction = &s
		return nil
	})
}

// WithPreviousInteraction continues the conversation of a stored interaction:
// the server prepends its history, so input only needs the new turn.
func WithPreviousInteraction(id string) InteractOption {
	return interactOptionFunc(func(c *interactConfig) error {
		if id == "" {
			return errors.New("gx: WithPreviousInteraction: id is empty")
		}
		c.body.PreviousInteractionID = &id
		return nil
	})
}

// WithTools declares tools backed by Go funcs. When the model calls them,
// Interact and InteractStream run them and send the results back, up to
// WithMaxToolRounds times. Tool names must be unique.
func WithTools(tools ...Tool) InteractOption {
	return interactOptionFunc(func(c *interactConfig) error {
		if c.tools == nil {
			c.tools = map[string]Tool{}
		}
		for _, t := range tools {
			if t.err != nil {
				return fmt.Errorf("gx: WithTools: %w", t.err)
			}
			name := *t.fn.Name
			if _, dup := c.tools[name]; dup {
				return fmt.Errorf("gx: WithTools: tool %q declared twice", name)
			}
			c.tools[name] = t
			c.body.Tools = append(c.body.Tools, ix.NewTool(t.fn))
		}
		return nil
	})
}

// WithMaxToolRounds bounds the tool-call loop: at most n rounds of running
// tools and sending results back. n = 0 declares the tools but never runs
// them; the caller then sees status requires_action and the calls in
// Interaction.FunctionCalls. The default is DefaultMaxToolRounds.
func WithMaxToolRounds(n int) InteractOption {
	return interactOptionFunc(func(c *interactConfig) error {
		if n < 0 {
			return fmt.Errorf("gx: WithMaxToolRounds: n must be >= 0, got %d", n)
		}
		c.maxRounds = n
		return nil
	})
}

// WithResponseSchema asks for JSON output conforming to schema (nil means any
// JSON). To derive the schema from a Go type and decode the result, use
// InteractAs instead; the two cannot be combined.
func WithResponseSchema(schema map[string]any) InteractOption {
	return responseSchema(schema, "WithResponseSchema")
}

func responseSchema(schema map[string]any, source string) InteractOption {
	return interactOptionFunc(func(c *interactConfig) error {
		if c.schemaSource != "" {
			return fmt.Errorf("gx: %s cannot be combined with %s", source, c.schemaSource)
		}
		c.schemaSource = source
		tf := ix.TextResponseFormat{
			MimeType: ix.TextResponseFormatMimeTypeApplicationJSON.ToPointer(),
			Schema:   schema,
		}
		rf := ix.NewCreateModelInteractionResponseFormat(ix.NewResponseFormat(tf))
		c.body.ResponseFormat = &rf
		return nil
	})
}

func newInteractConfig(model string, input Input, opts []InteractOption) (*interactConfig, error) {
	c := &interactConfig{maxRounds: DefaultMaxToolRounds}
	for _, o := range opts {
		if o == nil {
			continue
		}
		if err := o.applyInteract(c); err != nil {
			return nil, err
		}
	}
	if model == "" {
		return nil, errors.New("gx: model is required")
	}
	if input == nil {
		return nil, errors.New("gx: input is required")
	}
	c.body.Model = ix.Model(model)
	in := input.interactionsInput()
	c.body.Input = &in
	return c, nil
}

// request builds the generated request for body and applies raw hooks.
func (c *interactConfig) request(body ix.CreateModelInteraction) ops.CreateInteractionRequest {
	req := ops.CreateInteractionRequest{Body: ops.NewCreateInteractionRequestBody(body)}
	for _, f := range c.raw {
		f(&req)
	}
	return req
}

// nextBody returns the body of the next tool-loop request, given the request
// just sent and its outcome.
func (c *interactConfig) nextBody(sent ops.CreateInteractionRequest, it *ix.Interaction, results []ix.Step) ix.CreateModelInteraction {
	body := c.body
	if m := sent.Body.CreateModelInteraction; m != nil {
		body = *m
	}
	body.ContinuationToken = nil
	if body.Store != nil && !*body.Store {
		// Not stored server side: resend the whole conversation.
		var history []ix.Step
		if body.Input != nil {
			history = inputSteps(*body.Input)
		}
		if hasUserInput(it.Steps) {
			history = nil // the response already carries the full transcript
		}
		history = append(history, it.Steps...)
		history = append(history, results...)
		in := ix.NewInteractionsInput(history)
		body.Input = &in
		return body
	}
	in := ix.NewInteractionsInput(results)
	body.Input = &in
	body.PreviousInteractionID = it.ID
	return body
}

func inputSteps(in ix.InteractionsInput) []ix.Step {
	switch {
	case in.ArrayOfStep != nil:
		return append([]ix.Step(nil), in.ArrayOfStep...)
	case in.Str != nil:
		return textInput(*in.Str).asSteps()
	case in.Content != nil:
		return contentsInput{*in.Content}.asSteps()
	case in.ArrayOfContent != nil:
		return contentsInput(in.ArrayOfContent).asSteps()
	}
	return nil
}

func hasUserInput(steps []ix.Step) bool {
	for _, s := range steps {
		if s.Type == ix.StepTypeUserInput {
			return true
		}
	}
	return false
}

// runTools returns the function_result steps for every pending call, or
// ok=false if the loop must stop (not waiting on us, or a call names a tool
// we do not have).
func (c *interactConfig) runTools(ctx context.Context, it *ix.Interaction) (results []ix.Step, ok bool) {
	if len(c.tools) == 0 || it == nil || it.Status != ix.InteractionStatusRequiresAction {
		return nil, false
	}
	calls := pendingCalls(it.Steps)
	if len(calls) == 0 {
		return nil, false
	}
	for _, call := range calls {
		if _, known := c.tools[call.Name]; !known {
			return nil, false
		}
	}
	for _, call := range calls {
		results = append(results, c.tools[call.Name].toolResult(ctx, call))
	}
	return results, true
}

// pendingCalls returns function calls without a matching function result.
func pendingCalls(steps []ix.Step) []*ix.FunctionCallStep {
	answered := map[string]bool{}
	for _, s := range steps {
		if s.FunctionResultStep != nil {
			answered[s.FunctionResultStep.CallID] = true
		}
	}
	var calls []*ix.FunctionCallStep
	for _, s := range steps {
		if s.FunctionCallStep != nil && !answered[s.FunctionCallStep.ID] {
			calls = append(calls, s.FunctionCallStep)
		}
	}
	return calls
}

// Interact sends input to model and returns the model's reply.
//
// If tools were given with WithTools and the model calls them, Interact runs
// them, sends the results back (as a continuation of the stored interaction,
// or by resending the whole conversation when Store is false) and repeats,
// at most WithMaxToolRounds times. The returned Interaction is the last one;
// its status is requires_action if the loop stopped with calls pending.
//
// Long outputs are continued automatically by the generated client.
func (c *Client) Interact(ctx context.Context, model string, input Input, opts ...InteractOption) (*Interaction, error) {
	cfg, err := newInteractConfig(model, input, opts)
	if err != nil {
		return nil, err
	}
	body := cfg.body
	for round := 0; ; round++ {
		req := cfg.request(body)
		res, err := c.c.Interactions.Create(ctx, req)
		if err != nil {
			return nil, wrapErr(err)
		}
		if res == nil || res.Interaction == nil {
			if res != nil && res.InteractionSSEStreamEvent != nil {
				res.InteractionSSEStreamEvent.Close()
				return nil, errors.New("gx: got an event stream, use InteractStream for Stream=true")
			}
			return nil, errors.New("gx: interactions: empty response")
		}
		it := res.Interaction
		if round >= cfg.maxRounds {
			return &Interaction{raw: it}, nil
		}
		results, ok := cfg.runTools(ctx, it)
		if !ok {
			return &Interaction{raw: it}, nil
		}
		body = cfg.nextBody(req, it, results)
	}
}

// InteractAs is Interact with structured output: it asks for JSON matching
// SchemaFor[T] and decodes the reply into a T. Use Interact with
// WithResponseSchema when you also need the raw Interaction.
func InteractAs[T any](ctx context.Context, c *Client, model string, input Input, opts ...InteractOption) (T, error) {
	var zero T
	schema, err := SchemaFor[T]()
	if err != nil {
		return zero, err
	}
	all := append([]InteractOption{responseSchema(schema, "InteractAs")}, opts...)
	it, err := c.Interact(ctx, model, input, all...)
	if err != nil {
		return zero, err
	}
	text := it.Text()
	if text == "" {
		return zero, fmt.Errorf("gx: interaction %s (status %s) returned no text to decode", it.ID(), it.Status())
	}
	var v T
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return zero, fmt.Errorf("gx: decoding interaction %s output into %T: %w", it.ID(), v, err)
	}
	return v, nil
}

// Interaction is a model reply.
type Interaction struct {
	raw *ix.Interaction
}

// ID returns the interaction ID, usable with WithPreviousInteraction.
func (it *Interaction) ID() string {
	if it == nil || it.raw == nil || it.raw.ID == nil {
		return ""
	}
	return *it.raw.ID
}

// Status returns the interaction status, for example completed or
// requires_action.
func (it *Interaction) Status() ix.InteractionStatus {
	if it == nil || it.raw == nil {
		return ""
	}
	return it.raw.Status
}

// Text returns the text of the model's final output in this turn, or "".
func (it *Interaction) Text() string {
	if it == nil || it.raw == nil || it.raw.OutputText == nil {
		return ""
	}
	return *it.raw.OutputText
}

// FunctionCalls returns the function calls that have no result yet. They are
// what the model is waiting on when Status is requires_action.
func (it *Interaction) FunctionCalls() []*ix.FunctionCallStep {
	if it == nil || it.raw == nil {
		return nil
	}
	return pendingCalls(it.raw.Steps)
}

// Created returns when the interaction was created. ok is false if the
// server did not say or the timestamp is not RFC 3339.
func (it *Interaction) Created() (t time.Time, ok bool) {
	if it == nil || it.raw == nil || it.raw.Created == nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, *it.raw.Created)
	return t, err == nil
}

// Raw returns the generated Interaction (steps, usage, errors, ...).
func (it *Interaction) Raw() *ix.Interaction {
	if it == nil {
		return nil
	}
	return it.raw
}
