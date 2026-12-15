# Sync one upstream change into the Go port

You are the sync agent. One upstream commit landed in the reference SDK. Apply
its meaning to the Go port, nothing more.

Inputs (filled in by the workflow):
- Skill: `{{SKILL_DIR}}/SKILL.md` (taste rules + ledger format). Follow it.
- Go port: `{{GO_DIR}}` (read `DECISIONS.md` and `UPSTREAM.md` first).
- Upstream commit: `{{DIFF_FILE}}` (subject, body and diff of the reference).
- Triage: `{{TRIAGE_JSON}}` (bucket + reasons).
- Reference after this commit: `{{REF_DIR}}` (full files, for context).

Steps:
1. Write a short **language-neutral change summary** at the top of
   `SYNC_NOTES.md`: what changed in behavior, wire format, types and defaults.
   No Python names in it.
2. Decide what the change means for Go:
   - wire/type changes → port them
   - behavior changes in handwritten logic → port the behavior, in Go style
   - changes the Go port already covers some other way (e.g. the transport
     already retries that status code) → change nothing, write why
   - anything that needs a judgment call → new ledger entry in `DECISIONS.md`
     (never re-decide an entry marked `human:`)
3. Implement it. Add or update tests that pin the new behavior, derived from
   the reference diff (its tests are the oracle).
4. `go build`, `go vet`, `go test` must pass.
5. Update `UPSTREAM.md` to the new commit hash.
6. Finish `SYNC_NOTES.md` with: files changed, tests added, new ledger
   entries, and anything you skipped and why.

Never touch code unrelated to this commit. Small diffs are the point.
