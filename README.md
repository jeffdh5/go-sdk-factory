# go-sdk-factory

turn a Python-first (or JS-first) SDK with handwritten logic into an idiomatic Go SDK for just the slice your team needs, and keep it current.

- **the skill** (`skill/`): Go SDK taste as an agent skill. 32 rules, each with motivation, evidence and history in `RATIONALE.md`
- **the eval set** (`evalset/`): 28 known generator and agent mistakes, each with an automatic check. runnable suite: in progress, see `evalset/EVALKIT_SPEC.md`
- **the sync loop** (`sync/`): triage upstream commits, translate the ones in scope, deprecation radar
- **rfcbot** (`bot/`): runs the loop unattended. upstream changes become PRs, public-API changes become RFCs first, and everything ships by lazy consensus (feedback gets addressed, silence after the window means go, removals need an explicit yes)
- **the proof**: [evalsgo](https://github.com/jeffdh5/evalsgo), Agent Platform evals in Go, ported with this kit (initial port + 12 synced upstream commits, no human in the loop)

## use it on your own SDK slice
1. copy `skill/` into your agent's skills folder (any agent that reads `SKILL.md`)
2. clone the reference SDK, run the radar on it: `python3 sync/radar.py your-config.json > LIVENESS.md` (config format in `sync/radar.py`)
3. ask your agent: "port <module> from <reference repo> to Go using the go-sdk-taste skill. reuse <Go core client> for transport"
4. review the needs-human entries in `DECISIONS.md` (expect ~20), mark each `human: <choice>`
5. to catch up later: put your slice's paths in `sync/scope.txt`, run `sync/triage.py`, hand each in-scope diff to the agent with `sync/TRANSLATE_PROMPT.md`. never regenerate from scratch

## demo (offline)
```
make setup
make problem     # generated Interactions/Decisions vs classic go-genai
make gx          # same tasks on an agent-built taste layer
make badground   # invalid configs: raw client sends 12/12, gx closes 6/15
make quickstart  # evalsgo (expects ../evalsgo)
make history     # evalsgo: port + 12 syncs
make sync-one N=07
make ledger      # 82 logged calls -> 27 real decisions, 21 for a human
```
live sync: `EVALSGO=../evalsgo AGENT_CMD="claude -p" ./sync/live-demo.sh`

## layout
- `skill/`: SKILL.md (what the agent reads), RATIONALE.md (why each rule), CHANGELOG.md, v1/
- `evalset/`: EVALSET.md (cases), README.md (where they came from, overfitting), EVALKIT_SPEC.md
- `sync/`: triage.py, TRANSLATE_PROMPT.md, scope.txt, radar.py + reports, .github/workflows template, replay/ (the 12 upstream diffs), ref-12/
- `demo/`: 01-problem, 02-gx-samples, 03-badground
- `examples/gx/`: the first pilot (taste layer over go-genai Interactions/Decisions)
- `ledger/`: the evalsgo decision ledgers (v1 vs v3) and review notes

## license
Apache-2.0. `sync/ref-12/` and `sync/replay/` contain excerpts of googleapis/python-aiplatform (Apache-2.0).
