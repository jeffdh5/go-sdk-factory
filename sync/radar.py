#!/usr/bin/env python3
"""Deprecation radar: per-feature liveness from a reference SDK's git history.

Usage:
    python3 radar.py config.json > LIVENESS.md

Config (JSON):
    {
      "repo": "/path/to/reference/repo",
      "as_of": "2026-11-30",                 # judge history up to this date (backtests)
      "package": ["js/ai/src"],              # the area the features live in
      "sweep_files": 20,                     # a commit touching more files than this is a sweep
      "usage_paths": ["js/testapps", "samples"],  # where real usage lives (samples, test apps)
      "features": {
        "retriever": {"paths": ["js/ai/src/retriever.ts"],
                      "main": "export function defineRetriever",   # marker must sit right above this
                      "usage": "ai\\.retrieve\\(|defineRetriever"},
        "batch_evaluate": {"functions": {"files": ["a/evals.py", "b/evals.py"],
                                         "name": "batch_evaluate"}}
      }
    }

Labels:
    deprecated  an explicit marker (deprecated / DeprecationWarning) right above the
                feature's main declaration ("main" regex)
    dormant     no focused commit for >= 9 months while the package is active, and no
                sample/test-app commit touching its usage in 12 months
    stable      idle >= 9 months, but samples still add or change usage (done, not dead)
    quiet       no focused commit for 4-9 months
    new         younger than 9 months with no focused commit yet
    active      a focused commit within 4 months

A "focused" commit changes the feature and is not a sweep. A sweep touches more
than sweep_files files, or is a chore/style/build/ci/docs/test/refactor commit.
Sweeps keep a feature compiling; they say nothing about anyone investing in it.
Deprecation markers on sub-items (one option, one field) are listed but don't
change the label.

Dormant and quiet are signals, not verdicts: the porting agent turns them into
needs-human ledger entries with this evidence attached.
"""
import functools
import json
import re
import subprocess
import sys
from datetime import date, datetime

SWEEP_TYPES = re.compile(r"^(chore|style|build|ci|docs|test|refactor)(\(|!|:)", re.I)
MARKER = re.compile(r"deprecat|DeprecationWarning|@deprecated", re.I)


def git(repo, *args):
    return subprocess.run(["git", "-C", repo, *args], capture_output=True, text=True, check=True).stdout


def months_between(a, b):
    return (b.year - a.year) * 12 + (b.month - a.month) + (b.day - a.day) / 30.0


class Repo:
    def __init__(self, path, as_of):
        self.path = path
        self.as_of = as_of
        self.rev = git(path, "rev-list", "-1", f"--before={as_of}T23:59:59", "HEAD").strip()
        self._nfiles = {}

    def log(self, paths):
        out = git(self.path, "log", self.rev, "--format=%H\t%ad\t%s", "--date=short", "--", *paths)
        rows = []
        for line in out.splitlines():
            h, d, s = line.split("\t", 2)
            rows.append((h, datetime.strptime(d, "%Y-%m-%d").date(), s))
        return rows

    def nfiles(self, h):
        if h not in self._nfiles:
            out = git(self.path, "diff-tree", "--no-commit-id", "--name-only", "-r", "--root", h)
            self._nfiles[h] = len(out.splitlines())
        return self._nfiles[h]

    @functools.lru_cache(maxsize=None)
    def show(self, rev, path):
        try:
            return git(self.path, "show", f"{rev}:{path}")
        except subprocess.CalledProcessError:
            return None


def is_sweep(repo, h, subject, limit):
    return bool(SWEEP_TYPES.match(subject)) or repo.nfiles(h) > limit


def py_func_ranges(src, name):
    """Line ranges (1-based, inclusive) of every `def name` in src, sync or async."""
    lines = src.splitlines()
    starts = [i for i, l in enumerate(lines) if re.match(rf"\s*(async\s+)?def {re.escape(name)}\(", l)]
    ranges = []
    for s in starts:
        indent = len(lines[s]) - len(lines[s].lstrip())
        e = len(lines)
        for j in range(s + 1, len(lines)):
            l = lines[j]
            if l.strip() and (len(l) - len(l.lstrip())) <= indent and re.match(r"\s*(async\s+def|def|class|@)", l):
                e = j
                break
        ranges.append((s + 1, e))
    return ranges


@functools.lru_cache(maxsize=None)
def touched_lines(repo, h, path):
    """New-file line numbers touched by commit h in path (from -U0 hunks)."""
    out = git(repo.path, "show", "-U0", "--format=", h, "--", path)
    lines = set()
    for m in re.finditer(r"^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@", out, re.M):
        start, count = int(m.group(1)), int(m.group(2) or 1)
        lines.update(range(start, start + max(count, 1)))
    return lines


