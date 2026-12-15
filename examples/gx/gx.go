// Package gx is a thin, idiomatic layer over the generated Decisions and
// Interactions clients in google.golang.org/genai.
//
// EXPERIMENTAL: both APIs are v1beta. Everything in this package may change
// until they reach GA; Go's compatibility promise does not apply yet.
//
// gx never talks HTTP itself. Every call goes through the generated client
// held by a *genai.Client (auth, retries, automatic continuation and
// transport all live there). Each call accepts WithRaw to edit the generated
// request before it is sent, and each result exposes Raw() to reach the
// generated response, so new API fields are usable on day 0.
//
// API errors returned by gx can be inspected with
// errors.As(err, &genai.APIError{}), like the rest of the genai package, and
// still unwrap to the generated error types in
// google.golang.org/genai/interactions/models/apierrors.
package gx

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"google.golang.org/genai"
	"google.golang.org/genai/interactions/models/apierrors"
	dec "google.golang.org/genai/interactions/models/decisions"
	ix "google.golang.org/genai/interactions/models/interactions"
	ops "google.golang.org/genai/interactions/models/operations"
)

// Client gives access to the Decisions and Interactions APIs. Create one with
// New. A Client is safe for concurrent use if the wrapped *genai.Client is.
type Client struct {
	c *genai.Client
}

// New wraps an existing *genai.Client. Configuration (API key, backend, base
// URL, retries) is taken from c.
func New(c *genai.Client) *Client {
	return &Client{c: c}
}

// Raw returns the wrapped *genai.Client, for operations gx does not cover.
func (c *Client) Raw() *genai.Client {
	return c.c
}

// ---------------------------------------------------------------- inputs

// Input is what Interact and InteractStream send to the model. Build one
// with Text, Contents or History.
type Input interface {
	interactionsInput() ix.InteractionsInput
	// asSteps renders the input as conversation steps (used to resend the
	// whole conversation when the tool loop runs with store=false).
	asSteps() []ix.Step
}

// DecisionInput is an Input that Decide also accepts. Text and Contents
// return one; History does not, because a conversation history is not a
// valid decision input.
type DecisionInput interface {
	Input
	decisionInput() (dec.Input, error)
}

// Text returns a plain-text input.
func Text(s string) DecisionInput { return textInput(s) }

// Contents returns a multimodal input made of content blocks, for example
// ix.NewContent(ix.ImageContent{...}). Decide accepts only the audio,
// document, image, text and video variants; anything else is rejected before
// the request is sent.
func Contents(c ...ix.Content) DecisionInput { return contentsInput(c) }

// History returns a full conversation as input, for stateless use (for
// example together with WithRaw setting Store to false). It is not a valid
// decision input.
func History(steps ...ix.Step) Input { return historyInput(steps) }

type textInput string

func (t textInput) interactionsInput() ix.InteractionsInput {
	return ix.NewInteractionsInput(string(t))
}

func (t textInput) asSteps() []ix.Step {
	return []ix.Step{ix.NewStep(ix.UserInputStep{Content: []ix.Content{ix.NewContent(ix.TextContent{Text: string(t)})}})}
}

func (t textInput) decisionInput() (dec.Input, error) { return dec.NewInput(string(t)), nil }

type contentsInput []ix.Content

func (c contentsInput) interactionsInput() ix.InteractionsInput {
	return ix.NewInteractionsInput([]ix.Content(c))
}

func (c contentsInput) asSteps() []ix.Step {
	return []ix.Step{ix.NewStep(ix.UserInputStep{Content: []ix.Content(c)})}
}

func (c contentsInput) decisionInput() (dec.Input, error) {
	out := make([]dec.DecisionInputContent, 0, len(c))
	for i, item := range c {
		var d dec.DecisionInputContent
		switch {
		case item.AudioContent != nil:
			d = dec.NewDecisionInputContent(*item.AudioContent)
		case item.DocumentContent != nil:
			d = dec.NewDecisionInputContent(*item.DocumentContent)
		case item.ImageContent != nil:
			d = dec.NewDecisionInputContent(*item.ImageContent)
		case item.TextContent != nil:
			d = dec.NewDecisionInputContent(*item.TextContent)
		case item.VideoContent != nil:
			d = dec.NewDecisionInputContent(*item.VideoContent)
		default:
			return dec.Input{}, fmt.Errorf("gx: input: content %d has type %q, decisions accept audio, document, image, text or video", i, item.Type)
		}
		out = append(out, d)
	}
	return dec.NewInput(out), nil
}

