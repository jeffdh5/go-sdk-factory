# Decision ledger v3 (evalsgo) — decisions only

Re-classified by an independent reviewer under the strict definition in go-sdk-taste SKILL.md
(>=2 options consistent with reference AND rules, AND user-visible). Trace notes: TRACE.md. Per-entry
reasoning: CLASSIFY.md. Source: /tmp/gp/src/evalsgo/DECISIONS.md (unchanged).

needs-human = confidence below high OR public-api and breaking to change after release.

## Needs human

- **D2** `NewClient` takes `*genai.ClientConfig` (core type in exported signature) vs own Config.
- **D3** Sub-clients `c.Sets/Items/Runs/Experiments/Metrics` vs flat methods (reference is flat under client.evals).
- **D4** Verbs: `Client.Score` for evaluate_instances + CRUD verbs.
- **D5** One runtime-checked `Option` type for all calls vs typed per-call option families.
- **D21** Metric union: 5 constructors, errors deferred to first use; no step-based constructor.
- **D22** Not porting GCS-backed prebuilt metrics (COHERENCE, FLUENCY, ...), GROUNDEDNESS alias, LLMMetric.load.
- **D28** Managed-agent metric check on resolved spec names (reference create path still rejects RubricMetric objects).
- **D35** GCS payloads via a second core client + exported `WithStorageBaseURL` / `PayloadErr`.
- **D36** `WithResultItems()` returns raw items, no typed EvaluationResult.
- **D39** `Instance` is a text-only struct; multimodal only via WithRaw.
- **D49** Second-tier fields Raw()/WithRaw only (agent_config, evaluationConfig, comet/metricx, ...).
- **D57** Harbor import is a separate `Sets.ImportHarbor`, not an `ImportSource` variant.
- **D58** OVERWRITE mode is `WithOverwrite(setName)` on ImportHarbor only; rejects display name/metadata.
- **D62** Typed import result via `Operation.ImportedSet() (string, bool)`; Response stays a map.
- **D64** `AgentRunConfig.SessionInput` becomes typed `*SessionInput{UserID, State}` (breaking).
- **D68** Harbor run config typed (`InferenceConfig.HarborRun`).
- **D70** Harbor field shapes: `*HarborModelConfig{ThinkingLevel}` pointer, output config flattened to `OutputURIPrefix string`.
- **D76** Partial Harbor import failures logged via `slog.Warn` on the default logger.
- **D78** `ItemResultPayload.HarborTask *HarborTask` typed.
- **D80** Harbor reward aggregates (mean/stdev/failed) not ported (follows D36).
- **D82** No pre-send region check for latest-version judges (us/eu only); regional clients fail server-side.

Decisions: 27. Needs human: 21. Trace notes: 55.

---

### D2: Client constructor input
- options: A) `NewClient(ctx, *genai.ClientConfig, ...ClientOption)` B) own `Config` struct copying Project/Location/Credentials/HTTPOptions
- pick: A — why: R15 reuse core; precedent cloud.google.com/go/agentplatform.NewClient; the task's test instructions use genai.HTTPOptions. Tension with R24 (core type in an exported signature); it is the core's public config, not a generated wire type.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: own Config struct vs *genai.ClientConfig both pass R15/R24; public ctor, breaking

### D3: Resource grouping
- options: A) sub-clients `c.Sets/Items/Runs/Experiments/Metrics` B) flat `c.CreateEvaluationSet`
- pick: A — why: R17 (no stutter), agentplatform precedent, mirrors `client.evals.*_evaluation_set` grouping
- confidence: high
- blast radius: public-api
- status: agent — needs-human
- reviewer: sub-clients vs flat (reference is flat under client.evals) both pass R17; public shape, breaking

### D4: Verbs
- options: A) CRUD verbs on resources + `Client.Score` for evaluate_instances B) `Client.EvaluateInstances` C) `Client.Evaluate`
- pick: A — why: R3 domain verbs; `Evaluate` is reserved for the out-of-slice client-side evaluate(); Create is the domain verb for stored resources (AIP)
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: Score/CRUD vs EvaluateInstances/Evaluate all defensible under R3; med; public names