def feature_commits(repo, spec, cache):
    if "paths" in spec:
        return repo.log(spec["paths"])
    fn = spec["functions"]
    hits = []
    for path in fn["files"]:
        for h, d, s in cache.setdefault(path, repo.log([path])):
            src = repo.show(h, path)
            if not src:
                continue
            ranges = py_func_ranges(src, fn["name"])
            if not ranges:
                continue
            t = touched_lines(repo, h, path)
            if any(a <= ln <= b for a, b in ranges for ln in t):
                hits.append((h, d, s))
    return sorted(set(hits), key=lambda r: r[1], reverse=True)


def main_markers(src, main):
    """Markers in the 6 lines above a line matching main (a JSDoc / decorator block)."""
    lines = src.splitlines()
    found = set()
    for i, l in enumerate(lines):
        if re.search(main, l):
            for m in MARKER.finditer("\n".join(lines[max(0, i - 6):i + 1])):
                found.add(m.group(0).lower())
    return sorted(found)


def usage_commits(repo, cfg, spec, as_of):
    if not spec.get("usage") or not cfg.get("usage_paths"):
        return None
    out = git(repo.path, "log", repo.rev, f"--since={as_of.replace(year=as_of.year - 1)}", "--format=%h",
              f"-G{spec['usage']}", "--", *cfg["usage_paths"])
    return len(out.split())


def feature_source(repo, spec):
    if "paths" in spec:
        return "\n".join(filter(None, (repo.show(repo.rev, p) for p in spec["paths"])))
    fn = spec["functions"]
    parts = []
    for path in fn["files"]:
        src = repo.show(repo.rev, path)
        if not src:
            continue
        lines = src.splitlines()
        for a, b in py_func_ranges(src, fn["name"]):
            parts.append("\n".join(lines[a - 1:b]))
    return "\n".join(parts)


def main():
    cfg = json.load(open(sys.argv[1]))
    as_of = datetime.strptime(cfg["as_of"], "%Y-%m-%d").date()
    repo = Repo(cfg["repo"], cfg["as_of"])
    limit = cfg.get("sweep_files", 20)

    pkg = repo.log(cfg["package"])
    pkg_focused_12m = [r for r in pkg if months_between(r[1], as_of) <= 12 and not is_sweep(repo, r[0], r[2], limit)]

    cache, rows = {}, []
    for name, spec in cfg["features"].items():
        commits = feature_commits(repo, spec, cache)
        focused = [c for c in commits if not is_sweep(repo, c[0], c[2], limit)]
        last = focused[0] if focused else None
        idle = months_between(last[1], as_of) if last else 999
        sweeps_since = [c for c in commits if last is None or c[1] > last[1]]
        focused_12m = [c for c in focused if months_between(c[1], as_of) <= 12]
        src = feature_source(repo, spec) or ""
        sub_markers = len(MARKER.findall(src))
        markers = main_markers(src, spec["main"]) if spec.get("main") else []
        usage = usage_commits(repo, cfg, spec, as_of)
        age = months_between(commits[-1][1], as_of) if commits else 0
        if markers:
            label = "deprecated"
        elif not focused and age < 9:
            label = "new"
        elif idle >= 9 and len(pkg_focused_12m) >= 20:
            label = "stable" if usage else "dormant"
        elif idle >= 4:
            label = "quiet"
        else:
            label = "active"
        rows.append(dict(name=name, label=label, idle=idle, last=last, focused_12m=len(focused_12m),
                         sweeps_since=sweeps_since, markers=markers, sub_markers=sub_markers, usage=usage))

    order = {"deprecated": 0, "dormant": 1, "quiet": 2, "stable": 3, "new": 4, "active": 5}
    rows.sort(key=lambda r: (order[r["label"]], -r["idle"]))
    print(f"# feature liveness as of {cfg['as_of']}\n")
    print(f"- repo: `{cfg['repo']}` at `{repo.rev[:9]}`")
    print(f"- package `{', '.join(cfg['package'])}`: {len(pkg_focused_12m)} focused commits in the last 12 months")
    print(f"- sweep = touches more than {limit} files, or a chore/style/build/ci/docs/test commit\n")
    for r in rows:
        last = f"{r['last'][1]} `{r['last'][0][:9]}` {r['last'][2]}" if r["last"] else "never"
        print(f"## {r['name']}: **{r['label']}**")
        print(f"- last focused commit: {last}" + (f" ({r['idle']:.0f} months ago)" if r["last"] else ""))
        print(f"- focused commits in the last 12 months: {r['focused_12m']}")
        if r["sweeps_since"]:
            print(f"- touched since only by {len(r['sweeps_since'])} sweep(s): " +
                  "; ".join(f"{c[1]} {c[2][:60]}" for c in r["sweeps_since"][:3]))
        if r["usage"] is not None:
            print(f"- sample/test-app commits touching its usage in the last 12 months: {r['usage']}")
        if r["markers"]:
            print(f"- deprecation marker on the main declaration: {', '.join(r['markers'])}")
        elif r["sub_markers"]:
            print(f"- {r['sub_markers']} deprecation mention(s) on sub-items (fields/options), not the feature itself")
        print()


if __name__ == "__main__":
    main()
