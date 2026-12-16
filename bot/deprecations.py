#!/usr/bin/env python3
"""Deprecation review: turn DEPRECATIONS.md into one GitHub issue a human works through.

The bot deprecates; only a human removes (or undeprecates). This keeps a single open issue,
"Deprecation review", listing every live deprecation with its age, replacement, what it
affects, and how many public modules depend on this module (deps.dev), so you know the blast
radius before removing anything.

usage: deprecations.py [--dry-run] [repo dir]     (needs gh + GH_TOKEN in CI)
"""
import json, os, re, subprocess, sys, datetime as dt, urllib.parse, urllib.request

TITLE = "Deprecation review"
LABEL = "deprecation-review"


def parse(path):
    """## Name blocks with '- key: value' lines -> list of dicts."""
    entries, cur = [], None
    for line in open(path):
        if line.startswith("## "):
            cur = {"name": line[3:].strip()}
            entries.append(cur)
        elif cur is not None:
            m = re.match(r"^- (\w[\w ]*):\s*(.*)$", line.strip())
            if m:
                cur[m.group(1).strip().lower()] = m.group(2).strip()
    return entries


def git_date(repo, version):
    try:
        out = subprocess.run(["git", "-C", repo, "log", "-1", "--format=%cs", version],
                             capture_output=True, text=True, check=True).stdout.strip()
        return dt.date.fromisoformat(out)
    except Exception:
        return None


def dependents(module, version):
    url = ("https://api.deps.dev/v3alpha/systems/go/packages/"
           f"{urllib.parse.quote(module, safe='')}/versions/{version}:dependents")
    try:
        with urllib.request.urlopen(url, timeout=20) as r:
            d = json.load(r)
        return d.get("dependentCount", 0), d.get("directDependentCount", 0)
    except Exception:
        return None


def body(repo, entries):
    module = subprocess.run(["go", "list", "-m"], cwd=repo, capture_output=True, text=True).stdout.strip()
    latest = subprocess.run(["git", "-C", repo, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*"],
                            capture_output=True, text=True).stdout.strip()
    deps = dependents(module, latest) if module and latest else None
    live = [e for e in entries if e.get("status", "deprecated").startswith("deprecated")]
    today = dt.date.today()
    out = [
        "<!-- rfcbot deprecation review -->",
        "the bot deprecates, a human decides. for each item: **remove it** (your own PR, it's a breaking change) "
        "or **undeprecate it** (delete the `Deprecated:` paragraph and set `status: kept` in DEPRECATIONS.md). "
        "leaving it alone is fine too; it'll show up here again next time.",
        "",
        f"downstream: {deps[0]} public modules depend on `{module}` ({deps[1]} directly), per deps.dev at {latest}"
        if deps else f"downstream: couldn't reach deps.dev for `{module}`; check pkg.go.dev's \"imported by\" before removing",
        "",
    ]
    if not live:
        out.append("nothing deprecated right now 🎉")
    for e in live:
        since = e.get("since", "?")
        d = git_date(repo, since.split()[0]) if since != "?" else None
        age = f"{(today - d).days}d" if d else "?"
        out.append(f"- [ ] **`{e['name']}`**: deprecated since {since} ({age} ago)")
        for k in ("why", "replacement", "affects", "upstream"):
            if e.get(k):
                out.append(f"  - {k}: {e[k]}")
    return "\n".join(out) + "\n"


def main():
    args = [a for a in sys.argv[1:] if not a.startswith("--")]
    dry = "--dry-run" in sys.argv
    repo = os.path.abspath(args[0] if args else ".")
    path = os.path.join(repo, "DEPRECATIONS.md")
    text = body(repo, parse(path) if os.path.exists(path) else [])
    if dry:
        print(text)
        return
    subprocess.run(["gh", "label", "create", LABEL, "--force", "--color", "c5def5"], capture_output=True)
    found = subprocess.run(["gh", "issue", "list", "--label", LABEL, "--state", "open", "--json", "number",
                            "-q", ".[0].number"], capture_output=True, text=True).stdout.strip()
    if found:
        subprocess.run(["gh", "issue", "edit", found, "--body", text], check=True)
        print(f"updated #{found}")
    else:
        subprocess.run(["gh", "issue", "create", "--title", TITLE, "--label", LABEL, "--body", text], check=True)


if __name__ == "__main__":
    main()
