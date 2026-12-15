# FLAGS: ambiguities, guesses, rules not (fully) applied

Each item says what gx does today so a reviewer can accept or overturn it.

## Rules that conflict or could not be applied as written

- **F1 (R16, experimental package).** Both APIs are generated from OpenAPI
  doc `v1beta`, so R16 says they belong in an experimental package. The pilot
  mandates import path `gx`. Kept in `gx`; the package doc says EXPERIMENTAL
  and that the Go compat promise does not apply. Needs a decision on the
  final path (for example `genai/x/...`).
- **F2 (R2 vs R13).** R2 says always return `(T, error)`; R13 says streams
  are `iter.Seq2[Event, error]`. `InteractStream` returns only the
  `iter.Seq2`, like the classic `Models.GenerateContentStream`. Errors found
  before sending come out as the only element of the sequence.
- **F3 (R10 vs R11).** `InteractAs[T]` returns `(T, error)`, so you can't
  reach the raw Interaction from it. If you need both, use
  `Interact(..., WithResponseSchema(SchemaFor[T]()))` and decode `it.Text()`
  yourself. `InteractAs` is a function, not a method (Go has no generic
  methods), so the client is its second parameter after `ctx`.
- **F4 (R8, "always via core").** Core has no helper that turns a Go type
  into a JSON Schema. `SchemaFor` is a minimal reflection-based version
  written in gx. It has no field descriptions, because no tag convention
  exists and inventing one would be a guess. It emits `additionalProperties`
  for maps, but the docs don't say whether the API's schema subset supports
  that. This belongs in core.
- **F5 (R13, accumulator).** Core has no accumulator for Interactions SSE, so
  gx has a minimal `Accumulator`. It handles lifecycle events, `step.start`,
  text and `arguments_delta` deltas, and `step.stop`. It ignores every other
  delta kind (image, audio, annotations, thought, tool-search, ...). This
  belongs in core.
- **F6 (R9, tool loop via core).** Core has no function-calling loop for
  Interactions. The loop lives in gx, but every request goes through
  `client.Interactions.Create`, so core's automatic continuation, retries and
  auth still apply on each round.
- **F7 (R5 example vs spec).** The skill says "`AskYesNo` can't take
  criteria". The spec's `NoulQuestion` does have an optional
  `NoulCriteria{true_description,false_description}`. gx follows the spec,
  exposing it as `WithTrueDescription` and `WithFalseDescription`.
- **F8 (R6, mutually exclusive fields).** The skill's own example pair,
  "previous interaction id vs full history", is **not documented** in the
  spec, so it isn't enforced. `previous_interaction_id` with `store=false`
  isn't documented either and isn't enforced. gx enforces only the pairs it
  can stand behind: `InteractAs` with `WithResponseSchema` (two sources for
  one field), and a `WithRaw` hook given to the wrong operation. Core enforces
  `background=true` with automatic continuation disabled.
- **F9 (R12, partial).** The `Step` union has 24 variants. gx adds typed
  access only for pending function calls (`FunctionCalls`) and text
  (`Text`). Every other step kind is reachable only through `Raw().Steps`.
  The `Content` input union isn't wrapped either: `Contents` takes generated
  `ix.Content` built with the generated `ix.NewContent`, which already has
  one constructor per variant.
- **F10 (errors, no rule).** None of the 18 rules covers errors, but the
  house style is `genai.APIError`. gx adapts generated errors so that
  `errors.As(err, &genai.APIError{})` works, and the original
  `*apierrors.*` type stays in the chain. Mapping (a guess): `Code` = HTTP
  status, `Status` = upper-cased string `error.code` (`invalid_argument` ->
  `INVALID_ARGUMENT`), `Message` = `error.message`. Stream `error` events
  give `Code` 0 because there is no HTTP status.

## Spec ambiguities and guesses

- **A1 Decision model name.** The spec says `Format: models/{model}`, but
  Interactions uses bare names. gx prefixes `models/` when the name has no
  `/`.
- **A2 Instructions "at least one content block".** gx sends instructions as
  a single string. It's unclear whether `""` counts as a block, so it isn't
  rejected. Only text blocks are allowed, and multi-block instructions are
  available only via `WithRaw`.
- **A3 YesNo threshold.** `YesNo` returns `noul > 0.5`. The documented range
  `[0.01, 0.99]` allows exactly 0.5, and gx reports that tie as `false`. Use
  `Confidence` or `Raw()` if that matters.
- **A4 Score meaning.** `Score` returns the documented expected value
  (`sum k*p_k`), not the most likely level. The argmax is in
  `Raw().Answers[k].ScoreAnswer.Probabilities`.
