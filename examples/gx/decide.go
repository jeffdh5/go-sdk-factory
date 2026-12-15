package gx

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	dec "google.golang.org/genai/interactions/models/decisions"
	ops "google.golang.org/genai/interactions/models/operations"
)

// Limits documented on the generated decision question models.
const (
	minOptions = 2
	maxOptions = 255
)

// Question is one decision question. Build it with AskYesNo, AskChoice or
// AskScore; the zero Question is invalid.
type Question struct {
	q   dec.Question
	err error
	set bool
}

// YesNoOption configures AskYesNo.
type YesNoOption func(*dec.NoulCriteria)

// WithTrueDescription describes what the "true" (yes) outcome means.
func WithTrueDescription(s string) YesNoOption {
	return func(c *dec.NoulCriteria) { c.TrueDescription = &s }
}

// WithFalseDescription describes what the "false" (no) outcome means.
func WithFalseDescription(s string) YesNoOption {
	return func(c *dec.NoulCriteria) { c.FalseDescription = &s }
}

// AskYesNo asks a binary (true/false) question. The answer is read with
// Decision.YesNo.
func AskYesNo(instructions string, opts ...YesNoOption) Question {
	nq := dec.NoulQuestion{Instructions: dec.NewNoulQuestionInstructions(instructions)}
	if len(opts) > 0 {
		var c dec.NoulCriteria
		for _, o := range opts {
			o(&c)
		}
		nq.Criteria = &c
	}
	return Question{q: dec.NewQuestion(nq), set: true}
}

// AskChoice asks the model to pick exactly one of options. options maps each
// option ID to an optional description or rubric (use "" for none). The API
// requires 2–255 options, and option IDs must be non-empty with no control
// characters and no leading or trailing whitespace; this is checked before
// the request is sent. The answer is read with Decision.Choice.
func AskChoice(instructions string, options map[string]string) Question {
	q := Question{set: true}
	if n := len(options); n < minOptions || n > maxOptions {
		q.err = fmt.Errorf("choice needs %d–%d options, got %d", minOptions, maxOptions, n)
		return q
	}
	for _, id := range sortedKeys(options) {
		if err := checkOptionID(id); err != nil {
			q.err = err
			return q
		}
	}
	q.q = dec.NewQuestion(dec.ChoiceQuestion{
		Criteria:     options,
		Instructions: dec.NewChoiceQuestionInstructions(instructions),
	})
	return q
}

func checkOptionID(id string) error {
	if id == "" {
		return errors.New("choice option ID must be non-empty")
	}
	if !utf8.ValidString(id) {
		return fmt.Errorf("choice option ID %q is not valid UTF-8", id)
	}
	if strings.TrimSpace(id) != id {
		return fmt.Errorf("choice option ID %q has leading or trailing whitespace", id)
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return fmt.Errorf("choice option ID %q contains a control character", id)
		}
	}
	return nil
}

// AskScore asks the model to grade on a discrete rubric. levels[i] describes
// numeric level i (0-based). The API requires 2–255 non-empty levels; this is
// checked before the request is sent. The answer is read with Decision.Score.
func AskScore(instructions string, levels ...string) Question {
	q := Question{set: true}
	if n := len(levels); n < minOptions || n > maxOptions {
		q.err = fmt.Errorf("score needs %d–%d levels, got %d", minOptions, maxOptions, n)
		return q
	}
	for i, l := range levels {
		if l == "" {
			q.err = fmt.Errorf("score level %d is empty", i)
			return q
		}
	}
	q.q = dec.NewQuestion(dec.ScoreQuestion{
		Criteria:     append([]string(nil), levels...),
		Instructions: dec.NewScoreQuestionInstructions(instructions),
	})
	return q
}

// DecideOption configures Decide. The only DecideOption today is WithRaw.
type DecideOption interface {
	applyDecide(*decideConfig) error
}

type decideConfig struct {
	raw []func(*ops.CreateDecisionRequest)
}

