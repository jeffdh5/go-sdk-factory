# eval set

`EVALSET.md` = 27 cases: 16 spec/generator mistakes (G1–G16) + 11 agent mistakes (A1–A11), each with an automatic check. exported from the claude doc on dec 15, 2026.

## where it came from
not designed upfront. it's a log of what broke, in 4 passes:
- **pass 1, taste (G11–G16):** wrote the same 5 tasks against classic go-genai vs the generated Interactions/Decisions packages and read the generated code (`demo/01-problem`). pointer-required fields, wrapper structs, cursor streams, per-op errors, untyped maps, panics
- **pass 2, bad ground (G3–G10):** read the Interactions docs (overview, background execution) for every rule the spec doesn't encode, then probed each one through the raw client on a recording fake (`demo/03-badground`). everything expressible went through
- **pass 2.5, accidents (G1, G2):** found while building the probes: the union `Type` is ignored and an extra payload silently dropped (`make d6`); the function-result object variant is an empty struct
- **pass 3, agent output (A1–A8):** ran the agent with the 18-rule skill to build gx, then reviewed what it made
- **pass 4, priors (A9–A11):** common failure patterns we haven't caught yet. tagged "suspected", not scored until seen

## known bias
- **one API:** every G case comes from Interactions/Decisions
- **one agent run, one reviewer:** A1–A8 = what one review of one run noticed
- **rules and cases co-evolved:** rules 19–25 were written *after* seeing the failures they fix. so a gx v2 that passes them proves less than it looks like
- **not runnable yet:** only the wire probes exist as code (`badground`). static, must-not-compile and behavior checks are still spec

## how we keep from overfitting
- **dev / held-out split.** Interactions/Decisions = dev set: you may write rules from it. every new API (evalsgo, file search, …) gets scored *before* anyone reads its failures. that's the number that counts
- **cases test properties, not fixtures.** e.g. "no doc-listed limit reaches the server", generated from each API's docs, not "choice has 2–255 options". a rule hardcoded to one API scores 0 on held-out
- **rules need 2 sources.** a review finding becomes a rule only if it shows up in 2+ APIs, or an authoritative go source backs it (style guide, effective go, go vet). otherwise it's a per-API note
- **pair every "close it" check with a "still usable" check.** an agent can ace must-not-compile by deleting features. A5 (every doc-listed feature is first-class or has a ledger entry) + sample line counts are the counterweight
- **rules can lose.** D48 showed rule 24 was too strict. each rule tracks the cases it fixed *and* the ones it hurt; a net-negative rule gets loosened or cut. hard cap on rule count
- **different eyes on review.** a different model (or human) reviews than generates, so the reviewer isn't grading its own blind spots
- **variance check.** run the same API 3x (A11); a rule that only helps one run is noise

## next
1. turn badground + samples into a go test suite that runs against any candidate SDK
2. add static passes (G11–G16, A1) and must-not-compile programs (G1, G8, A6)
3. score gx v1 → add rules → regenerate → score v2 on the dev set
4. score evalsgo (held-out) with the same suite, plus the 4 review findings in `ledger/README.md` as new candidate cases