type historyInput []ix.Step

func (h historyInput) interactionsInput() ix.InteractionsInput {
	return ix.NewInteractionsInput([]ix.Step(h))
}

func (h historyInput) asSteps() []ix.Step { return append([]ix.Step(nil), h...) }

// ---------------------------------------------------------------- raw hooks

// RawOption is returned by WithRaw. It can be passed to both Interact-style
// calls and Decide.
type RawOption interface {
	InteractOption
	DecideOption
}

// WithRaw registers f to edit the generated request right before it is sent
// (after gx has filled it in). Use it to set fields gx does not expose yet.
// The request type selects the operation: pass a
// func(*operations.CreateInteractionRequest) to Interact, InteractStream or
// InteractAs, and a func(*operations.CreateDecisionRequest) to Decide. Passing
// the wrong kind is an error, reported before anything is sent.
//
// For Interact with tools, f runs on every request of the tool-call loop.
func WithRaw[R ops.CreateInteractionRequest | ops.CreateDecisionRequest](f func(*R)) RawOption {
	return rawOption[R]{f: f}
}

type rawOption[R ops.CreateInteractionRequest | ops.CreateDecisionRequest] struct {
	f func(*R)
}

func (o rawOption[R]) applyInteract(c *interactConfig) error {
	f, ok := any(o.f).(func(*ops.CreateInteractionRequest))
	if !ok {
		return fmt.Errorf("gx: WithRaw: got a %T hook, Interact needs func(*operations.CreateInteractionRequest)", o.f)
	}
	if f == nil {
		return errors.New("gx: WithRaw: hook is nil")
	}
	c.raw = append(c.raw, f)
	return nil
}

func (o rawOption[R]) applyDecide(c *decideConfig) error {
	f, ok := any(o.f).(func(*ops.CreateDecisionRequest))
	if !ok {
		return fmt.Errorf("gx: WithRaw: got a %T hook, Decide needs func(*operations.CreateDecisionRequest)", o.f)
	}
	if f == nil {
		return errors.New("gx: WithRaw: hook is nil")
	}
	c.raw = append(c.raw, f)
	return nil
}

// ---------------------------------------------------------------- errors

// apiError adapts a generated API error to genai.APIError (the error type the
// rest of the genai package returns) while keeping the original in the chain.
type apiError struct {
	err error
	api genai.APIError
}

func (e *apiError) Error() string { return e.err.Error() }
func (e *apiError) Unwrap() error { return e.err }

// As lets errors.As(err, &genai.APIError{}) succeed.
func (e *apiError) As(target any) bool {
	if p, ok := target.(*genai.APIError); ok {
		*p = e.api
		return true
	}
	return false
}

func wrapErr(err error) error {
	if err == nil {
		return nil
	}
	var api genai.APIError
	if errors.As(err, &api) {
		return err // already adapted
	}
	var ce *apierrors.CreateInteractionClientError
	var se *apierrors.CreateInteractionServerError
	var ae *apierrors.APIError
	switch {
	case errors.As(err, &ce):
		api = fromInteractionError(ce.Error_, statusOf(ce.HTTPMeta.Response))
	case errors.As(err, &se):
		api = fromInteractionError(se.Error_, statusOf(se.HTTPMeta.Response))
	case errors.As(err, &ae):
		api = genai.APIError{Code: ae.StatusCode, Message: ae.Message}
		var body struct {
			Error struct {
				Code    any    `json:"code"`
				Status  string `json:"status"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal([]byte(ae.Body), &body) == nil {
			api.Status = body.Error.Status
			if s, ok := body.Error.Code.(string); ok && api.Status == "" {
				api.Status = strings.ToUpper(s)
			}
			if body.Error.Message != "" {
				api.Message = body.Error.Message
			}
		}
	default:
		return err
	}
	return &apiError{err: err, api: api}
}

func statusOf(r *http.Response) int {
	if r == nil {
		return 0
	}
	return r.StatusCode
}

func fromInteractionError(e ix.Error, httpStatus int) genai.APIError {
	a := genai.APIError{Code: httpStatus}
	if e.Message != nil {
		a.Message = *e.Message
	}
	if e.Code != nil {
		a.Status = strings.ToUpper(*e.Code)
	}
	return a
}
