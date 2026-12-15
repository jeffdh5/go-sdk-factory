# INVENTORY: Decisions + Interactions (generated go-genai client)

Source of truth: generated models under `google.golang.org/genai/interactions/models/...`
(no OpenAPI file). Both APIs are generated from OpenAPI doc version **v1beta**
(`interactions/genai.go`).

## Operations in scope

| Op | Generated call | Request | Response |
|---|---|---|---|
| CreateDecision | `(*interactions.Decisions).Create(ctx, operations.CreateDecisionRequest, ...operations.Option)` | `operations.CreateDecisionRequest{APIVersion *string, Body decisions.CreateDecisionRequest}` | `*operations.CreateDecisionResponse{HTTPMeta, CreateDecisionResponse *decisions.CreateDecisionResponse}` |
| CreateInteraction (unary) | `(*interactions.Interactions).Create(...)` (hand-written wrapper over generated `createOnce`, adds automatic continuation) | `operations.CreateInteractionRequest{APIVersion *string, Body CreateInteractionRequestBody}` | `*operations.CreateInteractionResponse{Interaction *interactions.Interaction}` |
| CreateInteraction (stream) | same call, `Body.Stream=true` | same | `...{InteractionSSEStreamEvent *stream.EventStream[InteractionSSEStreamEvent]}` (Next/Value/Err/Close cursor; ends on `data: [DONE]`) |

Out of scope (not wrapped): Get/Delete/Cancel interaction, agents, environments,
webhooks, files, triggers, voices, templates, credentials.

## Request types

### decisions.CreateDecisionRequest
- `Input` **Required**. Union (no discriminator, best-candidate unmarshal): `string | DecisionInputContent | []DecisionInputContent`.
  - `DecisionInputContent` oneOf on `type`: `audio | document | image | text | video` (each an `interactions.*Content`).
- `Model` **Required** `string`. Doc: "Format: `models/{model}`."
- `Questions` **Required** `map[string]Question`. "keyed by caller-defined unique question identifiers (at least 1 question)".

### decisions.Question (oneOf on `type`)
| variant | `type` | fields |
|---|---|---|
| `NoulQuestion` (binary true/false) | `noul` | `Instructions` **Required** (union `string | DecisionInstructionContent | []DecisionInstructionContent`, "At least one content block is required"); `Criteria *NoulCriteria` optional (`TrueDescription *string`, `FalseDescription *string`, both optional) |
| `ChoiceQuestion` (single-select) | `choice` | `Criteria map[string]string` **Required**, "between 2 and 255 options", option ID -> optional description; "Option IDs must be non-empty with no control characters or leading/trailing whitespace"; `Instructions` **Required** (same union) |
| `ScoreQuestion` (rubric) | `score` | `Criteria []string` **Required**, "between 2 and 255 non-empty levels", index i = level value i; `Instructions` **Required** (same union) |

- `DecisionInstructionContent` oneOf on `type`: only `text` (`interactions.TextContent`).

### interactions.CreateModelInteraction (the `CreateInteractionRequestBody` model variant)
Body union `CreateInteractionRequestBody` = `CreateAgentInteraction | CreateModelInteraction` (agent: out of scope).

| field | req? | notes |
|---|---|---|
| `Model Model` | **Required** (non-pointer, no omitzero) | string enum `interactions.Model`; plain names e.g. `gemini-3.8-flash` (no `models/` prefix) |
| `Input *InteractionsInput` | optional in schema | union `string | Content | []Content | []Step` (+Unknown) |
| `SystemInstruction *string` | opt | |
| `Tools []Tool` | opt | Tool oneOf on `type`: code_execution, computer_use, file_search, **function**, google_maps, google_search, mcp_server, retrieval, tool_search, url_context |
| `ResponseFormat *CreateModelInteractionResponseFormat` | opt | union `ResponseFormat | []ResponseFormat`; `ResponseFormat` = Audio/Image/**Text**/Video ResponseFormat or `map[string]any` |
| `ResponseMimeType *string` | opt, **Deprecated** | "This is required if response_format is set." |
| `PreviousInteractionID *string` | opt | stateful continuation of a conversation |
| `Store *bool` | opt | "Whether to store the response and request for later retrieval" (default true per core continuation docs) |
| `Stream *bool` | opt | selects SSE vs JSON response |
| `Background *bool` | opt | core: `background=true` + `WithAutomaticContinuation(false)` -> `ErrAutomaticContinuationWithBackground` before sending |
| `ContinuationToken *string` | opt | resume long decode (core automates this) |
| `GenerationConfig *GenerationConfig` | opt | max_output_tokens, seed, stop_sequences, thinking_*, `ToolChoice` (union `ToolChoiceType` enum auto/any/none/validated or `ToolChoiceConfig{AllowedTools}`), `StreamFunctionCallArguments`, deprecated temperature/top_p/image_config |
| `Labels map[string]string` | opt | "keys and values no longer than 63 characters (Unicode codepoints) ... only lowercase letters, numeric characters, underscores, and dashes. International characters are allowed. Label values are optional. Label keys must start with a letter." |
| `SafetySettings`, `ServiceTier`, `CacheControl`, `CachedContent` (Deprecated), `Environment`, `WebhookConfig`, `ResponseModalities` (Deprecated) | opt | not wrapped; reachable via WithRaw |

### interactions.Function (tool variant `function`)
- `Name *string` (optional in schema!), `Description *string`, `Parameters any` (JSON Schema subset; minLength/maxLength/minProperties/maxProperties/uniqueItems/contains/minContains/maxContains ignored), `ShortDescription *string`, `DeferLoading *bool`.

