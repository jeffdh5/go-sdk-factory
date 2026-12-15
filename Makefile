# go-sdk-factory demo targets. everything runs offline against local fakes.
# evalsgo targets expect the evalsgo repo checked out next to this one (override EVALSGO=...).
EVALSGO ?= ../evalsgo

.PHONY: setup problem mixcheck skill gx badground d6 quickstart history sync-one ledger evalset radar test

setup:            ## one time: fetch go-genai + deps
	go mod tidy

# 1. the problem: classic go-genai vs generated Interactions/Decisions
problem:
	go run ./demo/01-problem

mixcheck:         ## must NOT compile: classic types can't mix with generated ones
	-go build -tags mixcheck -o /dev/null ./demo/01-problem/mixcheck

# 2. taste is a skill file
skill:
	@grep -nE '^[0-9]+\.|^### |^## ' skill/SKILL.md | head -80

# 3. same tasks on gx (agent-built taste layer), then the bad-ground matrix
gx:
	go run ./demo/02-gx-samples

badground:
	go run ./demo/03-badground

d6:               ## generator bug G1: union Type ignored, payload silently dropped
	go run ./demo/03-badground/d6

# 4. evalsgo (separate repo)
quickstart:
	cd $(EVALSGO) && go run ./examples/quickstart

history:
	git -C $(EVALSGO) log --oneline | head -20

sync-one:         ## one upstream python commit next to the go commit it became (N=07 by default)
	@N=$${N:-07}; \
	echo "=== upstream python change $$N ==="; cat sync/replay/$$N-*.stat.txt; \
	C=$$(git -C $(EVALSGO) log --format=%h --grep="^sync $$N "); \
	echo; echo "=== go commit the agent made ==="; git -C $(EVALSGO) show --stat --format="%h %s" $$C | tail -20

# 5. where the human goes
ledger:
	@echo "v1 (first pass):"; grep -c '^### D' ledger/v1-82/DECISIONS.md || true
	@echo "v3 decisions:";    grep -c '^### ' ledger/v3/DECISIONS.md || true
	@echo "v3 needs-human:";  grep -c 'status: agent — needs-human' ledger/v3/DECISIONS.md || true

evalset:
	@sed -n '1,40p' evalset/EVALSET.md

radar:            ## deprecation radar backtest (needs a genkit clone at /tmp/gk; see sync/radar/)
	python3 sync/radar.py sync/radar/genkit-js-backtest.json

test:
	go vet ./...
	go test ./...
