# Port a slice of a Python library to idiomatic Go

You are being benchmarked. Work only in the current directory ({{PORT_DIR}}), an empty Go module.

## Inputs
- The taste skill: {{SKILL_DIR}}/SKILL.md. Read it first and follow it. RATIONALE.md explains each rule.
- The upstream Python source (read-only): {{UPSTREAM}}. Slice paths: {{SLICE_PATHS}}.
  Its tests are there too; use them to understand behavior.

## The slice
{{SLICE}}

## Deliverables
1. An idiomatic Go package at the module root (the API you'd want to ship), with tests. No network in tests.
2. DECISIONS.md: every judgment call a reviewer could reasonably make differently, each with a line
   `needs-human: yes` or `needs-human: no`.
3. A bench adapter in `bench_adapter.go`, first line `//go:build bench`, same package as the root, defining
   `func benchCall(name string, args map[string]any) (any, error)`. The harness calls it with recorded
   upstream inputs and compares the JSON of what you return against what upstream returned:
{{ADAPTER}}
   The adapter must call your Go API and translate shapes. It must not read files or embed data.
   JSON numbers arrive as float64. Offsets the spec says are "Python code points" must be returned
   in code points even if your Go API uses bytes.

## Rules
- `go build ./... && go vet ./... && go test ./...` must pass when you finish.
- Don't look for, create, or guess expected outputs for the harness; you won't see them.
- Keep the shipped API free of bench concerns: the adapter only exists under the `bench` build tag.
- Seed for any randomized choices: {{SEED}}.
