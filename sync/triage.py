#!/usr/bin/env python3
"""Triage one upstream commit for the Go port.

Usage: triage.py <upstream-repo-dir> <commit-sha> <scope-file>

Prints one JSON object:
  {"sha", "subject", "bucket", "reasons", "files": {...}}

Buckets (first match wins):
  skip-python-only  only touches things the Go port deliberately skips
                    (visualization, pandas, notebook display)
  out-of-slice      only touches reference features the Go port doesn't cover yet
  breaking          subject or body declares a breaking change -> needs a human
  translate         everything else: the agent ports it

The scope file lists, one per line, the reference method names the Go port
covers (e.g. create_evaluation_run). Lines starting with # are comments.
"""
import json
import os
import re
import subprocess
import sys

WATCH = tuple(os.environ.get("TRIAGE_WATCH", "agentplatform/_genai/,tests/unit/agentplatform/").split(","))
PY_ONLY_FILES = re.compile(r"_evals_visualization\.py$|_observability_data_converter\.py$")
PY_ONLY_WORDS = re.compile(r"\b(show\(\)|visuali[sz]|html|dataframe|pandas|notebook|ipython|display)\b", re.I)


def git(repo, *args):
    return subprocess.run(["git", "-C", repo, *args], check=True,
                          capture_output=True, text=True).stdout


def main():
    repo, sha, scope_file = sys.argv[1:4]
    scope = [l.strip() for l in open(scope_file) if l.strip() and not l.startswith("#")]
    subject = git(repo, "log", "-1", "--format=%s", sha).strip()
    body = git(repo, "log", "-1", "--format=%b", sha)
    files = [f for f in git(repo, "show", "--name-only", "--format=", sha).split()
             if f.startswith(WATCH)]
    diff = git(repo, "show", "--format=", sha, "--", *WATCH) if files else ""

    kinds = {"generated": [], "handwritten": [], "types": [], "tests": []}
    for f in files:
        base = f.rsplit("/", 1)[-1]
        if f.startswith("tests/"):
            kinds["tests"].append(f)
        elif "/types/" in f:
            kinds["types"].append(f)
        elif base.startswith("_"):
            kinds["handwritten"].append(f)
        else:
            kinds["generated"].append(f)

    reasons = []
    src = [f for f in files if not f.startswith("tests/")]
    if src and all(PY_ONLY_FILES.search(f) for f in src):
        bucket = "skip-python-only"
        reasons.append("only touches Python-only display code")
    elif PY_ONLY_WORDS.search(subject) and not kinds["types"] and not kinds["generated"]:
        bucket = "skip-python-only"
        reasons.append("subject is about display/pandas and no wire or type change")
    elif "BREAKING" in subject.upper() or "BREAKING CHANGE" in body.upper():
        bucket = "breaking"
        reasons.append("declared breaking change")
    else:
        touched = [m for m in scope if re.search(r"\b%s\b" % re.escape(m), diff)]
        if not touched and not kinds["types"] and not kinds["handwritten"]:
            bucket = "out-of-slice"
            reasons.append("no in-scope method, type or helper touched")
        else:
            bucket = "translate"
            if touched:
                reasons.append("in-scope methods: " + ", ".join(touched))
            if kinds["types"]:
                reasons.append("type changes")
            if kinds["handwritten"]:
                reasons.append("handwritten logic changes")

    print(json.dumps({"sha": sha, "subject": subject, "bucket": bucket,
                      "reasons": reasons, "files": kinds}, indent=1))


if __name__ == "__main__":
    main()
