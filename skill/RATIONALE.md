# rule rationale (audit trail)

one entry per rule in `SKILL.md`: what it says now, why it exists, the evidence, and every change with its reason.

- **origin** = where the rule came from: `user v1` (the original 18-rule list, dec 11), `gx pilot` (review of the first agent run, dec 12–14), `evalsgo review` (dec 14–15), `genkit-go cross-check` (dec 15)
- **evidence** = the eval case (G/A numbers in the eval set doc), sample, ledger entry or commit that shows the problem
- for `user v1` rules, the motivation is reconstructed from the evidence we gathered afterwards. if the original reasoning was different, correct it here
- **maintenance:** any change to a rule in SKILL.md adds a history line here in the same commit (date, what changed, why, evidence). a rule with no evidence line is a candidate for removal

---

## A. Shape of the call

### R1. Required inputs positional, optional ones `WithX`
- **rule now:** required = positional args, optional = `WithX`. defaulted/alternative inputs count as optional. low-level constructors may take a nil-able options struct for pure data config
- **why:** the call should read like the task (`Interact(ctx, model, input)`), and adding an optional field later must not break callers
- **evidence:** G12 (three wrapper structs for one Interactions call); samples: text call 14 lines generated vs 7 on gx
- **history:**
  - v1 (user v1): "never one big struct mixing required and optional"
  - v3 (dec 15, genkit-go cross-check): clarified. genkit-go puts model/prompt in options because both have defaults or alternatives, and its low-level constructors take `*ActionOptions` (`core/action.go`, commit `5e0e25d56`). the original wording would have flagged both as violations. they aren't, because the struct holds only optional plain data

### R2. `ctx` first, return `(T, error)`
- **rule now:** always
- **why:** standard Go. cancellation and deadlines flow through every call
- **evidence:** universal Go convention; genkit-go AGENTS.md makes context mandatory and bans `context.Background()` inside implementations
- **history:** v1 (user v1), unchanged. genkit-go agrees

### R3. Verbs from the domain, not HTTP
- **rule now:** `Decide`, `Interact`, not `CreateDecision` / `CreateInteractionRequest`
- **why:** users think in tasks, not endpoints. HTTP verbs leak the transport into the API
- **evidence:** G16 (`operations.CreateDecisionResponse` wraps `decisions.CreateDecisionResponse`)
- **history:** v1 (user v1), unchanged. genkit-go agrees (`Generate`, `DefineFlow`)

## B. Make invalid states unrepresentable

### R4. One constructor per union variant
- **rule now:** constructor per variant always. input-only unions are opaque (no public `Type` + optional fields). round-tripped/stored data may be a tagged struct with constructors, `IsX()` predicates and a pre-send check
- **why:** a struct with a `Type` string and optional fields lets you build combinations the server mishandles
- **evidence:** G1 (union `Type` ignored, second payload silently dropped, S1); `make d6`
- **history:**
  - v1 (user v1): "never a struct with a `Type string` plus optional fields"
  - v3 (dec 15, genkit-go cross-check): narrowed. genkit-go's `ai.Part` is a `Kind` + optional-fields struct with `NewTextPart`-style constructors and `IsText()`-style predicates (`ai/document.go`), because parts round-trip JSON with the JS schema and live in history. making that opaque would hurt reading and storing. the G1 risk is about inputs, so the strict form stays for input-only unions

### R5. Variant-only fields are required params of that variant's constructor
- **rule now:** `AskChoice` takes options; `AskYesNo` can't take criteria
- **why:** if a field can't apply to a variant, it shouldn't be settable on it
- **evidence:** G1; D1/D2 in `make badground` (closed by gx)
- **history:** v1 (user v1), unchanged

### R6. Option repeats never error; server-rejected combos fail pre-send
- **rule now:** repeating or overriding an option never errors: collections accumulate, single values last-wins, zero values no-op. only combinations the server rejects fail, before sending
- **why:** users compose requests from helpers, so repeats must be predictable. combos the server will 400 should fail locally with a clear message instead
- **evidence:** G5 (store=false + background, both compile, both 400); genkit-go commit `24e4a4801`
- **history:**
  - v1 (user v1): "mutually exclusive fields become separate options that error if combined"
  - v3 (dec 15, genkit-go cross-check): narrowed. genkit-go started with errors on every repeat ("cannot set model more than once") and replaced them in aug 2026 with accumulate/last-win, documented in `ai/option.go`, so composing options stays predictable. the original rule mixed two cases: same-slot repeats (should never error) and server-incompatible combos (should). split them