### D5: Option typing
- options: A) one `Option` type; each option lists the calls that accept it; a mismatch fails before sending B) one exported option type per family combination (compile-time safety)
- pick: A — why: B needs ~8 exported option types for shared options (WithDisplayName applies to 7 calls); A keeps R1 and fails before sending (R6 spirit). Metric-builder options are a separate `SpecOption` type, also checked per metric kind.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: one runtime-checked Option vs typed families both pass R1; med; public types

### D12: Bare IDs for experiments/metrics
- options: A) expand a bare ID to `evaluationExperiments/{id}` / `evaluationMetrics/{id}` B) send as given (the reference would build a broken URL)
- pick: A — full names produce exactly the reference URL
- confidence: high (reviewer; agent said med)
- blast radius: behavior
- status: agent
- reviewer: B mirrors reference (broken URL) and A extends it; conf raised to high: additive, matches D11 for sibling resources

### D13: Empty names
- options: A) reject before sending for every name-taking call B) only where the reference does (sets/items/runs)
- pick: A
- confidence: high
- blast radius: behavior
- status: agent
- reviewer: B (only where reference checks) also valid; high conf, behavior only

### D21: Metric union
- options: A) opaque `Metric` from `Predefined`, `LLM`, `CodeExecution`, `Registered`, `RunMetric` (raw UnifiedMetric escape hatch, also used for computation-based metrics); constructor errors are stored and reported at first use, before sending B) constructors return `(Metric, error)` C) also add `StepBased(...)`
- pick: A — why: keeps metric lists literal-friendly (`[]Metric{Predefined(...), LLM(...)}`); step-based LLM metrics (steps, preprocessor, step validation rules) only via `RunMetric` in this slice
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: deferred errors vs (Metric, error) both pass R4/R7; med; public shape

### D22: Predefined catalog and version resolution
- options: A) string constants; without WithVersion use the version the reference's RubricMetric property pins (v1; v2 for FINAL_RESPONSE_MATCH); METRIC_LATEST_SPEC_NAME only for unpinned names; full spec names accepted B) resolve unversioned to latest
- pick: A — oracle: TestPrebuiltMetricLoaderVersionPinning; GCS-backed prebuilt metrics (COHERENCE, FLUENCY, VERBOSITY, SUMMARIZATION_QUALITY, QUESTION_ANSWERING_QUALITY, MULTI_TURN_CHAT_QUALITY, MULTI_TURN_SAFETY) need YAML + GCS listing and are rejected at use; deprecated GROUNDEDNESS alias not ported
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (0baa7b2d3): the reference unpinned FINAL_RESPONSE_QUALITY, so `Predefined(FinalResponseQuality)` now resolves through METRIC_LATEST_SPEC_NAME to `final_response_quality_v2`; every other property keeps its pin. Rule A unchanged (it already says "the version the reference's property pins"); see D66.
- note (dc2ec5ef8): the reference removed every remaining pin, so option B is now the reference behavior: every unversioned catalog name resolves through METRIC_LATEST_SPEC_NAME to its latest spec (general_quality_v3, safety_v4, final_response_match_v4, ...). Go's `pinnedVersion` table is gone; see D81/D82. The catalog/GCS/GROUNDEDNESS parts of this entry are unchanged.
- reviewer: version part now forced (D81); remaining open skip: GCS-backed prebuilt metrics, GROUNDEDNESS alias (+LLMMetric.load); med

