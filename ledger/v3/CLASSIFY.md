# Classification of D1–D82

id | old needs-human | new class | new needs-human | reason

D1 | n | trace | n | import path mandated by task; R16 met by package doc
D2 | y | decision | y | own Config struct vs *genai.ClientConfig both pass R15/R24; public ctor, breaking
D3 | n | decision | y | sub-clients vs flat (reference is flat under client.evals) both pass R17; public shape, breaking
D4 | y | decision | y | Score/CRUD vs EvaluateInstances/Evaluate all defensible under R3; med; public names
D5 | y | decision | y | one runtime-checked Option vs typed families both pass R1; med; public types
D6 | y | trace | n | returning a bare string has no Raw(); R14 + R2 force the resource
D7 | n | trace | n | server returns an LRO for every delete; dropping it violates R20
D8 | y | trace | n | R20 forces a handle; typing an absent response would invent logic; typed result now decided in D62
D9 | n | trace | n | auto-paging-only iterator breaks R2 (T, error); reference returns one page
D10 | n | trace | n | query order is invisible to callers
D11 | n | trace | n | mirrors reference name stripping (business logic); quirk is S9
D12 | n | decision | n | B mirrors reference (broken URL) and A extends it; conf raised to high: additive, matches D11 for sibling resources
D13 | n | decision | n | B (only where reference checks) also valid; high conf, behavior only
D14 | n | trace | n | wire parity; server accepts the path, callers see no difference
D15 | n | trace | n | converters define the wire format
D16 | n | trace | n | R25 skip (note: LLMMetric.load/to_yaml_file are not Python-only, see D22)
D17 | n | trace | n | slice scope set by task
D18 | n | trace | n | reference says backend rejects `name`; R22
D19 | n | trace | n | oneOf → constructors (R4/R12)
D20 | n | trace | n | oneOf → constructors (R4/R6)
D21 | y | decision | y | deferred errors vs (Metric, error) both pass R4/R7; med; public shape
D22 | y | decision | y | version part now forced (D81); remaining open skip: GCS-backed prebuilt metrics, GROUNDEDNESS alias (+LLMMetric.load); med
D23 | n | trace | n | mirrors reference validators; R7/R19
D24 | n | trace | n | t_metric_for_registry raises otherwise
D25 | n | trace | n | reference fallback
D26 | n | trace | n | mirrors t_metrics → UnifiedMetric
D27 | n | trace | n | wire detail, no caller impact
D28 | y | decision | y | A (resolved names) vs B (reference create path, still unresolved in ref/12) both arguable; low
D29 | n | trace | n | oracle test sends candidate None
D30 | n | trace | n | hidden SDK step mirrored
D31 | n | trace | n | mirrors _normalize_inference_model_name
D32 | n | trace | n | hidden SDK step; dropping it drops business logic
D33 | n | trace | n | hidden SDK step mirrored
D34 | n | trace | n | mirrors _add_evaluation_run_labels
D35 | y | decision | y | exported WithStorageBaseURL/PayloadErr; mechanism open; low
D36 | y | decision | y | fetch is forced, result shape (raw items vs typed EvaluationResult) open; med
D37 | n | trace | n | oneOf → constructor per input kind (R4)
D38 | n | trace | n | reference handlers route exactly this way
D39 | y | decision | y | text-only struct vs InstanceData union both pass rules; med; breaking to retype
D40 | n | trace | n | R11/R12
D41 | y | decision | n | union + check forced (R4/R7/R22); 4 MiB vs 4 MB open but 4 MiB never pre-rejects a valid payload → conf raised to high
D42 | n | trace | n | API accepts both encodings; caller passes []byte
D43 | n | trace | n | doc: only import creates HARBOR_TASK items
D44 | y | decision | n | B fails R24; A vs narrow C open; conf raised to high: omission, additive later, ctx covers timeouts
D45 | n | trace | n | R23
D46 | n | trace | n | R14 'always'
D47 | n | trace | n | internal; B corrupts user keys
D48 | y | trace | n | genai Tool/Content/GenerationConfig are generated types; R24 forbids them
D49 | y | decision | y | tiering vs type-everything both pass rules; med
D50 | n | trace | n | internal
D51 | n | trace | n | internal
D52 | n | trace | n | reference fields are Optional[str]; rejecting '' would reject inputs the reference accepts
D53 | n | trace | n | reference computes no mask
D54 | n | trace | n | R20 + _poll_operation 5 s
D55 | n | trace | n | empty pydantic model is truthy
D56 | n | trace | n | reference raises; R6
D57 | y | decision | y | A breaks R5; B (breaking) and C open; med
D58 | y | decision | y | WithOverwrite vs ImportMode enum open; med
D59 | n | trace | n | reference sends verbatim; test asserts full name
D60 | n | decision | n | reference allows empty; conf raised to high: reference's own run path requires it, relaxing later is non-breaking
D61 | y | trace | n | reference has a dedicated method; R20 handle; B drops a feature, C claims extra scope
D62 | y | decision | y | accessor vs typed Response vs ImportOp all pass rules; med; public
D63 | n | trace | n | reference formats path verbatim; test asserts it
D64 | y | decision | y | typed SessionInput vs map+rename (C) both match reference behavior; med; breaking
D65 | n | trace | n | reference drops app_name; R22
D66 | n | trace | n | default is reference business logic
D67 | n | trace | n | R15; reference in-slice calls have no retry wrapper
D68 | y | decision | y | typed vs Raw-only both pass rules; med; breaking to retype
D69 | y | trace | n | reference now takes service_account (bcdfd1c46) → R1 option; Harbor check forced by docstring (R19)
D70 | n | decision | y | pointer-struct vs flat field shapes open (R22/R24 only restrict contents); public, breaking
D71 | n | trace | n | mirrors _resolve_harbor_inference_config; copy forced by oracle test
D72 | n | trace | n | docstring 'Required if harbor_run_config' → R19
D73 | y | trace | n | reference models it as a union variant → R4 (D19)
D74 | n | decision | n | B mirrors reference order exactly; A follows its stated intent; high, failure path only
D75 | n | trace | n | reference _IMPORT_EVALUATION_SET_TIMEOUT_SECONDS
D76 | y | decision | y | slog.Warn vs silent both valid; low
D77 | n | trace | n | oracle test
D78 | y | decision | y | typed vs map field both pass R14/R24; med; breaking to retype
D79 | n | trace | n | existing *Status mapping + R12; map would mean digging
D80 | y | decision | y | helper/full result vs none open (not Python-only math); med; review with D36
D81 | n | trace | n | default is reference business logic
D82 | y | decision | y | docs-only vs pre-send region check both arguable (R19 tension); med; high impact

