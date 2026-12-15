# skill changelog

## v3.2 (dec 15, 2026): beta warnings
- R32: detect pre-GA upstream features and surface them (BETA.md, package doc, exp + Preview:)

## v3.1 (dec 15, 2026): liveness
- input 6: LIVENESS.md from sync/radar.py; R31 don't port blind to deprecation
- evidence: genkit JS retriever backtest + python evals run (sync/radar/)

## v3 (dec 15, 2026): cross-checked against genkit-go
- added RATIONALE.md: motivation, evidence and change history for every rule
- R1: defaulted/alternative inputs count as optional; nil-able options struct OK for low-level data config
- R4: opaque only for input-only unions; round-tripped data may be a tagged struct + constructors + IsX()
- R6: repeats never error (accumulate / last-wins / zero no-op); only server-rejected combos fail pre-send
- R13: final stream value carries the result; partial result returned with the error
- R14: pass through the core SDK's typed config instead of map[string]any
- R18: Example tests for entry points + non-obvious APIs, not every symbol
- R20: operation handles are JSON-serializable
- R23: errors.Is sentinels, classify where known, %w not %v, messages name the thing
- R24: ban only types that can change without a version bump you control
- new R26–R30: compile-time option scoping, errors name Go APIs, deprecated aliases on rename, panics only at setup, stdlib tests
- evidence: genkit-ai/genkit go/ history (24e4a4801, 5e0e25d56, 611a9188b, f5b24c909, de6fb01fc, 2fed8df89, a209ac17f) + go/AGENTS.md

## v2 (dec 14, 2026)
- rules 19–25 from the gx pilot, decision ledger, decision-vs-trace definition

## v1 (dec 11, 2026)
- the original 18 rules
