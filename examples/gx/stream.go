package gx

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"strings"

	"google.golang.org/genai"
	ix "google.golang.org/genai/interactions/models/interactions"
	ops "google.golang.org/genai/interactions/models/operations"
)

// Event is one server-sent event of a streamed interaction. Use the typed
// accessors to read it; each returns ok=false for other event kinds.
// "error" events are not yielded as Events: InteractStream yields them as
// the error half of the pair, as a genai.APIError.
type Event struct {
	raw *ix.InteractionSSEStreamEvent
}

func (e Event) data() ix.InteractionSSEEvent {
	if e.raw == nil {
		return ix.InteractionSSEEvent{}
	}
	return e.raw.Data
}

// Text returns the text carried by a text delta, or "" for any other event.
func (e Event) Text() string {
	d, ok := e.Delta()
	if !ok || d.Delta.TextDelta == nil {
		return ""
	}
	return d.Delta.TextDelta.Text
}

// Delta returns the event if it is a step.delta (incremental output of step
// Index).
func (e Event) Delta() (*ix.StepDelta, bool) {
	d := e.data().StepDelta
	return d, d != nil
}

// StepStart returns the event if it is a step.start.
func (e Event) StepStart() (*ix.StepStart, bool) {
	d := e.data().StepStart
	return d, d != nil
}

// StepStop returns the event if it is a step.stop.
func (e Event) StepStop() (*ix.StepStop, bool) {
	d := e.data().StepStop
	return d, d != nil
}

// InteractionCreated returns the (partial) interaction if the event is an
// interaction.created.
func (e Event) InteractionCreated() (*ix.InteractionSseEventInteraction, bool) {
	d := e.data().InteractionCreatedEvent
	if d == nil {
		return nil, false
	}
	return &d.Interaction, true
}

// InteractionCompleted returns the (partial) interaction if the event is an
// interaction.completed. With automatic continuation, intermediate hops also
// end with one whose status is requires_continuation.
func (e Event) InteractionCompleted() (*ix.InteractionSseEventInteraction, bool) {
	d := e.data().InteractionCompletedEvent
	if d == nil {
		return nil, false
	}
	return &d.Interaction, true
}

// StatusUpdate returns the event if it is an interaction.status_update.
func (e Event) StatusUpdate() (*ix.InteractionStatusUpdate, bool) {
	d := e.data().InteractionStatusUpdate
	return d, d != nil
}

// Raw returns the generated event, including kinds gx has no accessor for.
func (e Event) Raw() *ix.InteractionSSEStreamEvent {
	return e.raw
}

// InteractStream is the streaming form of Interact. Events are yielded as
// they arrive; stop ranging to cancel. The first non-nil error ends the
// sequence. Errors found before sending (bad options) are yielded as the
// only element.
//
// With WithTools, when a streamed turn ends waiting on local tools, they are
// run and a new streamed request continues the conversation; its events
// follow on the same sequence. Feed the events to an Accumulator to get the
// assembled Interaction.
func (c *Client) InteractStream(ctx context.Context, model string, input Input, opts ...InteractOption) iter.Seq2[Event, error] {
	return func(yield func(Event, error) bool) {
		cfg, err := newInteractConfig(model, input, opts)
		if err != nil {
			yield(Event{}, err)
			return
		}
		body := cfg.body
		for round := 0; ; round++ {
			body.Stream = genai.Ptr(true)
			req := cfg.request(body)
			it, cont := c.streamOnce(ctx, req, yield)
			if !cont || round >= cfg.maxRounds {
				return
			}
			results, ok := cfg.runTools(ctx, it)
			if !ok {
				return
			}
			body = cfg.nextBody(req, it, results)
		}
	}
}

// streamOnce streams one request. It returns the accumulated interaction and
// whether the caller may continue (no error, consumer still ranging).
func (c *Client) streamOnce(ctx context.Context, req ops.CreateInteractionRequest, yield func(Event, error) bool) (*ix.Interaction, bool) {
	res, err := c.c.Interactions.Create(ctx, req)
	if err != nil {
		yield(Event{}, wrapErr(err))
		return nil, false
	}
	if res == nil || res.InteractionSSEStreamEvent == nil {
		yield(Event{}, errors.New("gx: expected an event stream"))
		return nil, false
	}
	es := res.InteractionSSEStreamEvent
	defer es.Close()
	var acc Accumulator
	for es.Next() {
		v := *es.Value()
		ev := Event{raw: &v}
		if ee := v.Data.ErrorEvent; ee != nil {
			var e ix.Error
			if ee.Error != nil {
				e = *ee.Error
			}
			yield(ev, &apiError{err: streamError(e), api: fromInteractionError(e, 0)})
			return nil, false
		}
		acc.Add(ev)
		if !yield(ev, nil) {
			return nil, false
		}
	}
	if err := es.Err(); err != nil {
		yield(Event{}, wrapErr(err))
		return nil, false
	}
	return acc.Interaction().raw, true
}