- **A5 "non-empty" levels / option IDs.** Only `""` is rejected.
  Whitespace-only score levels pass. Option IDs are also checked for
  surrounding whitespace and control characters (`unicode.IsControl`), as
  documented, plus invalid UTF-8 (a guess).
- **A6 Function result objects (likely a generator bug).** The generated
  `FunctionResultStepResult` (the object variant of `result`) is an **empty
  struct**, so any object result would serialize as `{}`. gx sends string
  results as the string variant. Any other JSON value is sent verbatim
  through the union's `Unknown` raw variant. The generator should model it as
  `map[string]any`.
- **A7 Tool name.** `Function.name` is optional in the spec. gx requires it
  because calls are dispatched by name. Name format limits aren't documented
  and aren't checked.
- **A8 Tool errors.** When a Go tool returns an error, gx sends
  `is_error: true` with `result: err.Error()`. The expected error payload
  shape isn't documented.
- **A9 How to send tool results.** Not shown in any example. Inferred from the
  `Step` union and the stateful example: send the `function_result` steps as
  `input` with `previous_interaction_id` set to the last interaction id. With
  `store=false`, gx resends the original input as steps, then the response
  steps, then the results. If the response already contains a `user_input`
  step, gx treats the response as the full transcript.
- **A10 Which calls to run.** gx runs `function_call` steps in the latest
  response that have no matching `function_result`, and only when status is
  `requires_action`. If any pending call names a tool gx doesn't have,
  nothing runs and the interaction is returned as-is (all-or-nothing).
- **A11 Loop limit and result.** The default is `DefaultMaxToolRounds = 10`,
  chosen by us with no documented default in Go genai. When the limit is hit,
  gx returns the last interaction (status `requires_action`) with a nil
  error. Only the **last** round's Interaction is returned. Earlier rounds
  aren't merged the way core merges continuation hops.
- **A12 Stream error events.** gx yields them as the error half and ends the
  stream. The docs don't say whether they're always terminal.
- **A13 Continuation hops in a stream.** The accumulator assumes step indexes
  restart at 0 in each hop (each hop is its own interaction). It detects a new
  hop by a second `interaction.created`. Not documented.
- **A14 Deprecated `response_mime_type`.** The doc says it is "required if
  response_format is set", but the field is deprecated and the official
  structured-output example doesn't set it. gx doesn't set it.
- **A15 Labels.** The documented limits (<= 63 codepoints, charset, key starts
  with a letter) aren't checked because there's no `WithLabels`; labels are
  available only via `WithRaw`. The charset text also contradicts itself
  ("only lowercase letters ... International characters are allowed").
- **A16 Empty input.** `Text("")`, `Contents()` and `History()` aren't
  rejected. The spec says input is required but doesn't say it must be
  non-empty. gx does reject an empty model, a nil input,
  `WithPreviousInteraction("")` and negative `WithMaxToolRounds`.
- **A17 `Created` timestamp.** Documented as ISO 8601 `YYYY-MM-DDThh:mm:ssZ`.
  gx parses RFC 3339 and returns `ok=false` on failure.
- **A18 Model parameter type.** `Interact` takes `model string`, like the
  classic API, rather than the generated `ix.Model` enum. Typed constants need
  `string(ix.ModelGemini38Flash)`.
- **A19 Not exposed (by choice, via escape hatches).** The raw `HTTPMeta` of
  responses (`Raw()` returns the model, not the operations wrapper),
  per-call `operations.Option` (retries, timeout), server-side tools (search,
  code execution, MCP, ...), generation config, safety settings, background,
  and continuation token are all reachable via `WithRaw` or `Client.Raw()`.

## Rules that were unclear

- **R18 scope.** We read "every exported symbol" to include methods and
  constants: 58 symbols, all with a runnable `Example` (62 examples total).
  Examples for sealed interfaces (`Input`, `DecisionInput`, `InteractOption`,
  `DecideOption`) are necessarily a bit artificial.
- **R2 for constructors.** A constructor returning `(T, error)` would break
  composition in maps and variadics (`map[string]Question{...}`,
  `WithTools(...)`). So `AskChoice`, `AskScore` and `NewTool` record their
  error, and the call returns it, naming the field, before sending. R2 is
  read as applying to calls only.
- **R14 "WithRaw(func(*GeneratedRequest))".** For Interactions, the generated
  request is `operations.CreateInteractionRequest`, whose body is a union. The
  hook therefore writes `r.Body.CreateModelInteraction.X`. One generic
  `WithRaw[R]` serves both operations, and a hook given to the wrong one
  errors before sending.
