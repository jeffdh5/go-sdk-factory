---
name: go-sdk-taste
description: Wrap a spec-generated Go client (e.g. Speakeasy output) in a thin, idiomatic Go layer that applies fixed taste rules. Use when a new API ships as generated Go and needs a hand-quality surface.
---

# go-sdk-taste

You are building the **per-API taste layer** for a generated Go client. The
generated client is the source of truth for wire format, transport, auth and
retries. You never touch it, and you never re-implement it. Your layer is a
thin package on top that makes the API feel like hand-written Go.

## Inputs (read all before writing code)

1. **The spec.** Where no OpenAPI file exists, the generated model packages
   *are* the spec: struct fields, `json` tags, union types, and the doc comments
   (which carry `Required.`, limits like "between 2 and 255", "at least one",
   "mutually exclusive"). Read every model file for the APIs in scope.
2. **The docs.** Doc comments + any `examples/` dir in the repo.
3. **rules.md** next to this skill: cross-field constraints the spec can't say.
   It may be empty. Don't invent rules to fill it.
4. **The core.** The generated client's operations, and any handwritten helpers
   already in the repo (accumulators, continuation, `genai.Ptr`, error types,
   iterator patterns in the classic API). Reuse them. Grep before you write.

## Workflow

1. Inventory: list every operation, request type, union (oneOf), required field,
   documented limit, and mutually-exclusive pair. Write it to `INVENTORY.md`.
2. Design the public surface on paper first (`API.md`): signatures only, one
   line each, with which rule(s) drove each choice.
3. Implement.
4. Write a runnable `Example*` test for every exported symbol, against an
   `httptest` server with canned JSON (see `fake.go` for the wire shapes).
5. Run `go build`, `go vet`, `go test`. All must pass.
6. Write `FLAGS.md`: everything ambiguous, every rule you couldn't apply, every
   place you guessed. **Flag instead of guessing** whenever the spec is unclear
   about validity.

## The rules

### A. Shape of the call
1. Required inputs are positional args; optional ones are `WithX` functional
   options. Never one big struct mixing required and optional.
   `client.Interact(ctx, model, input, gx.WithTools(t))`
2. `ctx` first; return `(T, error)`. Always.
3. Verbs come from the domain, not HTTP: `Decide`, `Interact`, not
   `CreateDecision` / `CreateInteractionRequest`.

### B. Make invalid states unrepresentable
4. Discriminated unions (oneOf on `type`) get one constructor per variant. Never
   a struct with a `Type string` plus optional fields.
   `AskChoice(...)`, `AskYesNo(...)`, not `Question{Type: "choice", ...}`.
5. Fields only some variants need become required params of that variant's
   constructor. `AskChoice` takes options; `AskYesNo` can't take criteria.
6. Mutually exclusive fields become separate options that error if combined
   (e.g. continuing from a previous id vs. sending full history). Combining
   them fails **before** sending.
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
    minimal one if core has none — flag it).

### E. Escape hatches + compat
14. Always provide `WithRaw(func(*GeneratedRequest))` and `.Raw()`. New API
    fields must be usable on day 0 without us.
15. Never re-implement transport, auth or retries. Call the generated client.
16. Betas live in an experimental package; Go's compat promise applies after GA.

### F. Go style
17. Go naming: `ID` not `Id`; no stutter (`decisions.DecisionsCreateRequest`).
18. Every exported symbol has a doc comment and a runnable `Example` test.

## Done means
- `go build`, `go vet`, `go test` pass.
- `INVENTORY.md`, `API.md`, `FLAGS.md` exist.
- A human can review the exported API (`go doc -all`) in a few minutes and
  every choice traces back to a rule or a flag.
