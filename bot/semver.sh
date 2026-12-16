#!/usr/bin/env bash
# Decide the semver bump between the last release tag and HEAD, by measuring the
# exported API with apidiff (never by asking the agent).
#
# usage: semver.sh [repo dir]     prints: bump=<none|patch|minor|major> base=<tag> next=<version>
#        (and cut=true when go.mod already carries the new /vN path)
#        details of every API change go to stderr and to $SEMVER_REPORT if set.
#
# rules:
#   major  apidiff reports an incompatible change in any package, or a package was removed
#          (in v0 that's a minor instead, with breaking=true: v0 has no compat promise)
#   minor  only compatible (additive) changes
#   patch  exported API identical, but files changed
#   none   nothing changed since the tag
# a module path suffix bump (/vN in go.mod) above the last tag's major means a cut major: next=vN.0.0
set -euo pipefail
REPO="$(cd "${1:-.}" && pwd)"
APIDIFF="${APIDIFF:-apidiff}"
cd "$REPO"

base="$(git describe --tags --abbrev=0 --match 'v[0-9]*' 2>/dev/null || true)"
mod="$(go list -m)"
mod_major=1
[[ "$mod" =~ /v([0-9]+)$ ]] && mod_major="${BASH_REMATCH[1]}"

if [[ -z "$base" ]]; then
  echo "bump=minor base=none next=v0.1.0"; exit 0
fi
IFS=. read -r bmaj bmin bpat <<<"${base#v}"
bpat="${bpat%%-*}"

if (( mod_major >= 2 && mod_major > bmaj )); then
  echo "bump=major base=$base next=v${mod_major}.0.0 cut=true"; exit 0
fi
if git diff --quiet "$base" HEAD -- '*.go' go.mod go.sum '**/testdata/**'; then
  echo "bump=none base=$base next=$base"; exit 0
fi

work="$(mktemp -d)"; trap 'git worktree remove --force "$work/old" >/dev/null 2>&1 || true; rm -rf "$work"' EXIT
git worktree add -q --detach "$work/old" "$base"

pkgs() { (cd "$1" && go list ./... | grep -v -E '/(internal|examples?|testdata)(/|$)'); }
old_pkgs="$(pkgs "$work/old")"; new_pkgs="$(pkgs "$REPO")"

incompatible=0; compatible=0; report=""
for p in $old_pkgs; do
  if ! grep -qx "$p" <<<"$new_pkgs"; then incompatible=1; report+=$'\n'"package removed: $p"; continue; fi
  f="$work/$(echo "$p" | tr / _)"
  (cd "$work/old" && "$APIDIFF" -w "$f.old" "$p")
  (cd "$REPO" && "$APIDIFF" -w "$f.new" "$p")
  out="$("$APIDIFF" "$f.old" "$f.new" || true)"
  if [[ -n "$out" ]]; then
    report+=$'\n'"## $p"$'\n'"$out"
    grep -q '^Incompatible changes:' <<<"$out" && incompatible=1
    grep -q '^Compatible changes:' <<<"$out" && compatible=1
  fi
done
for p in $new_pkgs; do grep -qx "$p" <<<"$old_pkgs" || { compatible=1; report+=$'\n'"package added: $p"; }; done

breaking=false
if (( incompatible && bmaj == 0 )); then
  # v0: no compat promise (Go convention). breaking changes ship as a minor;
  # v1.0.0 is the human gate (/release major).
  bump=minor; breaking=true; next="v0.$((bmin+1)).0"
elif (( incompatible )); then bump=major; breaking=true; next="v$((bmaj+1)).0.0"
elif (( compatible )); then bump=minor; next="v${bmaj}.$((bmin+1)).0"
else bump=patch; next="v${bmaj}.${bmin}.$((bpat+1))"; fi

[[ -n "$report" ]] && { echo "$report" >&2; [[ -n "${SEMVER_REPORT:-}" ]] && echo "$report" > "$SEMVER_REPORT"; }
echo "bump=$bump base=$base next=$next cut=false breaking=$breaking"