### D28: Managed-agent metric check
- options: A) check resolved spec names (Predefined(Safety) → safety_v1 passes) B) mirror the reference, which checks pre-resolution names and so rejects every RubricMetric object (name "SAFETY" → "safety")
- pick: A — B looks like a reference bug (S5); Registered/LLM/Code names and RunMetric names behave as in the reference
- note (dc2ec5ef8): `safety_v4`, `final_response_quality_v3` and `multi_turn_task_success_v2` added, so the new unversioned defaults of Safety/FinalResponseQuality/MultiTurnTaskSuccess pass for Gemini Agents (the reference's new test resolves them first, agreeing with A).
- note (0baa7b2d3): `final_response_quality_v2` added to the supported set, as in the reference. Under A, `Predefined(FinalResponseQuality)` with a Gemini Agent resolves to v2 and passes (the reference's new test resolves the RubricMetric first, so it agrees with A on this case; S5 still holds for unresolved objects).
- confidence: low
- blast radius: behavior
- status: agent — needs-human
- reviewer: A (resolved names) vs B (reference create path, still unresolved in ref/12) both arguable; low

### D35: Item payloads from Cloud Storage
- options: A) a second core client (`genai.NewInternalAPIClient` with the main client's credentials/HTTP client, BaseURL = Storage JSON API, collection scope) reading `b/{bucket}/o/{object}?alt=media`; `WithStorageBaseURL` to override; failures leave the payload empty and are reported by `PayloadErr()` (reference logs and continues) B) skip hydration C) own storage client
- pick: A — why: core has no GCS reader, and a per-request BaseURLResourceScope is ignored by core's option merge, so a second core client is the only way to reuse core auth/retries (R15)
- confidence: low
- blast radius: public-api
- status: agent — needs-human
- reviewer: exported WithStorageBaseURL/PayloadErr; mechanism open; low

### D36: include_evaluation_items
- options: A) `WithResultItems()` fetches the results set and each item into `ResultItems` (errors returned) B) skip entirely
- pick: A — the fetch is reference behavior; the pandas EvaluationResult conversion is skipped (D16)
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- note (981e63eb7): the skipped conversion now carries Harbor-specific business logic (reward aggregates, metric renaming, error precedence); see D80. Revisiting D36 to B-plus-a-typed-result would bring all of it in.
- reviewer: fetch is forced, result shape (raw items vs typed EvaluationResult) open; med

### D39: Evaluation instance
- options: A) plain struct with text fields, `Other` map, raw AgentData/RubricGroups, `*InteractionSource` B) InstanceData union per field
- pick: A — multimodal `contents` only via WithRaw; Interaction vs AgentData exclusivity (doc) checked after hooks; `interaction` required (doc) checked before sending
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: text-only struct vs InstanceData union both pass rules; med; breaking to retype

### D41: Import sources
- options: A) union constructors (type-level single source) + post-hook "exactly one" body check (R22, opt out with WithoutValidation); inline payload must be < 4 MiB; dest non-empty B) server-side
- pick: A — "< 4MB" read as 4·2^20 bytes; the exact unit is not documented
- confidence: high (reviewer; agent said low)
- blast radius: behavior
- status: agent
- reviewer: union + check forced (R4/R7/R22); 4 MiB vs 4 MB open but 4 MiB never pre-rejects a valid payload → conf raised to high

### D44: Per-call HTTP options (config.http_options)
- options: A) not exposed B) `WithHTTPOptions(genai.HTTPOptions)` C) narrow `WithHeader`/`WithTimeout`
- pick: A — why: R24 forbids the core type in signatures; ctx covers deadlines; client-level HTTPOptions cover headers/base URL; WithRaw covers bodies
- confidence: high (reviewer; agent said med)
- blast radius: public-api
- status: agent
- reviewer: B fails R24; A vs narrow C open; conf raised to high: omission, additive later, ctx covers timeouts

### D49: Fields not typed (reachable via WithRaw / Raw())
- options: A) type everything B) type the common path, raw for the rest
- pick: B — (41d1c1610: AgentRunConfig.session_input is now typed, see D64; b9fe3278f: EvaluationRunInferenceConfig.harbor_run_config and EvaluationRun.service_account are typed, see D68–D70) untyped: EvaluationRunInferenceConfig.agent_config (EvaluationRunAgentConfig), EvaluationRunConfig.autorater_config / prompt_template, EvaluationRun.evaluationConfig / analysisConfigs / evaluation_set_snapshot details, HarborTask/HarborDataset (4019ef60f: except `EvaluationItemResult.harbor_task`, typed, see D78), comet/metricx results, multimodal InstanceData.contents and content_map_instance, rubric_enhanced_contents
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: tiering vs type-everything both pass rules; med