## Surprises (kept separate; report upstream?)

- S1 yes — `remote_custom_function` → snake `evaluation_function` next to camel `evaluationFunction`: converter inconsistency
- S2 no — agent_data→agent_eval_data / inline_rubrics.rubrics are deliberate wire mappings
- S3 yes — create_evaluation_metric(RubricMetric.X) always raises; no predefined branch, error is unhelpful
- S4 no — obsolete since dc2ec5ef8 (S23)
- S5 yes — create_evaluation_run still passes unresolved metrics to _validate_managed_agent_metrics (evals.py ~3988), so RubricMetric objects are rejected for Gemini Agents
- S6 yes (minor) — relative `:evaluateInstances` yields `/locations/{l}/:evaluateInstances`; works only because the backend tolerates it
- S7 no — null in body is harmless
- S8 yes (minor) — failed GCS read indistinguishable from empty payload
- S9 yes — name stripping silently re-homes cross-project/location names
- S10 yes (minor) — inconsistent delete return types across resources
- S11 no — go-genai property, not the reference; Go-side caveat only
- S12 yes (doc) — LossAnalysisConfig.candidate documented Required but sent None
- S13 yes — exact_match Metric fails inside create_evaluation_run (exact_match_spec not a UnifiedMetric field)
- S14 no — wasteful but intentional; errors swallowed by design
- S15 yes — OVERWRITE/Harbor-only and empty gcs_uri not validated client-side despite docs
- S16 no — permissive by design; Go matches
- S17 no — already fixed upstream; leftover mixed casing is accepted by the API
- S18 no — informational, out-of-slice
- S19 no — fixed upstream in bcdfd1c46
- S20 yes (minor) — metrics optional but BigQuery source still needs them server-side; unchecked
- S21 yes — non-Harbor checks run after the Harbor import (orphaned sets); evaluation_set+bigquery_request_set together unchecked
- S22 yes (minor) — stdev takes first reward regardless of name and counts missing as 0; may not match the mean's task set
- S23 no — us/eu note is documentation; tool-use warning change is out-of-slice
