# bench: is the skill actually getting better?

classic ML setup for the taste skill, so "v4 is better" is a measured claim, not a vibe.

## the unit
a **port task**: "port this small slice of a Python library to Go". a fresh agent does it with the skill, then the harness scores it. many small tasks beat a few big ones: cheaper per run, better statistics.

## splits
- **train** (`tasks/train`): libraries the rules were written from (langextract, evals, docai). regression only. a win here proves nothing about generalizing
- **dev** (`tasks/dev`): hill-climb here. run every skill change, read the failures, fix the skill
- **test** (`tasks/test`): **held out.** non-Google Python AI libs (partial-json-parser, semchunk, langchain text splitters)
  - locked by hash in `test.lock`: the harness refuses to run if the tasks changed without a re-lock (`lock.py`, with a reason in the commit)
  - results are **scores only**: no failure details, no ports kept. reading test failures leaks the test set into the rules
  - run it at milestones (e.g. "is v4 better than v3.2?"), not on every change

## metrics (all automatic, no LLM judge)
- **replay rate (primary):** share of recorded upstream calls the Go port reproduces exactly. per task, a harness-owned `cases.py` calls the real Python library with fixed + randomized inputs (ASCII, accents, CJK, emoji, odd whitespace) and records input → output/error
  - recordings are made **after** the port and kept **outside** it, so the agent never sees expected answers
  - the agent writes one adapter (`benchCall`, behind a `bench` build tag) and the harness's own replay test calls it
  - adapters that read files or embed data are disqualified (replay = 0)
- **green:** build + vet + the port's own tests
- **hygiene:** staticcheck findings, `panic(` in library code
- **review surface:** hand-written LOC, needs-human count. **reported, never optimized.** scoring on LOC rewards deleting validation and docs
- phase 2, not built yet: downstream tasks (an agent writes app code against the SDK; count errors + planted silent bugs) and the eval-set mistake detectors as runnable checks

## noise
agent runs vary. `aggregate.py --compare A B` calls a per-task change **real** only if the mean gain beats the run-to-run spread (max − min across seeds) of both. that needs `runs: 3`. `runs: 1` is a smoke test.

## the loop
1. change the skill on a branch (rules cite train/dev evidence + how many ports showed it)
2. Actions → bench → split `dev`, runs `3`, label it (e.g. `skill-v4-draft`)
3. compare against the last dev baseline. keep the change if it's real, else drop it
4. at a milestone: split `test`, runs `3`. that's the number you quote

## cost
every run spends real money from the capped Anthropic workspace (workload identity federation, no API key). defaults are cheap on purpose: Sonnet, 1 run, max 3 jobs in parallel. the Console shows spend per run. dev × 3 runs = 3 ports per dev task.

## running one task locally
```
python3 bench/run_task.py bench/tasks/dev/chonkie-recursive --out r.json               # full run (needs the claude CLI + auth)
python3 bench/run_task.py bench/tasks/train/langextract-chunking --port-dir ~/langextractgo --out r.json   # score an existing port
```
both install the upstream library into the current Python, so use a throwaway venv or container.
