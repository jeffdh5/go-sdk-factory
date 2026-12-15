# gx public surface (designed before implementation)

Imports abbreviated: `ix` = genai/interactions/models/interactions,
`dec` = genai/interactions/models/decisions, `ops` = genai/interactions/models/operations.

## Client
- `type Client struct` — wraps `*genai.Client`. (R15: every call goes through the generated client.)
- `func New(c *genai.Client) *Client` — (R15)
- `func (c *Client) Raw() *genai.Client` — (R14)

## Inputs (sealed unions)
- `type Input interface` — what Interact accepts. (R4)
- `type DecisionInput interface { Input; ... }` — the subset Decide accepts; history is not a decision input, so it is unrepresentable there. (R4, R5)
- `func Text(s string) DecisionInput` — (R4)
- `func Contents(c ...ix.Content) DecisionInput` — multimodal; Unknown content rejected before send by Decide. (R4, R7)
- `func History(steps ...ix.Step) Input` — full conversation for stateless use. (R4)

## Decisions
- `func (c *Client) Decide(ctx, model string, input DecisionInput, questions map[string]Question, opts ...DecideOption) (*Decision, error)` — (R1, R2, R3, R7: >=1 question; question errors reported with their key)
- `type Question struct` — opaque, one constructor per variant. (R4)
- `func AskYesNo(instructions string, opts ...YesNoOption) Question` — noul. (R4, R5)
- `type YesNoOption` / `func WithTrueDescription(s string) YesNoOption` / `func WithFalseDescription(s string) YesNoOption` — optional NoulCriteria. (R1)
- `func AskChoice(instructions string, options map[string]string) Question` — (R4, R5, R7: 2–255 options, ID charset)
- `func AskScore(instructions string, levels ...string) Question` — (R4, R5, R7: 2–255 non-empty levels)
- `type DecideOption interface` — (R1)
- `type Decision struct`
  - `func (d *Decision) YesNo(key string) (bool, bool)` — (R11, R12)
  - `func (d *Decision) Choice(key string) (string, bool)` — (R11, R12)
  - `func (d *Decision) Score(key string) (float64, bool)` — (R11, R12)
  - `func (d *Decision) Confidence(key string) (float64, bool)` — field common to every variant. (R11, R12)
  - `func (d *Decision) Blocked() (dec.BlockReason, bool)` — prompt_feedback. (R12)
  - `func (d *Decision) Raw() *dec.CreateDecisionResponse` — (R11, R14)

## Interactions
- `func (c *Client) Interact(ctx, model string, input Input, opts ...InteractOption) (*Interaction, error)` — runs the tool-call loop through the core client when local tools are given. (R1, R2, R3, R9, R15)
- `func (c *Client) InteractStream(ctx, model string, input Input, opts ...InteractOption) iter.Seq2[Event, error]` — (R13; house style of `Models.GenerateContentStream`; see FLAGS F-R2 for R2 conflict)
- `func InteractAs[T any](ctx, c *Client, model string, input Input, opts ...InteractOption) (T, error)` — (R8, R10)
- `func SchemaFor[T any]() (map[string]any, error)` — (R8; no core helper -> minimal, flagged)
- `type InteractOption interface` — (R1)
- `func WithSystemInstruction(s string) InteractOption` — (R1)
- `func WithPreviousInteraction(id string) InteractOption` — (R1)
- `func WithTools(tools ...Tool) InteractOption` — (R1, R9)
- `func WithMaxToolRounds(n int) InteractOption` — bounds the loop; 0 disables auto-execution. (R1, R9, R7: n >= 0)
- `const DefaultMaxToolRounds = 10` — added during implementation so the default is documented, not magic. (R18; value is a guess, FLAGS A11)
- `func WithResponseSchema(schema map[string]any) InteractOption` — JSON output with an explicit schema; Go-type form is `InteractAs[T]`/`SchemaFor[T]`. (R1, R8)
- `type RawOption interface { InteractOption; DecideOption }`
- `func WithRaw[R ops.CreateInteractionRequest | ops.CreateDecisionRequest](f func(*R)) RawOption` — mutate the generated request last; a raw hook for the other operation is an error before send. (R14, R6)
- `type Tool struct` — (R9)
- `func NewTool[In, Out any](name, description string, fn func(context.Context, In) (Out, error)) Tool` — schema from `In` via SchemaFor. (R8, R9)
- `type Interaction struct`
  - `func (it *Interaction) ID() string` — (R11, R17)
  - `func (it *Interaction) Status() ix.InteractionStatus` — (R11)
  - `func (it *Interaction) Text() string` — (R11; reads core-derived OutputText)
  - `func (it *Interaction) FunctionCalls() []*ix.FunctionCallStep` — (R11, R12)
  - `func (it *Interaction) Created() (time.Time, bool)` — (R11, R12)
  - `func (it *Interaction) Raw() *ix.Interaction` — (R11, R14)
- `type Event struct` — one SSE event. (R13)
  - `func (e Event) Text() string` — text delta or "". (R11)
  - `func (e Event) Delta() (*ix.StepDelta, bool)` — (R12)
  - `func (e Event) StepStart() (*ix.StepStart, bool)` — (R12)
  - `func (e Event) StepStop() (*ix.StepStop, bool)` — (R12)
  - `func (e Event) InteractionCreated() (*ix.InteractionSseEventInteraction, bool)` — (R12)
  - `func (e Event) InteractionCompleted() (*ix.InteractionSseEventInteraction, bool)` — (R12)
  - `func (e Event) StatusUpdate() (*ix.InteractionStatusUpdate, bool)` — (R12)
  - `func (e Event) Raw() *ix.InteractionSSEStreamEvent` — (R14)
  - `error` events are yielded as the `error` half of the pair (as `genai.APIError`).
- `type Accumulator struct` — minimal (no core accumulator; flagged). (R13)
  - `func (a *Accumulator) Add(e Event)`
  - `func (a *Accumulator) Interaction() *Interaction` — (R11)

## Constructor errors
- `AskChoice`/`AskScore`/`NewTool` cannot return `(T, error)` without breaking composition in a map/variadic; they record the error and the call (`Decide`/`Interact`) returns it, naming the field, before sending. (R2 read as applying to calls; R7)

## Errors (not covered by the 18 rules; house style)
- Every API error returned by gx satisfies `errors.As(err, &genai.APIError{})` and still unwraps to the generated error type (`*apierrors.CreateInteractionClientError`, `*apierrors.APIError`, ...). No new exported symbol.

## Package
- package `gx`, doc marks it EXPERIMENTAL (v1beta) — R16 conflict with required import path flagged.
