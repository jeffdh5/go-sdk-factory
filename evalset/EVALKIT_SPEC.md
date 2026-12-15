# evalkit spec: make the eval set runnable

goal: `go test ./evalkit/...` scores any candidate Go SDK against the cases in `EVALSET.md` and prints a score + a list of what leaks. today only the wire probes exist (`demo/03-badground`).

## shape
- package `evalkit` with one `Case` per eval case: `ID` (G1, A12…), `Severity` (S1/S2/S3), `Kind` (static, mustnotcompile, wire, behavior), and a check func
- a candidate SDK plugs in through a small adapter per API (how to build each probe request with it), so the same cases run on the raw generated client, gx, or any other port
- result per case: `closed-by-types` (2), `closed-pre-send` (1), `leaks` (0), `n/a` (not expressible). weight S1×3, S2×2, S3×1. print the total and the leak list, and write JSON for CI

## the 4 check kinds
- **static** (G11–G16, A1, A10, A12): go/packages + go/types over the candidate's exported API
  - pointer types on fields whose doc says "Required"
  - required spec fields not positional
  - cursor streams / manual paging instead of iter.Seq2
  - generated or internal-package types in exported signatures
  - stutter, trailing underscores, panics reachable from exported funcs (setup-time panics allowed)
  - 2+ exported constructors that build the same server concept (A12)
- **must-not-compile** (G1, G8, A6): tiny programs in testdata, built with `go build`; a build failure = closed by types
- **wire** (G3–G7, G10, A4): a recording httptest server; "did a request go out?" decides leak vs closed. port `demo/03-badground` here
- **behavior** (A3, A7, G7): scripted fakes, e.g. a tool loop that never ends must return an error; a chained call must resend per-turn config

## acceptance
- runs on `examples/gx` and on the raw generated client and reproduces today's numbers: raw 0/12 closed, gx 6/15 closed
- adding a case = one file + one testdata program or probe
- no network; Go stdlib + golang.org/x/tools only