// Decide evaluates questions (keyed by caller-chosen IDs, at least one)
// against a shared input in a single call.
//
// model may be given as "gemini-3.8-flash" or "models/gemini-3.8-flash"; the
// API wants the latter, so a bare name is prefixed with "models/".
func (c *Client) Decide(ctx context.Context, model string, input DecisionInput, questions map[string]Question, opts ...DecideOption) (*Decision, error) {
	var cfg decideConfig
	for _, o := range opts {
		if o == nil {
			continue
		}
		if err := o.applyDecide(&cfg); err != nil {
			return nil, err
		}
	}
	if model == "" {
		return nil, errors.New("gx: model is required")
	}
	if !strings.Contains(model, "/") {
		model = "models/" + model
	}
	if input == nil {
		return nil, errors.New("gx: input is required")
	}
	in, err := input.decisionInput()
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, errors.New("gx: questions: need at least 1 question, got 0")
	}
	qs := make(map[string]dec.Question, len(questions))
	for _, k := range sortedKeys(questions) {
		q := questions[k]
		if !q.set {
			return nil, fmt.Errorf("gx: questions[%q]: zero Question, build it with AskYesNo, AskChoice or AskScore", k)
		}
		if q.err != nil {
			return nil, fmt.Errorf("gx: questions[%q]: %w", k, q.err)
		}
		qs[k] = q.q
	}
	req := ops.CreateDecisionRequest{Body: dec.CreateDecisionRequest{
		Model:     model,
		Input:     in,
		Questions: qs,
	}}
	for _, f := range cfg.raw {
		f(&req)
	}
	res, err := c.c.Decisions.Create(ctx, req)
	if err != nil {
		return nil, wrapErr(err)
	}
	if res == nil || res.CreateDecisionResponse == nil {
		return nil, errors.New("gx: decisions: empty response")
	}
	return &Decision{raw: res.CreateDecisionResponse}, nil
}

// Decision is the result of Decide.
type Decision struct {
	raw *dec.CreateDecisionResponse
}

func (d *Decision) answer(key string) (dec.Answer, bool) {
	if d == nil || d.raw == nil {
		return dec.Answer{}, false
	}
	a, ok := d.raw.Answers[key]
	return a, ok
}

// YesNo returns the answer to the AskYesNo question key: true when the
// calibrated probability of "true" is above 0.5. ok is false if key has no
// yes/no answer.
func (d *Decision) YesNo(key string) (yes bool, ok bool) {
	a, ok := d.answer(key)
	if !ok || a.NoulAnswer == nil {
		return false, false
	}
	return a.NoulAnswer.Noul > 0.5, true
}

// Choice returns the option ID picked for the AskChoice question key. ok is
// false if key has no choice answer.
func (d *Decision) Choice(key string) (choice string, ok bool) {
	a, ok := d.answer(key)
	if !ok || a.ChoiceAnswer == nil {
		return "", false
	}
	return a.ChoiceAnswer.Choice, true
}

// Score returns the probability-weighted expected level for the AskScore
// question key (between 0 and len(levels)-1). ok is false if key has no score
// answer.
func (d *Decision) Score(key string) (score float64, ok bool) {
	a, ok := d.answer(key)
	if !ok || a.ScoreAnswer == nil {
		return 0, false
	}
	return a.ScoreAnswer.Score, true
}

// Confidence returns the calibrated confidence in [0, 1] of the answer to
// question key, whatever its kind. ok is false if there is no known answer.
func (d *Decision) Confidence(key string) (confidence float64, ok bool) {
	a, ok := d.answer(key)
	if !ok {
		return 0, false
	}
	switch {
	case a.NoulAnswer != nil:
		return a.NoulAnswer.Confidence, true
	case a.ChoiceAnswer != nil:
		return a.ChoiceAnswer.Confidence, true
	case a.ScoreAnswer != nil:
		return a.ScoreAnswer.Confidence, true
	}
	return 0, false
}

// Blocked reports whether the input was blocked by content filters, in which
// case no answers are returned.
func (d *Decision) Blocked() (reason dec.BlockReason, blocked bool) {
	if d == nil || d.raw == nil || d.raw.PromptFeedback == nil || d.raw.PromptFeedback.BlockReason == nil {
		return "", false
	}
	return *d.raw.PromptFeedback.BlockReason, true
}

// Raw returns the generated response, with probabilities, usage and any
// field gx does not expose.
func (d *Decision) Raw() *dec.CreateDecisionResponse {
	if d == nil {
		return nil
	}
	return d.raw
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