### interactions.TextResponseFormat
- `MimeType *TextResponseFormatMimeType` (`application/json` | `text/plain`), `Schema map[string]any` "Only applicable when mime_type is application/json"; same JSON-Schema subset caveat; "`minItems` and `maxItems` are enforced"; too-complex schemas -> 400.

### Input steps used by the tool loop
- `UserInputStep{Content []Content}` (`user_input`)
- `FunctionResultStep{CallID string` **Required**`, Name *string, IsError *bool, Result FunctionResultStepResultUnion` **Required**`}` (`function_result`)
  - `Result` union: `string | []FunctionResultSubcontent | FunctionResultStepResult` (the last is an **empty struct** in the generated code: an arbitrary JSON object result cannot be expressed through it).

## Response types

### decisions.CreateDecisionResponse
- `Answers map[string]Answer` (keyed by question id), `PromptFeedback *PromptFeedback{BlockReason *BlockReason (safety|other|blocklist|prohibited_content|image_safety), BlockReasonMessage *string}` ("If set, the input was blocked and no answers are returned"), `Usage *interactions.Usage`.
- `Answer` oneOf on `type` (+Unknown):
  - `NoulAnswer{Noul float64 /* P(true) in [0.01,0.99] */, Confidence float64 /* max(noul,1-noul) */}`
  - `ChoiceAnswer{Choice string, Confidence float64, Probabilities map[string]float64}`
  - `ScoreAnswer{Score float64 /* expected value sum k*p_k */, Confidence float64, Probabilities map[string]float64, Legend map[string]string}`

### interactions.Interaction
- `ID *string` (Required, output only), `Status InteractionStatus` (in_progress, requires_action, completed, failed, cancelled, incomplete, budget_exceeded, queued, requires_continuation), `Steps []Step`, `Created/Updated *string` (ISO 8601), `Usage *Usage`, `Errors []Error`, SDK-added `OutputText *string`, `OutputImage/Audio/Video`, `ContinuationIds []string`.
- `Step` oneOf on `type` (24 variants + Unknown). In scope: `model_output` (`ModelOutputStep{Content []Content, Error *Status}`), `function_call` (`FunctionCallStep{ID, Name string, Arguments map[string]any}` all Required), `function_result`, `thought`, `user_input`.
- `Content` oneOf on `type`: audio, document, image, text, video (+Unknown).

### Stream: interactions.InteractionSSEStreamEvent{Data InteractionSSEEvent}
- `InteractionSSEEvent` oneOf on `event_type` (+Unknown): `interaction.created`, `interaction.completed` (both carry partial `InteractionSseEventInteraction{ID, Status, Steps?, Usage?, ...}`), `interaction.status_update`, `step.start{Index, Step}`, `step.delta{Index, Delta StepDeltaData}`, `step.stop{Index, Usage}`, `error{Error{Code *string, Message *string}}`.
- `StepDeltaData` oneOf on `type` (29 variants). In scope: `text` (`TextDelta{Text}`), `arguments_delta` (`ArgumentsDelta{Arguments *string}`, partial JSON when `stream_function_call_arguments`).

### Errors
- Decisions 4xx/5xx: `*apierrors.APIError{Message, StatusCode, Body}`.
- Interactions 4xx: `*apierrors.CreateInteractionClientError{Error_ interactions.Error{Code *string, Message *string}, HTTPMeta}`; 5xx: `*apierrors.CreateInteractionServerError`; schema mismatch: `*apierrors.ResponseValidationError`; continuation failure after progress: `*apierrors.ContinuationInterruptedError`.
- None of these satisfy `errors.As(err, &genai.APIError{})` (the classic house error).

## Documented limits / required / cross-field (from doc comments)

| # | constraint | where |
|---|---|---|
| L1 | decision `questions` at least 1 | CreateDecisionRequest.Questions |
| L2 | choice criteria between 2 and 255 options | ChoiceQuestion.Criteria |
| L3 | choice option IDs non-empty, no control chars, no leading/trailing whitespace | ChoiceQuestion.Criteria |
| L4 | score levels between 2 and 255, each non-empty | ScoreQuestion.Criteria |
| L5 | instructions: at least one content block | *Question.Instructions |
| L6 | decision model format `models/{model}` | CreateDecisionRequest.Model |
| L7 | label key/value <= 63 codepoints; charset; key starts with letter | CreateModelInteraction.Labels (not wrapped) |
| L8 | `schema` only applicable when mime_type is application/json | TextResponseFormat |
| L9 | `response_mime_type` required if `response_format` set (field Deprecated) | CreateModelInteraction |
| X1 | `background=true` + automatic continuation disabled -> error before send (enforced by core) | core continuation.go |
| X2 | resume with continuation_token: previous_interaction_id + no input (store=true) OR original input (store=false) | core docs |

No documented mutually-exclusive pair between `previous_interaction_id` and a full `[]Step` history input (see FLAGS.md).

## Core helpers found (reuse, do not reimplement)
- `genai.Ptr`.
- `Interactions.Create`: automatic continuation (unary hop merge, stream hop chaining, reconnects), retries, auth, transport.
- `(*interactions.Interaction).PopulateOutputProperties()` (exported): derives `OutputText` etc. from `Steps`. Run automatically on unmarshal.
- `stream.EventStream` cursor (Next/Value/Err/Close).
- **Not found in core**: Go type -> JSON Schema (`SchemaFor`), Go func -> tool + call loop for Interactions, stream accumulator for Interactions SSE events, mapping of interaction errors onto `genai.APIError`.
