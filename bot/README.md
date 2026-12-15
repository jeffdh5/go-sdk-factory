# rfcbot

keeps a Go port fast-following its reference SDK. every upstream change becomes a PR; changes to the public API become an RFC first; everything ships by lazy consensus.

## what it does
- **watch** (scheduled): finds upstream commits since the port's `UPSTREAM.md`, triages them (`sync/triage.py`), and opens the next PR. one bot PR at a time, so upstream order holds
  - nothing to port → a PR that moves `UPSTREAM.md` and logs to `SKIPPED.md`
  - no public surface added or removed → **sync PR**: the agent ports it (`prompts/IMPLEMENT_PROMPT.md`)
  - public surface added → **RFC PR**: the agent writes `rfcs/NNNN-*.md` (`prompts/RFC_PROMPT.md`, `RFC_TEMPLATE.md`)
  - public surface removed/renamed, or upstream says breaking → RFC PR that **needs explicit approval**
- **sweep** (scheduled + on every human comment/review): moves each open bot PR forward
  - new human feedback → the agent addresses it (`prompts/FEEDBACK_PROMPT.md`), replies, restarts the window
  - `/rfc approve` or an approving review → accept now
  - `/rfc hold` / `/rfc resume` → pause / unpause
  - window over, nothing unresolved → accept: merge. for an RFC, merge it and open the implementation PR
  - explicit-approval PRs → never accepted on silence; one nudge when the window ends
  - failing checks → never merged
- **plan**: prints what watch would do next, touches nothing (good for a first look)

state lives in a hidden JSON block in each PR body, so the bot is stateless between runs.

## set it up on a port
1. in the port repo, add `.rfcbot.json`:
   ```json
   {
     "upstream": "https://github.com/OWNER/reference-sdk",
     "upstream_branch": "main",
     "watch_paths": ["path/to/module/", "tests/path/"],
     "public_files": ["path/to/module/client.py", "path/to/module/types.py"],
     "scope_file": ".rfcbot/scope.txt",
     "rfc_window_hours": 72,
     "sync_window_hours": 24,
     "impl_window_hours": 24,
     "rfc_dir": "rfcs"
   }
   ```
   - `watch_paths`: what upstream changes count
   - `public_files`: where public surface is declared. a new public `def` or `class` there means an RFC
   - `scope_file`: the reference method names your slice covers (one per line), for triage
2. `UPSTREAM.md` must contain the 40-char upstream commit the port is synced to
3. `.gitignore`: `.rfcbot/upstream/` and `.rfcbot/work/`
4. copy `workflow-template.yml` to `.github/workflows/rfcbot.yml`
5. model access, no stored key: Claude Console → Workload identity → Connect workload → GitHub Actions. pin the rule to your owner (numeric ID), repo, `refs/heads/main` and `workflow` = `rfcbot`, enable it only in a workspace with a spend limit, and put the 4 IDs it shows (rule, organization, service account, workspace) in repo variables `ANTHROPIC_FEDERATION_RULE_ID`, `ANTHROPIC_ORGANIZATION_ID`, `ANTHROPIC_SERVICE_ACCOUNT_ID`, `ANTHROPIC_WORKSPACE_ID`. the bot refreshes the short-lived GitHub OIDC token file while the agent runs. (or set `AGENT_CMD` to another agent CLI and give it its own credentials.) optional `RFCBOT_TOKEN`: a fine-grained PAT so bot PRs trigger CI
6. repo setting: Actions → General → "Allow GitHub Actions to create and approve pull requests"
7. dry run first: Actions → rfcbot → Run workflow → dry_run

## tests
`python3 -m unittest bot/test_rfcbot.py` covers classification and every lazy-consensus decision.

## security
- only OWNER/MEMBER/COLLABORATOR comments steer the bot; everyone else is ignored
- the agent never sees GitHub tokens and the checkout keeps no git credentials; only the bot pushes
- no Anthropic API key exists: GitHub's per-run OIDC token is exchanged for a short-lived one, and the federation rule only matches this workflow on `main` in this repo
- spend is capped by the workspace the rule targets

## known limits (v1)
- one PR at a time: a slow RFC holds up later upstream changes. fine at this upstream's pace, revisit if it piles up
- surface detection is name-based (`def`/`class` added or removed in `public_files`). a signature change on an existing method goes in as a sync PR; reviewers catch anything big
- an approval given in the same round as other feedback is reset when the agent addresses that feedback; approve again after
- CI on bot PRs: pushes made with the built-in Actions token don't trigger other workflows, so the bot dispatches your CI workflow (`RFCBOT_CI_WORKFLOW`, default `ci.yml`) on its branch after every push. your CI needs a `workflow_dispatch:` trigger and the bot workflow needs `actions: write`. a PAT in `RFCBOT_TOKEN` makes this unnecessary