### R7. Documented limits checked before sending, error names the field
- **rule now:** `choice needs 2–255 options, got 1`. the field is named the way R27 says
- **why:** a local error with the exact limit beats a server 400
- **evidence:** G3 (limits only in doc comments); D1–D3 closed by gx pre-send
- **history:** v1 (user v1). v3: field naming now defined by R27

## C. Go types ↔ model

### R8. Any JSON-schema field also accepts a Go type
- **rule now:** `InteractAs[T]` via `SchemaFor[T]`
- **why:** schemas written by hand as maps drift from the Go types they describe
- **evidence:** G15 (tool parameters as `map[string]any`); genkit-go does the same (`GenerateData[T]`)
- **history:** v1 (user v1), unchanged. open naming question: `As` (ours) vs `Data` (genkit-go), pick one for the glossary

### R9. Tools are built from Go funcs, the call loop runs through core
- **why:** the tool loop is the most repeated boilerplate in AI code
- **evidence:** samples: tools 25 lines generated vs 10 on gx
- **history:** v1 (user v1), unchanged

### R10. JSON output gets a generic `XAs[T]`
- **why:** same as R8, for outputs
- **evidence:** gx `InteractAs`; genkit-go `GenerateData[T]`
- **history:** v1 (user v1), unchanged

## D. Responses

### R11. Expose the common answer directly, keep raw reachable
- **why:** 90% of callers want the text
- **evidence:** samples: text 14 lines generated vs 7 on gx; genkit-go `resp.Text()`
- **history:** v1 (user v1), unchanged

### R12. Union responses get `(value, ok)` accessors
- **why:** no digging through nil pointers to find which variant came back
- **evidence:** G8 (`res.Interaction` is nil when streaming)
- **history:** v1 (user v1), unchanged

### R13. Streams are `iter.Seq2`, final value carries the result
- **rule now:** `iter.Seq2[Event, error]` + core accumulator; the final value carries the accumulated result; on failure the partial result comes with the error
- **why:** range-over-func is the Go 1.23+ idiom; callers shouldn't rebuild the full response from chunks
- **evidence:** G13 (cursor streams: `Next()/Value()/Err()`); samples: stream 25 lines generated vs 7 on gx; genkit-go `GenerateStream` (`ai/generate.go`, iterator support `a209ac17f`)
- **history:**
  - v1 (user v1): iter.Seq2 + accumulator
  - v3 (dec 15, genkit-go cross-check): added "final value carries the result, partial on error". genkit-go does this so a streamed tool loop can resend the conversation after a failure

## E. Escape hatches + compat

### R14. Always `WithRaw` and `.Raw()`; pass through typed core config
- **rule now:** `WithRaw` + `.Raw()` always. where the core SDK has a typed config/option type, accept it as a pass-through instead of `map[string]any`
- **why:** new API fields must be usable on day 0 without waiting for us
- **evidence:** A5 (features left out push users to `WithRaw`); genkit-go googlegenai takes `*genai.GenerateContentConfig`, anthropic takes `[]option.RequestOption` (`5e986a827`), and untyped configs were retired (`611a9188b`)
- **history:**
  - v1 (user v1): `WithRaw` + `.Raw()`
  - v3 (dec 15, genkit-go cross-check): added typed pass-through. evalsgo's `WithJudgeGenerationConfig(map[string]any)` showed the gap

### R15. Never re-implement transport, auth or retries
- **why:** duplicate transport drifts and misses fixes (retries, auth refresh)
- **evidence:** A8 (core helpers re-implemented in gx); evalsgo sync 06 needed no change because go-genai already retries 529
- **history:** v1 (user v1), unchanged. genkit-go agrees (plugins wrap provider clients)

### R16. Betas live in an experimental package
- **why:** Go's compatibility promise means public API is hard to change after release
- **evidence:** genkit-go `ai/exp`, `plugins/*/exp`, `genkit/exp` gated by `WithExperimental()` (`2fed8df89`)
- **history:** v1 (user v1), unchanged. possible v4 addition: opt-in gate like genkit's

## F. Go style

### R17. Go naming, no stutter
- **evidence:** G16 (`decisions.DecisionsCreateRequest`, `Error_` fields)
- **history:** v1 (user v1), unchanged

### R18. Doc comment on every exported symbol; `Example` for entry points
- **rule now:** doc comments everywhere; runnable `Example` for entry points and non-obvious APIs
- **why:** godoc is the docs; examples prove the API is usable
- **evidence:** genkit-go has 34 `Example` functions in the whole Go tree; evalsgo's one-per-symbol example file grew past 1,500 lines (A10 sprawl)
- **history:**
  - v1 (user v1): "every exported symbol has a doc comment and a runnable Example"
  - v3 (dec 15, genkit-go cross-check): narrowed. one example per symbol produced bulk that nobody reads and that has to be maintained by every sync