func streamError(e ix.Error) error {
	msg := "stream error"
	if e.Message != nil {
		msg = *e.Message
	}
	if e.Code != nil {
		msg = *e.Code + ": " + msg
	}
	return errors.New("gx: " + msg)
}

// Accumulator assembles streamed Events into an Interaction. The zero value
// is ready to use. It understands step.start, text and arguments deltas,
// step.stop and the interaction lifecycle events, including the several hops
// of an automatically continued stream; other deltas are ignored (read them
// from the Events).
type Accumulator struct {
	id      string
	status  ix.InteractionStatus
	created *string
	usage   *ix.Usage
	steps   []ix.Step
	base    int // index offset of the current hop
	args    map[int]*strings.Builder
}

// Add folds one event into the accumulator.
func (a *Accumulator) Add(e Event) {
	d := e.data()
	switch {
	case d.InteractionCreatedEvent != nil:
		i := d.InteractionCreatedEvent.Interaction
		if a.id != "" { // a new continuation hop: its indexes restart at 0
			a.base = len(a.steps)
		}
		a.lifecycle(i)
	case d.InteractionCompletedEvent != nil:
		i := d.InteractionCompletedEvent.Interaction
		a.lifecycle(i)
		if len(i.Steps) > 0 {
			a.steps = append(a.steps[:a.base], i.Steps...)
		}
	case d.InteractionStatusUpdate != nil:
		a.status = ix.InteractionStatus(d.InteractionStatusUpdate.Status)
		if d.InteractionStatusUpdate.Usage != nil {
			a.usage = d.InteractionStatusUpdate.Usage
		}
	case d.StepStart != nil:
		a.set(a.base+d.StepStart.Index, cloneStep(d.StepStart.Step))
	case d.StepDelta != nil:
		a.delta(a.base+d.StepDelta.Index, d.StepDelta.Delta)
	case d.StepStop != nil:
		a.finishArgs(a.base + d.StepStop.Index)
		if d.StepStop.Usage != nil {
			a.usage = d.StepStop.Usage
		}
	}
}

func (a *Accumulator) lifecycle(i ix.InteractionSseEventInteraction) {
	a.id = i.ID
	a.status = ix.InteractionStatus(i.Status)
	if a.created == nil {
		a.created = i.Created
	}
	if i.Usage != nil {
		a.usage = i.Usage
	}
}

func (a *Accumulator) set(idx int, s ix.Step) {
	for len(a.steps) <= idx {
		a.steps = append(a.steps, ix.Step{})
	}
	a.steps[idx] = s
}

func (a *Accumulator) delta(idx int, d ix.StepDeltaData) {
	switch {
	case d.TextDelta != nil:
		if idx >= len(a.steps) || a.steps[idx].Type == "" {
			a.set(idx, ix.NewStep(ix.ModelOutputStep{}))
		}
		m := a.steps[idx].ModelOutputStep
		if m == nil {
			return
		}
		n := len(m.Content)
		if n > 0 && m.Content[n-1].TextContent != nil {
			tc := *m.Content[n-1].TextContent
			tc.Text += d.TextDelta.Text
			m.Content[n-1] = ix.NewContent(tc)
		} else {
			m.Content = append(m.Content, ix.NewContent(ix.TextContent{Text: d.TextDelta.Text}))
		}
	case d.ArgumentsDelta != nil && d.ArgumentsDelta.Arguments != nil:
		if a.args == nil {
			a.args = map[int]*strings.Builder{}
		}
		if a.args[idx] == nil {
			a.args[idx] = &strings.Builder{}
		}
		a.args[idx].WriteString(*d.ArgumentsDelta.Arguments)
	}
}

func (a *Accumulator) finishArgs(idx int) {
	b := a.args[idx]
	if b == nil || idx >= len(a.steps) || a.steps[idx].FunctionCallStep == nil {
		return
	}
	var args map[string]any
	if json.Unmarshal([]byte(b.String()), &args) == nil {
		a.steps[idx].FunctionCallStep.Arguments = args
	}
	delete(a.args, idx)
}

// cloneStep copies the parts of a step the accumulator mutates, so events
// already handed to the caller are not changed.
func cloneStep(s ix.Step) ix.Step {
	if s.ModelOutputStep != nil {
		m := *s.ModelOutputStep
		m.Content = append([]ix.Content(nil), m.Content...)
		s.ModelOutputStep = &m
	}
	if s.FunctionCallStep != nil {
		f := *s.FunctionCallStep
		s.FunctionCallStep = &f
	}
	return s
}

// Interaction returns what has been accumulated so far. Text and
// FunctionCalls work as on a non-streamed Interaction.
func (a *Accumulator) Interaction() *Interaction {
	for idx := range a.args {
		a.finishArgs(idx)
	}
	it := &ix.Interaction{Status: a.status, Created: a.created, Usage: a.usage}
	if a.id != "" {
		id := a.id
		it.ID = &id
	}
	for _, s := range a.steps {
		if s.Type != "" {
			it.Steps = append(it.Steps, cloneStep(s))
		}
	}
	it.PopulateOutputProperties()
	return &Interaction{raw: it}
}
