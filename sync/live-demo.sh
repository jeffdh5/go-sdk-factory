#!/usr/bin/env bash
# live sync demo: replay upstream python commit 12 (dc2ec5ef8) onto evalsgo, live.
#
#   EVALSGO=../evalsgo AGENT_CMD="claude -p" ./sync/live-demo.sh
#
# - makes a worktree of the evalsgo repo from its demo-live branch (rewound to sync 11)
# - fills in sync/TRANSLATE_PROMPT.md and hands it to your coding agent
# - the agent edits the port and runs go test; you review the diff
# AGENT_CMD gets the prompt text as its last arg. swap in whatever agent CLI you use
# (and whatever flag it needs to edit files without asking).
set -euo pipefail
KIT=$(cd "$(dirname "$0")/.." && pwd)
EVALSGO=$(cd "${EVALSGO:-$KIT/../evalsgo}" && pwd)
WT="$EVALSGO/../evalsgo-live"
AGENT_CMD=${AGENT_CMD:-"claude -p"}

git -C "$EVALSGO" worktree remove --force "$WT" 2>/dev/null || true
git -C "$EVALSGO" branch -f demo-live-run demo-live
git -C "$EVALSGO" worktree add -q "$WT" demo-live-run

sed -e "s#{{SKILL_DIR}}#$KIT/skill#" \
    -e "s#{{GO_DIR}}#$WT#" \
    -e "s#{{DIFF_FILE}}#$(ls "$KIT"/sync/replay/12-*.diff)#" \
    -e "s#{{TRIAGE_JSON}}#$(ls "$KIT"/sync/replay/12-*.triage.json)#" \
    -e "s#{{REF_DIR}}#$KIT/sync/ref-12#" \
    "$KIT/sync/TRANSLATE_PROMPT.md" > /tmp/sync-prompt.md

echo "upstream change:"; head -4 "$KIT"/sync/replay/12-*.stat.txt; echo
echo "running: $AGENT_CMD <prompt>  (in $WT)"
cd "$WT"
$AGENT_CMD "$(cat /tmp/sync-prompt.md)"

echo; echo "=== result ==="
git status --short
go test ./...
echo "compare with the pre-recorded sync: git -C $EVALSGO diff demo-live-run main -- '*.go'"