### D57: Shape of the Harbor import source
- options: A) fourth `ImportSource` constructor `ImportFromHarbor(uri)`, keep positional `dest` and require `""` for Harbor B) move `dest` into the three non-Harbor constructors and drop it from `Import` (breaking) C) separate `Sets.ImportHarbor(ctx, gcsURI, opts...)` without a dest param; `Sets.Import` unchanged
- pick: C — why: R5 (a field only some variants need/allow must be shaped by the variant): Harbor forbids `gcs_destination`, every other source requires it, so C makes both rules type-level with no breaking change; A would make `Import(ctx, harbor, "")` the only valid call (invalid states representable); B breaks every existing call. Both methods hit the same `evaluationSets:import` endpoint and share the post-hook body check (R22): exactly one of 4 sources; `gcsDestination` forbidden with `harborDataset`, required without it (mirrors `_validate_import_evaluation_set_sources`). Note this supersedes D49 for the Harbor *import source*; HarborTask item payloads stay raw.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: A breaks R5; B (breaking) and C open; med

### D58: Import mode (IMPORT_MODE_UNSPECIFIED | OVERWRITE)
- options: A) `WithOverwrite(setName)` accepted only by ImportHarbor: sends `importMode:"OVERWRITE"` and `evaluationSet:{"name": setName}`; combining with WithDisplayName/WithMetadata errors before sending B) exported `ImportMode` enum + `WithImportMode(mode)` plus a separate target-name option on both import calls C) `WithOverwrite` on both Import and ImportHarbor, left to the server
- pick: A — why: the enum has one non-default value, and `evaluation_set.name` matters only with it, so the option carries both (R5/R6); doc "supported only for harbor_dataset" → R19 type-level via the per-call option check; doc "the other fields are ignored" → reject display name/metadata instead of silently dropping them (R19; the reference does not check this). IMPORT_MODE_UNSPECIFIED is the default and not exposed. Reference oracle body: `{"importMode":"OVERWRITE","evaluationSet":{"name":...}}`.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: WithOverwrite vs ImportMode enum open; med

### D60: Empty Harbor `gcs_uri`
- options: A) reject before sending (precedent: ImportFromGCS rejects an empty URI) B) send `{}`/empty as the reference allows (`gcs_uri` is Optional)
- pick: A — a Harbor import without a dataset folder cannot work; consistent with the GCS source
- confidence: high (reviewer; agent said med)
- blast radius: behavior
- status: agent
- reviewer: reference allows empty; conf raised to high: reference's own run path requires it, relaxing later is non-breaking

### D62: Typed import result (`ImportEvaluationSetResponse.evaluation_set`)
- options: A) keep `Operation.Response map[string]any` and add `ImportedSet() (name string, ok bool)` reading `response.evaluationSet` B) replace `Response` with a typed struct (breaking; `Operation` is shared by deletes) C) a separate `*ImportOp` type for imports (breaking for Import/ImportHarbor callers)
- pick: A — why: R11/R12 (common answer exposed, `(value, ok)` accessor), non-breaking, raw map stays reachable (R14); ok is false while running, on failure, and for delete operations. Decodes the server's camelCase key only (D47); the `@type` marker is not checked.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: accessor vs typed Response vs ImportOp all pass rules; med; public

