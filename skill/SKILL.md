---
name: go-sdk-taste
description: Build or update an idiomatic Go SDK by translating a Python-first reference SDK (generated + handwritten layers), applying fixed taste rules and surfacing every judgment call in a decision ledger for human review.
---

# go-sdk-taste (v3)

You are porting a **reference SDK** (usually Python) to Go, or applying one
upstream change to an existing Go port. The reference defines *what* the SDK
does (business logic, wire format, defaults). These rules define *how* it looks
in Go. You never invent business logic: if the reference doesn't say, you flag
it in the ledger.

## Inputs (read all before writing code)

1. **The reference SDK source.** Both the generated modules (request/response
   converters = the wire format) and the handwritten helpers (= the business
   logic). Its tests are the behavior oracle.
2. **The spec + docs.** Type definitions, doc comments, limits ("between 2 and
   255", "at least one"), and any prose docs given. Prose docs are spec too.
3. **rules.md**: cross-field / cross-request constraints. It may be empty.
   Don't invent rules to fill it.
4. **The core.** Transport, auth and retries come from an existing Go client
   (e.g. `genai.NewInternalAPIClient`). Reuse it. Grep before you write.
5. **DECISIONS.md** (if it exists): decisions a human already made. Follow
   them. Never re-decide a decision marked `human: <choice>`.
6. **LIVENESS.md** from `sync/radar.py` run on the reference repo (and on the
   canonical-language repo if the reference is itself a port). It labels each
   feature active / quiet / stable / new / dormant / deprecated with evidence.

## Workflow

1. Inventory: list every operation, request type, union (oneOf), required field,
   documented limit, and mutually-exclusive pair. Write it to `INVENTORY.md`.
2. Design the public surface on paper first (`API.md`): signatures only, one
   line each, with which rule(s) drove each choice.
3. Implement.
4. Write a runnable `Example*` test for every exported symbol, against an
   `httptest` server with canned JSON (see `fake.go` for the wire shapes).
5. Run `go build`, `go vet`, `go test`. All must pass.
6. Write the **decision ledger** (`DECISIONS.md`, format below). Every judgment
   call goes there. **Flag instead of guessing** whenever the reference is
   unclear.

## The decision ledger (DECISIONS.md) and trace notes (TRACE.md)

**What counts as a decision.** An entry goes in DECISIONS.md only if BOTH hold:
1. at least two options are each consistent with the reference SDK AND the
   taste rules (if a rule or the reference forces the answer, it's not a
   decision), and
2. the choice changes the public API or behavior a user can observe.

Everything else is a **trace note** in TRACE.md: one line saying what was done
and what forced it (`R23 → errors wrap genai.APIError`, `reference 0baa7b2 →
default is v2`). Trace notes are for audit; nobody reviews them.

**needs-human** = a decision with confidence below high, OR a public-api
decision that would be breaking to change after release. Aim for a handful per
port, not dozens; if you have more than ~10, your bar is too low.

Sweep these checklists so coverage is mechanical, then add a "surprises" bucket:
- every reference feature → port first-class, port behind `WithRaw` only, or
  skip (Python-only: pandas, notebooks, HTML display)? Check its LIVENESS.md
  label first (R31).
- every union → constructor per variant, or another shape?
- every convenience helper → what does it *mean* (thresholds, defaults)?
- every server lifecycle (long-running op, stored/stateless) → which types?
- every documented constraint → type-level, pre-send check, or server-side?
- every "SDK does it for you" spot (polling, retries, auto-create) → hide or expose?

One entry per decision:
```
### D<n>: <question>
- options: A) … B) … (C) …)
- pick: <letter> — why: <rule / reference line / precedent>
- confidence: high | med | low
- blast radius: public-api | behavior | internal
- status: agent        (a human edits this to `human: <letter>`)
```
Mark **needs-human** on every entry that is low confidence, or public-api with
less than high confidence. Keep the needs-human list short and honest: those
are the only ones a reviewer will read.

## The rules

Why each rule exists and how it changed: `RATIONALE.md`. Changing a rule
means adding a history line there in the same commit.

### A. Shape of the call
1. Required inputs are positional args; optional ones are `WithX` functional
   options. Never one big struct mixing required and optional.
   `client.Interact(ctx, model, input, gx.WithTools(t))`
   An input with a default or with alternatives (prompt *or* messages) counts
   as optional. Low-level constructors may take a nil-able options struct for
   pure data config (`NewX(name, *XOptions, fn)`); call sites keep `WithX`.
2. `ctx` first; return `(T, error)`. Always.
3. Verbs come from the domain, not HTTP: `Decide`, `Interact`, not
   `CreateDecision` / `CreateInteractionRequest`.

### B. Make invalid states unrepresentable
4. Discriminated unions (oneOf on `type`) get one constructor per variant.
   Input-only unions are opaque: never a public struct with a `Type string`
   plus optional fields. `AskChoice(...)`, `AskYesNo(...)`, not
   `Question{Type: "choice", ...}`. Data that is round-tripped and stored
   (messages, parts, history) may be a tagged struct, but still gets a
   constructor per variant, `IsX()` predicates, and a check before send.
5. Fields only some variants need become required params of that variant's
   constructor. `AskChoice` takes options; `AskYesNo` can't take criteria.
6. Repeating or overriding the same option never errors: collections
   accumulate in call order, single values last-wins, zero values are no-ops.
   Document this once at the top of the options file. Only combinations the
   **server rejects** (e.g. store=false + background) fail, and they fail
   before sending.
7. Documented limits are checked before sending, with an error naming the
   field: `choice needs 2–255 options, got 1`.

### C. Go types ↔ model (always via core, never re-implemented)
8. Any JSON-schema field also accepts a Go type: `InteractAs[T]` via
   `SchemaFor[T]`.
9. Any "function the model calls" accepts a `Tool` built from a Go func, and
   the call loop runs through the core client.
10. JSON output gets a generic `XAs[T]` returning `T`.

### D. Responses
11. Expose the common answer directly (`it.Text()`, `d.YesNo(key)`); keep the
    raw response reachable.
12. Union responses get typed accessors returning `(value, ok)`. No digging
    through nil pointers.
13. Streams are `iter.Seq2[Event, error]`, plus the core accumulator (or a
    minimal one if core has none — flag it). The final value carries the
    accumulated result; on failure, the partial result comes with the error.

### E. Escape hatches + compat
14. Always provide `WithRaw(func(*GeneratedRequest))` and `.Raw()`. New API
    fields must be usable on day 0 without us. Where the core SDK has a typed
    config or option type, accept it as a pass-through (`*genai.GenerationConfig`)
    instead of `map[string]any`.
15. Never re-implement transport, auth or retries. Call the generated client.
16. Betas live in an experimental package; Go's compat promise applies after GA.

### F. Go style
17. Go naming: `ID` not `Id`; no stutter (`decisions.DecisionsCreateRequest`).
18. Every exported symbol has a doc comment. Entry points and non-obvious
    APIs get a runnable `Example` test; don't write one per symbol.

### G. Lifecycles, scope and errors (added after the gx pilot)
19. Prose docs and reference-SDK behavior are spec too: every limit or
    incompatibility they state becomes a type-level or pre-send check.
20. Server lifecycles become types, not bool flags: a long-running operation
    returns a handle (`*ImportOp`) with `Wait(ctx)` / `Poll(ctx)`, never a bare
    name string the caller has to poll by hand. Handles are plain
    JSON-serializable values, so polling can resume in another process.
21. Config that must be resent every call belongs to a session/parent object,
    not to each call.
22. Fields the docs call unsupported are not exposed. Validation still runs
    after `WithRaw` hooks unless the caller opts out explicitly.
23. One error type for the whole SDK, wrapping the transport's error
    (`errors.As(err, &genai.APIError{})` must keep working). Failure kinds are
    `errors.Is`-able sentinels (validation, not found, operation failed).
    Classify where the failure is known; layers above add context with `%w`,
    never `%v`. Messages name the thing that failed (resource name, metric).
24. No exported type whose name or shape can change without a version bump
    you control (a generator's internal package, an unstable beta package). A
    dependency's stable public type (go-genai's) is fine and beats
    `map[string]any`.
25. Never port reference features that only make sense in the reference
    language (DataFrames, notebook display, HTML reports). Record the skip in
    the ledger.

### H. Learned from genkit-go
26. Scope options at compile time: each option type implements small
    interfaces with unexported methods (`CreateOption`, `ListOption`); an
    option shared by several calls implements several. Passing an option to
    a call that doesn't take it must not compile.
27. Validation errors name the Go API the caller used or should use
    (`FromHarborDataset: gs:// URI required`, `use WithAgent or
    WithInferenceConfig`), never the wire or reference-language field name.
28. When the reference renames something, keep the old Go name as an alias
    with `// Deprecated: use X.` until the next major version.
29. Panic only for programmer misuse at define/init time (like
    `regexp.MustCompile`). Never on the request path or on data from the
    network.
30. Tests use stdlib `testing` + go-cmp with want/got. No testify.

### I. Liveness
31. Don't port blind to deprecation. `deprecated` → skip and log it.
    `dormant` or `quiet` with a newer feature doing the same job → a
    needs-human ledger entry quoting the radar evidence; never an auto-skip.
    When a feature already ported goes dormant or is removed upstream, mark
    the Go API `// Deprecated:` naming the successor (R28); don't delete it.
32. Tell the adopting team what's beta. Mark every feature whose upstream is
    pre-GA: a beta/alpha API version (`v1beta1`), a preview/experimental
    namespace or name, an `@experimental`-style marker, or docs saying
    preview. Write the list to `BETA.md` (feature, signal, what may break).
    If the whole upstream is beta, say so in the package doc. If it's mixed,
    beta features go in an `exp` subpackage (R16) and their doc comments
    start with `Preview:`. Never silently mix beta and GA in one surface.

## Done means
- `go build`, `go vet`, `go test` pass.
- `INVENTORY.md`, `API.md`, `FLAGS.md`, `BETA.md` exist.
- A human can review the exported API (`go doc -all`) in a few minutes and
  every choice traces back to a rule or a flag.
