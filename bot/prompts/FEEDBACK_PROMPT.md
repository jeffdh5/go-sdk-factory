# Address review feedback on a bot PR

You opened a {{KIND}} PR on a Go port of a reference SDK. Humans left feedback.
Address it.

Inputs:
- Skill: `{{SKILL_DIR}}/SKILL.md`, `{{SKILL_DIR}}/RATIONALE.md`.
- Go port (checked out on the PR's branch): `{{GO_DIR}}`.
- Design doc for this PR: `{{RFC_FILE}}`.
- New feedback since your last update: `{{FEEDBACK_FILE}}`.

For each feedback item:
- if it's right, change the RFC (for an RFC PR) or the code + tests (for a sync
  or impl PR). record any changed decision in the RFC's Decisions section or in
  `DECISIONS.md`, marked `human: <choice> (review feedback)`
- if you disagree, don't change it; explain why, citing the skill rule or
  evidence. the human can push back again
- if it's a question, answer it

For code PRs, `go build ./...`, `go vet ./...` and `go test ./...` must pass.

Then write `{{REPLY_FILE}}`: a short reply to post on the PR, one bullet per
feedback item (what you changed, or why not). Keep it plain and specific.