## G. Lifecycles, scope and errors

### R19. Prose docs are spec
- **origin:** gx pilot (dec 12)
- **why:** limits and incompatibilities stated only in docs leaked straight through
- **evidence:** G3/G4/G5; gx closed 6 of 15 bad configs, and the 9 leaks were all doc-only or cross-request rules
- **history:** v2 (dec 14), unchanged

### R20. Server lifecycles become types with `Wait`/`Poll`
- **rule now:** long-running ops return a handle with `Wait(ctx)` / `Poll(ctx)`; handles are JSON-serializable
- **origin:** gx pilot
- **why:** a bare operation name makes every caller write the same poll loop, and stateful rules (chaining) need a type to hang on
- **evidence:** A6 (no lifecycle types, so G6/G7 leak); evalsgo has no `Runs.Wait`, so the quickstart hand-rolls a poll loop; genkit-go `*Operation[Out]` (`core/background_action.go`)
- **history:**
  - v2 (dec 14): handles with `Wait`/`Poll`
  - v3 (dec 15, genkit-go cross-check): added "JSON-serializable". genkit-go's `Operation` is a plain struct so polling can resume in another process (a server restarting mid-job)
  - open: genkit-go offers `Check` but no `Wait`. we keep `Wait` because Go callers otherwise write the loop themselves

### R21. Config that must be resent every call lives on a session/parent
- **origin:** gx pilot
- **why:** chained calls silently dropped tools and system instructions
- **evidence:** G7 (X3 in `make badground`: turn 2 drops tools + system instruction)
- **history:** v2 (dec 14), unchanged

### R22. Unsupported fields not exposed; validation runs after `WithRaw`
- **origin:** gx pilot
- **why:** exposed-but-unsupported fields invite 400s; an escape hatch that skips validation removes every guarantee
- **evidence:** G4 (`SafetySettings`, `CachedContent` exposed); A4 (`WithRaw` hooks ran after validation)
- **history:** v2 (dec 14), unchanged

### R23. One error type, `errors.Is` sentinels, `%w`
- **rule now:** one error type wrapping the transport's error; `errors.Is` sentinels for failure kinds; classify where known; `%w` not `%v`; messages name the thing that failed
- **origin:** gx pilot
- **why:** callers branch on errors. a per-operation error type breaks `errors.As`, and without sentinels callers string-match messages
- **evidence:** G14 (`errors.As(err, &genai.APIError)` false for interactions); genkit-go `core/status` (`f5b24c909`, Unwrap fix `4a158a0f2`); evalsgo has no sentinels
- **history:**
  - v2 (dec 14): one error type wrapping the transport's
  - v3 (dec 15, genkit-go cross-check): added sentinels, classify-where-known, `%w`, and naming the thing. taken from genkit-go's `core/status` package doc

### R24. No types that can change without a version bump you control
- **rule now:** no exported type from a generator's internal or unstable package; a dependency's stable public type is fine and beats `map[string]any`
- **origin:** gx pilot
- **why:** a regen that renames internal types must not break users
- **evidence:** A1 (gx exposed `ix.Content`, `ix.Step`); D48 (evalsgo fell back to `map[string]any` to obey the old wording)
- **history:**
  - v2 (dec 14): "no generated or transport-internal types in any exported signature"
  - v3 (dec 15, genkit-go cross-check): narrowed. the old wording also banned go-genai's stable public types, so the agent replaced them with `map[string]any` (D48), which is worse. genkit-go passes provider SDK types through on purpose (`611a9188b` retired untyped configs). the real risk is types that change without a version bump you control

### R25. Don't port reference-language-only features
- **origin:** gx pilot / evalsgo port
- **why:** DataFrames, notebook display and HTML reports have no Go equivalent and add surface nobody uses
- **evidence:** evalsgo sync 05 skipped as python-only by triage; `SKIPPED.md`
- **history:** v2 (dec 14), unchanged

## H. Learned from genkit-go (all v3, dec 15)

### R26. Scope options at compile time with small interfaces
- **why:** an option passed to a call that ignores it should not compile, and this should cost no extra exported types
- **evidence:** genkit-go `ai/option.go` (`GenerateOption`, `PromptOption`, `ConfigOption` composed from them); evalsgo D5 picked one runtime-checked `Option` to avoid ~8 exported types, and review pushed back
- **history:** v3 (dec 15), new. resolves D5