### D64: Shape of `AgentRunConfig.SessionInput`
- options: A) typed `*SessionInput{UserID string; State map[string]string}` whose wire form is `{"userId", "sessionState"}` (breaking: the field was `map[string]any`) B) keep the wire map and document that callers must write `sessionState` C) keep the map and rename a `state` key on send
- pick: A — why: the upstream fix exists because the SDK-side name (`state`) differs from the API name (`session_state`); a typed field makes that rename the SDK's job (R24/R11 spirit, D49 tiering: this is now a converter-backed type in the reference); B leaves the exact bug the commit fixes to every caller; C rewrites user maps silently. `State` stays `map[string]string` as in the reference (`dict[str, str]`). The full AgentRunConfig is still reachable via WithRaw. Decoding reads `sessionState` (camel or snake); the reference reads only `sessionState` too.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: typed SessionInput vs map+rename (C) both match reference behavior; med; breaking

### D68: Typed or Raw-only Harbor run config
- options: A) typed `InferenceConfig.HarborRun *HarborRunConfig{CodingAgent *HarborCodingAgent, BatchJob *HarborBatchJobConfig{Network *NetworkSpec}, OutputURIPrefix}`, sent and decoded B) Raw()/WithRaw only, per D49's second-tier list (Harbor was listed there for HarborTask/HarborDataset)
- pick: A — why: the reference now has dedicated types and converter support for it, and its only tests (oracle: TestGetEvaluationRun) assert the typed parse; it sits next to `AgentRun`, which is typed, so the name `HarborRun` follows that precedent. Nesting mirrors the reference (batch_job_config → network_spec) so a future VM setting has a home without a breaking change. Decoding accepts camel and snake keys per level (D47); unknown fields (incl. `rawAgentTrajectoryDestination` next to it) are dropped from the typed view, as the reference test demands, and stay in `Raw()`. Sent with snake_case nested keys because the reference converter copies the value as is (D15). Validation of `agent_model` format/support is left to the server (doc: "the error lists the supported models").
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: typed vs Raw-only both pass rules; med; breaking to retype

### D70: Shapes of the two genai-typed Harbor fields
- options: A) `agent_model_config` → `*HarborModelConfig{ThinkingLevel string}` (nil = unset, non-nil empty = `{}`); `harbor_output_config` → `OutputURIPrefix string` (wire `{gcs_destination:{output_uri_prefix}}`) B) `map[string]any` in wire form for both, per D48
- pick: A — why: R22 (docs: "Only thinking_config.thinking_level is supported", other fields make creation fail, so nothing else is exposed); the docs ask for an empty config for models without a thinking level, so a pointer keeps "unset" and "empty" apart; the output doc says "The Cloud Storage folder", and Runs.Create already flattens its own OutputConfig to a `dest` prefix string. Thinking level is a plain string (no genai type in signatures, R24/D48). Other generation-config or output-config fields returned by the server are only in `Raw()`.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: pointer-struct vs flat field shapes open (R22/R24 only restrict contents); public, breaking

### D74: What runs before the import
- options: A) every Go argument check of Runs.Create (exclusive pairs, dest, metrics, loss configs, model names, Harbor defaults/agent model, service account D72) runs before the import; experiment auto-creation (D33) and the default prompt-template lookup (D32, on the imported set for non-Harbor configs) run after it, as in the reference B) mirror the reference's exact order (only Harbor configs and managed-agent metrics are checked before the import; metric/loss/model errors come after it)
- pick: A — why: the reference comment states the intent ("Raise config errors before the import creates an evaluation set"); checking more before is strictly fewer orphaned sets and changes no successful request sequence (oracle: import → poll → run). Import failure or an import without a result set returns an `*Error` (Field `data`, Status set for a failed operation) and creates neither experiment nor run.
- confidence: high
- blast radius: behavior
- status: agent
- reviewer: B mirrors reference order exactly; A follows its stated intent; high, failure path only

