# Implement one upstream change in the Go port

You are the sync agent. One upstream commit landed in the reference SDK. Apply
its meaning to the Go port, nothing more.

Inputs:
- Skill: `{{SKILL_DIR}}/SKILL.md` (taste rules + ledger format). Follow it.
- Go port: `{{GO_DIR}}` (read `DECISIONS.md` and `UPSTREAM.md` first).
- Upstream commit `{{SHA}}`: `{{DIFF_FILE}}` (subject, body and diff).
- Triage: `{{TRIAGE_JSON}}` (bucket + reasons).
- Reference at this commit: `{{REF_DIR}}` (full files, for context).
- Accepted design: `{{RFC_FILE}}`. If this is a real path, it is binding: the
  exported API must match its "Proposed Go API" and its decisions. If you find
  the design can't work, implement the closest thing and explain the gap at the
  top of `SYNC_NOTES.md`; don't silently change the design.

Steps:
1. Replace `SYNC_NOTES.md` with a short **language-neutral change summary**:
   what changed in behavior, wire format, types and defaults.
2. Decide what the change means for Go:
   - wire/type changes → port them
   - behavior changes in handwritten logic → port the behavior, in Go style
   - changes the Go port already covers some other way → change nothing, say why
   - any new judgment call → a ledger entry in `DECISIONS.md` (never re-decide
     an entry marked `human:`)
3. Implement it. Add or update tests that pin the new behavior, derived from
   the reference diff (its tests are the oracle).
4. `go build ./...`, `go vet ./...`, `go test ./...` must pass.
5. Update `UPSTREAM.md` to `{{SHA}}`.
6. Update `API.md` / `BETA.md` if the public surface or its beta status changed.
7. Finish `SYNC_NOTES.md` with: files changed, tests added, new ledger
   entries, and anything you skipped and why.

Never touch code unrelated to this commit. Small diffs are the point.