### R27. Validation errors name the Go API
- **why:** the caller can only fix what they can find. a wire or python field name doesn't exist in their code
- **evidence:** genkit-go `de6fb01fc` (errors now name `ai.WithOutputType()` etc.); evalsgo errors say `gcs_source.gcs_uri`, `harbor_dataset.gcs_uri`
- **history:** v3 (dec 15), new

### R28. Renames keep a deprecated alias
- **why:** the sync loop follows upstream renames. without an alias, every rename is a breaking change for Go users
- **evidence:** genkit-go `BackgroundActionDef = BackgroundAction` with `// Deprecated:` (`core/background_action.go`)
- **history:** v3 (dec 15), new

### R29. Panic only for misuse at define/init time
- **why:** a panic on the request path takes down a server; a panic at setup is caught on first run, like `regexp.MustCompile`
- **evidence:** genkit-go panics in `genkit.Init` and on unsupported `WithInputType` types; eval case G16 counted all panics as bad and was narrowed the same day
- **history:** v3 (dec 15), new

### R30. Stdlib `testing` + go-cmp, no testify
- **why:** one test style across the Go ecosystem; no extra dependency
- **evidence:** genkit-go AGENTS.md (no testify for new core code, want/got, go-cmp)
- **history:** v3 (dec 15), new. evalsgo already complies

## I. Liveness

### R31. Don't port blind to deprecation
- **rule now:** check each feature's radar label before porting. deprecated → skip + log. dormant/quiet with a successor → needs-human entry with the evidence. upstream removal of a ported feature → `// Deprecated:` in Go, not deletion
- **origin:** user, dec 15 (genkit python parity work: retrievers/rerankers looked like a gap worth building, but they were on their way out with nothing in the docs saying so)
- **why:** deprecation is often never written down. explicit markers catch some of it; history catches the rest
- **evidence:**
  - genkit JS removed retrievers, indexers and rerankers on dec 1, 2026 (`2e695c255`, `f3a42d728`) with no `@deprecated` marker beforehand
  - backtest as of nov 30, 2026 (`sync/radar/genkit-js-backtest.md`): retriever and reranker both labeled dormant (last focused commits aug 2025 and mar 2025). recall 2/2 removed features. precision 2/5: extract, message and resource also flagged (internal helpers + one quiet feature), so it is a filter for human review, not a verdict
  - retriever would have crossed the 9-month dormant line in may 2026. Go's `retriever.go` got 5 commits in aug 2026
  - python evals (`sync/radar/python-evals.md`): `batch_evaluate` (17 months) and `evaluate_instances` (14 months) dormant while `create_evaluation_run` is active. that matches A12: the per-call inputs are the legacy path
  - **held-out check (thresholds frozen, `sync/radar/heldout-*.md`):** Chat API (removed jun 24, 2026) labeled **active**, a miss: it was removed because a successor (sessions/agents) took its job, not because it went idle. evaluators (removed dec 2) and legacy model middleware (removed dec 7) labeled **quiet**, not dormant. so dormancy alone was overfit to the retriever case
  - explicit markers are rare: of 6 sampled JS removal commits from dec 2026, only 1 ("remove deprecated and unused APIs") deleted `@deprecated` markers (20 of them). evaluators, docs option, action middleware, prompts-as-tools and google-genai config fields had none
  - fields are invisible to the radar: field removals (google-genai config fields, the `docs` option) had no markers and no file-level signal
  - scale: 17 JS and 13 python breaking removals/renames since jun 15, 2026, clustered before 1.0. Go had 0
- **open:** don't retune thresholds on genkit again (that's fitting the test set). next signals to add and validate on a different repo: successor detection (two features doing one job, the newer gets the commits), sub-item markers that point to a replacement package, major-version cleanup windows, and field liveness vs the underlying SDK/spec
- **history:** v3.1 (dec 15), new. same day: held-out check added, R31 kept as "shortlist for a human", not "detector"

### R32. Tell the adopting team what's beta
- **rule now:** detect pre-GA upstream (beta API versions, preview/experimental names or markers, docs) and surface it: `BETA.md`, package doc if all of it is beta, `exp` subpackage + `Preview:` doc comments if mixed
- **origin:** user, dec 15
- **why:** deprecation is hard to predict (R31 held-out misses), but beta status is usually written down. with à la carte SDKs the adopting team owns the risk, so the job is making sure they choose it knowingly, not stopping them
- **evidence:** evalsgo calls `v1beta1` endpoints throughout and its package doc already says the compat promise doesn't apply; genkit JS removed 17 features in 6 months before 1.0; genkit-go gates `genkit/exp` behind `WithExperimental()` (`2fed8df89`)
- **history:** v3.2 (dec 15), new. extends R16 from "where betas live" to "the adopting team is told"