### D76: Reporting items that failed to import
- options: A) `slog.Warn` on `slog.Default()` with failedItemCount, the set and partialFailures, then run on the imported tasks (reference: `logger.warning`) B) silent (precedent D32/S14: the reference's logged warnings were dropped) C) expose the import operation on the returned run (new public field)
- pick: A — why: a run silently evaluating fewer tasks than the dataset has is easy to miss, and the reference surfaces it; slog is stdlib and callers control it via `slog.SetDefault`. This is the package's first log line; B is the conservative alternative if libraries logging is unwanted. The reference's info-level "Imported Harbor dataset ..." message is not ported (Python's default level hides it).
- confidence: low
- blast radius: behavior
- status: agent — needs-human
- reviewer: slog.Warn vs silent both valid; low

### D78: Typed or Raw-only Harbor task on evaluation results
- options: A) new `HarborTask{Dataset, Task, GCSURI}` type and `ItemResultPayload.HarborTask *HarborTask`, decoded from camel or snake keys B) keep HarborTask untyped per D49 (`map[string]any` field on ItemResultPayload) C) don't expose it
- pick: A — why: D49 relied on Raw() as the escape hatch, but the result payload is read from Cloud Storage and is not in `EvaluationItem.Raw()` (D35), so B/C would leave the field unreachable or untyped with no fallback (R14); the reference oracle (`test_get_evaluation_item_reads_harbor_result_from_gcs`) asserts the typed parse, as D68 did for the run config. Three plain strings, no genai types (R24). Output only, so no pre-send checks (the "Required." docs on dataset/task describe the server resource). Not done here: the existing `EvaluationItem.harbor_task` (HARBOR_TASK items, older reference field) stays Raw-only; typing it now would be easy with this type, but it is not part of this commit.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: typed vs map field both pass R14/R24; med; breaking to retype

### D80: Port the Harbor reward aggregates of the evaluation result?
- options: A) no code change: the logic lives only in the reference's client-side EvaluationResult conversion (`include_evaluation_items`), which Go skips (D16, D36); Go already exposes every input unchanged: `Run.Results.SummaryMetrics` holds `<candidate>/harbor` (dataset metric object, e.g. `{"mean":0.5}`) and `<candidate>/harbor_failed_items`, and `ResultItems[].Result` holds `harbor/<reward>` scores, `HarborTask` (D78) and both error levels (D79) B) add a Harbor-only typed helper (e.g. `Run.HarborSummary()` returning mean, population stdev, failed count per candidate/reward) C) port the whole EvaluationResult (summary metrics + per-case metric results) as a typed Go result
- pick: A — why: the feature is presentation of an object Go does not have; B would be the first piece of the EvaluationResult in Go and its meaning (stdev over all Harbor items with 0 for missing rewards, a single-key dataset metric read as the only reward, `harbor` → `harbor_result` renaming only on Harbor items, candidate error over item error) is easy to copy wrongly without the rest of the conversion; C is a D36 revisit, not a sync. Pinned by `TestRunsGetHarborSummaryMetricsStayWireForm`. Cost: Go callers wanting the reference's numbers must recompute the stdev themselves.
- confidence: med
- blast radius: public-api
- status: agent — needs-human
- reviewer: helper/full result vs none open (not Python-only math); med; review with D36

### D82: Region availability of the latest judges
- options: A) change nothing beyond docs: the catalog doc comment says the latest judges are served from us/eu and names WithCrossRegionModel / WithVersion as the remedies; the server reports the error B) pre-send check: unversioned Predefined metric + client location not us/eu/global and no WithCrossRegionModel → error C) silently set allowCrossRegionModel when a latest-version metric is used outside us/eu D) resolve to the earlier (v2/v1) spec outside us/eu
- pick: A — why: the reference only documents the constraint (commit body, METRIC_LATEST_SPEC_NAME comment) and has no client-side check; B would encode a server-side region list that can change and is not stated as a hard API limit (R19 covers documented limits, but here the remedy is a flag the server honours, so the server is the authority); C/D invent business logic. Cost: with a regional client (e.g. us-central1, this package's test default) an unversioned metric now fails at the server instead of working, for Score and Runs.Create alike. Note `WithCrossRegionModel` is accepted only by Runs.Create and Score, which are the only calls that send predefined metrics.
- confidence: med
- blast radius: behavior
- status: agent — needs-human
- reviewer: docs-only vs pre-send region check both arguable (R19 tension); med; high impact
