#!/usr/bin/env python3
"""rfcbot: fast-follow a reference SDK, propose changes as RFCs, ship them by lazy consensus.

Runs inside the Go port's repo (usually from a scheduled GitHub Action), with
the go-sdk-factory kit checked out somewhere (RFCBOT_KIT, default: this file's
parent's parent).

    rfcbot.py watch  [--dry-run]   look at new upstream commits, open the next PR
    rfcbot.py sweep  [--dry-run]   move every open bot PR forward
    rfcbot.py plan                 print what watch would do, touch nothing

Every change goes through a pull request:

    sync PR  an upstream commit with no new public surface: the agent ports it
             directly, and the PR merges after a short window
    RFC PR   an upstream commit that adds, removes or renames public surface,
             or declares itself breaking: the agent writes a design doc under
             rfcs/ first. Merging the RFC accepts it, then the bot opens an
             implementation PR

Lazy consensus, for every bot PR:

    - feedback (any human comment or review) -> the agent addresses it, replies,
      and the review window restarts
    - "/rfc approve" or an approving review    -> accepted now
    - "/rfc hold" -> paused until "/rfc resume"
    - window passes with nothing unresolved    -> accepted and merged
    - PRs that remove or rename public API need an explicit approval; silence
      never accepts them. the bot nudges once when the window ends

State lives in each PR body (a hidden JSON block), so the bot is stateless
between runs. Only one bot PR is open at a time, so upstream order holds.

Config: .rfcbot.json in the repo root (see bot/README.md).
"""
import argparse
import datetime as dt
import json
import os
import re
import shlex
import subprocess
import sys
import threading
import urllib.request

KIT = os.environ.get("RFCBOT_KIT") or os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
META_RE = re.compile(r"<!-- rfcbot (\{.*?\}) -->", re.S)
MARK = "<!-- rfcbot -->"
LABEL = "rfcbot"
SHA_RE = re.compile(r"\b[0-9a-f]{40}\b")
CMD_RE = re.compile(r"^\s*/rfc\s+(approve|hold|resume)\b", re.I | re.M)
# only people with write access steer the bot. on a public repo anyone can comment,
# and the agent acts on feedback text, so everyone else is ignored.
TRUSTED = {"OWNER", "MEMBER", "COLLABORATOR"}
# the agent never sees GitHub credentials: it edits files, the bot does all pushing
AGENT_ENV_DROP = {"GH_TOKEN", "GITHUB_TOKEN", "RFCBOT_TOKEN", "ACTIONS_RUNTIME_TOKEN",
                  "ACTIONS_ID_TOKEN_REQUEST_TOKEN", "ACTIONS_ID_TOKEN_REQUEST_URL"}


# ---------------------------------------------------------------- helpers

def sh(*args, cwd=None, check=True, env=None):
    r = subprocess.run(list(args), cwd=cwd, capture_output=True, text=True, env=env)
    if check and r.returncode != 0:
        raise RuntimeError(f"{' '.join(args)} failed ({r.returncode}):\n{r.stdout}\n{r.stderr}")
    return r.stdout


def gh(*args, check=True):
    return sh("gh", *args, check=check)


def now():
    return dt.datetime.now(dt.timezone.utc).replace(microsecond=0)


def iso(t):
    return t.strftime("%Y-%m-%dT%H:%M:%SZ")


def parse_time(s):
    return dt.datetime.strptime(s.replace(".000", ""), "%Y-%m-%dT%H:%M:%SZ").replace(tzinfo=dt.timezone.utc)


def parse_meta(body):
    m = META_RE.search(body or "")
    return json.loads(m.group(1)) if m else None


def render_meta(meta):
    return f"<!-- rfcbot {json.dumps(meta, sort_keys=True)} -->"


def with_meta(body, meta):
    if META_RE.search(body or ""):
        return META_RE.sub(lambda _: render_meta(meta), body)
    return f"{body}\n\n{render_meta(meta)}"


def load_cfg(repo):
    cfg = {
        "upstream": None,
        "upstream_branch": "main",
        "watch_paths": [],
        "public_files": [],
        "scope_file": ".rfcbot/scope.txt",
        "rfc_window_hours": 72,
        "sync_window_hours": 24,
        "impl_window_hours": 24,
        "rfc_dir": "rfcs",
        "go_test": ["go", "test", "./..."],
    }
    cfg.update(json.load(open(os.path.join(repo, ".rfcbot.json"))))
    return cfg


def _fetch_github_oidc(path):
    """Write a fresh GitHub OIDC token (audience: Anthropic API) to path.
    GitHub tokens expire after ~5 minutes; the request URL works for the whole job."""
    url = os.environ["ACTIONS_ID_TOKEN_REQUEST_URL"] + "&audience=https://api.anthropic.com"
    req = urllib.request.Request(url, headers={"Authorization": "Bearer " + os.environ["ACTIONS_ID_TOKEN_REQUEST_TOKEN"]})
    token = json.load(urllib.request.urlopen(req, timeout=30))["value"]
    tmp = path + ".tmp"
    with open(os.open(tmp, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600), "w") as f:
        f.write(token)
    os.replace(tmp, path)


class FederatedToken:
    """Keeps ANTHROPIC_IDENTITY_TOKEN_FILE fresh while the agent runs (workload identity
    federation: no API key exists). The agent can read the short-lived JWT, but it never
    gets the GitHub request token that mints new ones."""

    def __init__(self):
        self.path = os.environ.get("ANTHROPIC_IDENTITY_TOKEN_FILE")
        self.on = bool(self.path and os.environ.get("ACTIONS_ID_TOKEN_REQUEST_URL"))
        self.stop = threading.Event()

    def __enter__(self):
        if self.on:
            _fetch_github_oidc(self.path)
            threading.Thread(target=self._loop, daemon=True).start()
        return self

    def _loop(self):
        while not self.stop.wait(180):
            try:
                _fetch_github_oidc(self.path)
            except Exception as e:  # keep going; the SDK retries with the last good file
                print(f"warning: OIDC refresh failed: {e}", file=sys.stderr)

    def __exit__(self, *exc):
        self.stop.set()


def run_agent(prompt, cwd, dry_run):
    cmd = shlex.split(os.environ.get("AGENT_CMD") or
                      "claude -p --allowedTools Bash,Read,Edit,Write,Glob,Grep")
    if dry_run:
        print(f"[dry-run] would run agent: {cmd[0]} … ({len(prompt)} chars of prompt)")
        return
    env = {k: v for k, v in os.environ.items() if k not in AGENT_ENV_DROP}
    with FederatedToken():
        # prompt goes on stdin: variadic flags like --allowedTools would
        # otherwise swallow a trailing positional prompt
        r = subprocess.run(cmd, input=prompt, cwd=cwd, text=True, env=env)
    if r.returncode != 0:
        raise RuntimeError(f"agent exited {r.returncode}")


PHASE = "v0"


def phase(repo):
    """'v0' before the human-gated v1.0.0, else 'v1+'. Decides the removal policy."""
    r = subprocess.run(["git", "-C", repo, "describe", "--tags", "--abbrev=0", "--match", "v[0-9]*"],
                       capture_output=True, text=True)
    tag = r.stdout.strip()
    return "v1+" if tag and not tag.startswith("v0.") else "v0"


def prompt(name, **kw):
    text = open(os.path.join(KIT, "bot", "prompts", name)).read()
    text += "\n\n" + open(os.path.join(KIT, "bot", "prompts", "POLICY.md")).read().replace("{{PHASE}}", PHASE)
    for k, v in kw.items():
        text = text.replace("{{" + k + "}}", str(v))
    return text


# ---------------------------------------------------------------- upstream + classification

def upstream_dir(cfg, repo):
    d = os.path.join(repo, ".rfcbot", "upstream")
    if not os.path.exists(os.path.join(d, ".git")):
        sh("git", "clone", "-q", "--filter=blob:none", "--no-checkout", cfg["upstream"], d)
    else:
        sh("git", "-C", d, "fetch", "-q", "origin", cfg["upstream_branch"])
    return d


def checkout_upstream(up, rev, dry_run):
    """Materialize the reference files for the agent (blobs are fetched lazily)."""
    if not dry_run:
        sh("git", "-C", up, "checkout", "-q", "--detach", rev)


def upstream_pointer(repo):
    m = SHA_RE.search(open(os.path.join(repo, "UPSTREAM.md")).read())
    if not m:
        raise RuntimeError("UPSTREAM.md has no 40-char commit hash")
    return m.group(0)


def pending(up, base, cfg):
    tip = f"origin/{cfg['upstream_branch']}"
    out = sh("git", "-C", up, "log", "--reverse", "--format=%H", f"{base}..{tip}", "--", *cfg["watch_paths"])
    return out.split()


def triage(up, sha, cfg, repo):
    env = dict(os.environ, TRIAGE_WATCH=",".join(cfg["watch_paths"]))
    out = sh(sys.executable, os.path.join(KIT, "sync", "triage.py"), up, sha,
             os.path.join(repo, cfg["scope_file"]), env=env)
    return json.loads(out)


PUBLIC_DEF = re.compile(r"^([+-])\s*(?:async\s+)?def ([a-z][A-Za-z0-9_]*)\(", re.M)
PUBLIC_CLASS = re.compile(r"^([+-])class ([A-Z][A-Za-z0-9_]*)\b", re.M)


def surface_change(diff_text):
    """Public defs/classes added and removed by a diff (names, not line counts)."""
    added, removed = set(), set()
    for pat in (PUBLIC_DEF, PUBLIC_CLASS):
        for sign, name in pat.findall(diff_text):
            (added if sign == "+" else removed).add(name)
    return sorted(added - removed), sorted(removed - added)


def classify(tri, diff_text):
    """-> (kind, explicit, reasons). kind: skip | sync | rfc."""
    bucket = tri["bucket"]
    if bucket in ("skip-python-only", "out-of-slice"):
        return "skip", False, [bucket] + tri.get("reasons", [])
    added, removed = surface_change(diff_text)
    reasons = list(tri.get("reasons", []))
    # removals/renames are an RFC (design matters), merged on silence like any RFC.
    # v0: the Go side removes too, and the PR is titled BREAKING. v1+: the Go side only
    # deprecates; removing is a human's call in the deprecation review (POLICY.md).
    if bucket == "breaking":
        return "rfc", False, reasons + ["upstream declares a breaking change (follow the removal policy for this phase)"]
    if removed:
        return "rfc", False, reasons + ["upstream removes or renames: " + ", ".join(removed) + " (follow the removal policy for this phase)"]
    if added:
        return "rfc", False, reasons + ["adds public surface: " + ", ".join(added)]
    return "sync", False, reasons


def plan_next(cfg, repo, up, declined):
    """The next chunk: leading skips + the first actionable commit."""
    base = upstream_pointer(repo)
    skips, chunk = [], None
    for sha in pending(up, base, cfg):
        subject = sh("git", "-C", up, "log", "-1", "--format=%s", sha).strip()
        if sha in declined:
            skips.append({"sha": sha, "subject": subject, "why": "RFC declined by a human"})
            continue
        tri = triage(up, sha, cfg, repo)
        diff = sh("git", "-C", up, "show", "--format=", sha, "--", *cfg["public_files"]) if cfg["public_files"] else ""
        kind, explicit, reasons = classify(tri, diff)
        if kind == "skip":
            skips.append({"sha": sha, "subject": subject, "why": "; ".join(reasons)})
            continue
        chunk = {"kind": kind, "sha": sha, "subject": subject, "explicit": explicit,
                 "reasons": reasons, "triage": tri}
        break
    return skips, chunk


# ---------------------------------------------------------------- GitHub state

def bot_prs(state="open"):
    out = gh("pr", "list", "--state", state, "--label", LABEL, "--limit", "100",
             "--json", "number,title,body,labels,headRefName,state,mergedAt,closedAt")
    return json.loads(out)


def declined_shas():
    """Commits whose RFC a human closed without merging: the bot skips them."""
    shas = set()
    for pr in bot_prs("closed"):
        meta = parse_meta(pr["body"])
        if meta and meta.get("kind") == "rfc" and not pr.get("mergedAt"):
            shas.update(meta.get("upstream", []))
    return shas


def pr_detail(number):
    return json.loads(gh("pr", "view", str(number), "--json",
                         "number,title,body,labels,reviews,comments,headRefName,author,statusCheckRollup,url"))


def is_bot_text(body):
    return MARK in (body or "") or META_RE.search(body or "") is not None


def events(pr):
    """Human comments and reviews, oldest first: (time, kind, author, body, state)."""
    ev = []
    for c in pr.get("comments", []):
        if c.get("authorAssociation") in TRUSTED and not is_bot_text(c.get("body")):
            ev.append((parse_time(c["createdAt"]), "comment", c["author"]["login"], c.get("body", ""), None))
    for r in pr.get("reviews", []):
        if r.get("submittedAt") and r.get("authorAssociation") in TRUSTED and not is_bot_text(r.get("body")):
            ev.append((parse_time(r["submittedAt"]), "review", r["author"]["login"], r.get("body", ""), r.get("state")))
    return sorted(ev, key=lambda e: e[0])


def checks_failed(pr):
    for c in pr.get("statusCheckRollup") or []:
        if (c.get("conclusion") or c.get("state") or "").upper() in ("FAILURE", "ERROR", "CANCELLED", "TIMED_OUT"):
            return True
    return False


def decide(meta, pr, t):
    """Pure decision for one bot PR. Returns (action, detail).

    actions: hold | accept | address | wait | nudge | blocked
    """
    start = parse_time(meta["window_start"])
    last_bot = parse_time(meta.get("last_bot_update", meta["window_start"]))
    ev = events(pr)

    held = any(l["name"] == "rfcbot:hold" for l in pr.get("labels", []))
    for e in ev:
        m = CMD_RE.search(e[3] or "")
        if m:
            held = {"hold": True, "resume": False}.get(m.group(1).lower(), held)
    if held:
        return "hold", "paused by /rfc hold"

    approved = any(
        (e[1] == "review" and e[4] == "APPROVED") or
        (CMD_RE.search(e[3] or "") and CMD_RE.search(e[3]).group(1).lower() == "approve")
        for e in ev if e[0] >= start)
    changes_after = [e for e in ev if e[0] > last_bot and not CMD_RE.search(e[3] or "")
                     and (e[3].strip() or e[4] == "CHANGES_REQUESTED")]

    if changes_after:
        return "address", changes_after
    if checks_failed(pr):
        return "blocked", "checks failing"
    if approved:
        return "accept", "approved by a human"
    deadline = start + dt.timedelta(hours=meta["window_hours"])
    if t < deadline:
        return "wait", f"window open until {iso(deadline)}"
    if needs_explicit(meta, pr):
        return ("wait", "needs explicit approval (already nudged)") if meta.get("nudged") else ("nudge", "needs explicit approval")
    return "accept", f"no unresolved feedback by {iso(deadline)}"


def needs_explicit(meta, pr):
    """From v1 on the bot may deprecate but never break: if CI measured a breaking change
    (apidiff labels semver:major), silence never merges it. In v0 breaking changes are
    fine (labeled `breaking`, titled BREAKING) and merge like anything else."""
    return bool(meta.get("explicit")) or any(
        l["name"] == "semver:major" for l in pr.get("labels", []))


# ---------------------------------------------------------------- actions

def git(repo, *args, check=True):
    return sh("git", "-C", repo, *args, check=check)


def go_checks(repo, cfg, dry_run):
    if dry_run:
        return
    sh("go", "build", "./...", cwd=repo)
    sh("go", "vet", "./...", cwd=repo)
    sh(*cfg["go_test"], cwd=repo)


def deadline_line(meta):
    if meta.get("explicit"):
        return "needs an explicit `/rfc approve` or approving review"
    deadline = parse_time(meta["window_start"]) + dt.timedelta(hours=meta["window_hours"])
    return f"accepted automatically if nothing is unresolved by **{iso(deadline)}**"


def window_text(meta):
    deadline = parse_time(meta["window_start"]) + dt.timedelta(hours=meta["window_hours"])
    lines = [
        "---",
        "**how this PR gets decided (lazy consensus)**",
        f"- comment with any feedback and the agent will address it and restart the window",
        f"- `/rfc approve` (or an approving review) accepts it now, `/rfc hold` pauses it, `/rfc resume` unpauses",
    ]
    if meta.get("explicit"):
        lines.append("- this changes or removes public API, so it needs an explicit approval. silence won't merge it")
    else:
        lines.append(f"- if there's no unresolved feedback by **{iso(deadline)}**, it's accepted and merged automatically")
    lines.append("- this repo is maintained by an AI agent with human design review. see the README")
    return "\n".join(lines)


def record_skips(repo, skips):
    if not skips:
        return
    with open(os.path.join(repo, "SKIPPED.md"), "a") as f:
        for s in skips:
            f.write(f"\n- `{s['sha'][:9]}` {s['subject']}: {s['why']}")


def set_pointer(repo, sha):
    p = os.path.join(repo, "UPSTREAM.md")
    text = open(p).read()
    open(p, "w").write(SHA_RE.sub(sha, text, count=1))


def next_rfc_number(repo, cfg):
    d = os.path.join(repo, cfg["rfc_dir"])
    nums = [int(m.group(1)) for f in (os.listdir(d) if os.path.isdir(d) else [])
            for m in [re.match(r"(\d{4})-", f)] if m]
    return max(nums, default=0) + 1


def slug(s):
    return re.sub(r"[^a-z0-9]+", "-", s.lower()).strip("-")[:48]


def push(repo, branch, force=False):
    """Push with the bot's token. The checkout itself holds no credentials, so the
    agent (which runs in the same checkout) can't push."""
    slug_ = os.environ.get("GITHUB_REPOSITORY")
    token = os.environ.get("GH_TOKEN")
    target = f"https://x-access-token:{token}@github.com/{slug_}.git" if slug_ and token else "origin"
    git(repo, "push", *(["-f"] if force else []), target, f"HEAD:refs/heads/{branch}")
    kick_ci(branch)


def kick_release():
    """Merges by the Actions token don't trigger the release workflow on main, so
    dispatch it. It measures the bump with apidiff and tags patch/minor only.
    Set RFCBOT_RELEASE_WORKFLOW="" to skip."""
    wf = os.environ.get("RFCBOT_RELEASE_WORKFLOW", "release.yml")
    if not wf or not os.environ.get("GITHUB_REPOSITORY"):
        return
    r = subprocess.run(["gh", "workflow", "run", wf, "--ref", "main"], capture_output=True, text=True)
    print(f"dispatched {wf}" if r.returncode == 0 else f"warning: could not dispatch {wf} ({r.stderr.strip()})")


def kick_ci(branch):
    """Pushes made with the built-in Actions token don't trigger other workflows,
    but workflow_dispatch does. So dispatch CI on the branch; its checks land on
    the branch head and show up on the PR. Set RFCBOT_CI_WORKFLOW="" to skip."""
    wf = os.environ.get("RFCBOT_CI_WORKFLOW", "ci.yml")
    if not wf or not os.environ.get("GITHUB_REPOSITORY"):
        return
    r = subprocess.run(["gh", "workflow", "run", wf, "--ref", branch], capture_output=True, text=True)
    print(f"dispatched {wf} on {branch}" if r.returncode == 0
          else f"warning: could not dispatch {wf} ({r.stderr.strip()})")


def agent_says_breaking(repo):
    """The agent marks advertised-behavior breaks (which apidiff can't see) with a
    '## Breaking changes' section in SYNC_NOTES.md or the RFC it wrote."""
    paths = [os.path.join(repo, "SYNC_NOTES.md")]
    rfcs = os.path.join(repo, "rfcs")
    if os.path.isdir(rfcs):
        paths += [os.path.join(rfcs, f) for f in os.listdir(rfcs) if f.endswith(".md") and f != "README.md"]
    changed = set(sh("git", "-C", repo, "diff", "--name-only", "HEAD~1", "HEAD", check=False).split())
    for p in paths:
        rel = os.path.relpath(p, repo)
        if rel in changed and os.path.exists(p) and re.search(r"(?mi)^#+\s*breaking changes\s*$", open(p).read()):
            return True
    return False


CC_RE = re.compile(r"^(\w+)(\([^)]*\))?(!)?:\s*")
CC_TYPES = {"feat", "fix", "refactor", "perf", "docs", "test", "build", "ci", "chore", "revert", "rfc"}


def bang(title):
    """Mark a conventional-commit title breaking: `feat: x` -> `feat!: x`."""
    m = CC_RE.match(title)
    if not m:
        return "chore!: " + title
    if m.group(3):
        return title
    return title[:m.end(2) if m.group(2) else m.end(1)] + "!" + title[m.end(2) if m.group(2) else m.end(1):]


def agent_change_type(repo):
    """`change-type: <type>` line the agent writes atop SYNC_NOTES.md / its RFC, if any."""
    for p in [os.path.join(repo, "SYNC_NOTES.md")] + sorted(
            os.path.join(repo, "rfcs", f) for f in (os.listdir(os.path.join(repo, "rfcs"))
                                                    if os.path.isdir(os.path.join(repo, "rfcs")) else [])):
        if os.path.exists(p):
            m = re.search(r"(?mi)^change-type:\s*(\w+)", open(p).read())
            if m and m.group(1).lower() in CC_TYPES:
                return m.group(1).lower()
    return None


def cc_title(repo, subject, default_type, suffix=""):
    """Conventional-commit PR title. Type: the agent's call, else upstream's own prefix,
    else the default. Upstream's prefix is stripped from the subject."""
    m = CC_RE.match(subject)
    up_type = m.group(1).lower() if m and m.group(1).lower() in CC_TYPES else None
    rest = subject[m.end():] if m else subject
    typ = agent_change_type(repo) or up_type or default_type
    return f"{typ}: {rest}{suffix}"


def open_pr(repo, branch, title, body, labels, dry_run):
    if agent_says_breaking(repo):
        title = bang(title)
        labels = list(labels) + ["breaking"]
    if dry_run:
        print(f"[dry-run] would open PR {title!r} from {branch} with labels {labels}")
        print(body)
        return
    push(repo, branch, force=True)
    for l in labels:
        gh("label", "create", l, "--force", "--color", "5319e7", check=False)
    args = ["pr", "create", "--head", branch, "--title", title, "--body", body]
    for l in labels:
        args += ["--label", l]
    print(gh(*args))


def start_branch(repo, branch, dry_run):
    if dry_run:
        return
    git(repo, "fetch", "-q", "origin", "main")
    git(repo, "checkout", "-q", "-B", branch, "origin/main")


def commit_all(repo, msg, dry_run):
    if dry_run:
        return
    # keep bot scratch + the kit checkout out of commits without pathspec
    # excludes (git errors on excludes that name ignored paths)
    excl = os.path.join(repo, ".git", "info", "exclude")
    os.makedirs(os.path.dirname(excl), exist_ok=True)
    want = {".rfcbot/upstream/", ".rfcbot/work/"}
    kit = os.path.relpath(os.path.abspath(KIT), os.path.abspath(repo))
    if not kit.startswith(".."):
        want.add(kit.rstrip("/") + "/")
    have = set(open(excl).read().split()) if os.path.exists(excl) else set()
    if want - have:
        with open(excl, "a") as f:
            f.write("\n" + "\n".join(sorted(want - have)) + "\n")
    git(repo, "add", "-A")
    if git(repo, "status", "--porcelain", check=False).strip():
        git(repo, "commit", "-q", "-m", msg)


def write_work(repo, name, text):
    d = os.path.join(repo, ".rfcbot", "work")
    os.makedirs(d, exist_ok=True)
    p = os.path.join(d, name)
    open(p, "w").write(text)
    return p


def cmd_watch(args, cfg, repo):
    if bot_prs("open"):
        print("a bot PR is already open; waiting for it (one at a time keeps upstream order)")
        return
    up = upstream_dir(cfg, repo)
    skips, chunk = plan_next(cfg, repo, up, declined_shas())
    if not skips and not chunk:
        print("up to date with upstream")
        return
    t = now()
    if chunk is None:
        last = skips[-1]["sha"]
        branch = f"rfcbot/skip-{last[:9]}"
        start_branch(repo, branch, args.dry_run)
        record_skips(repo, skips)
        set_pointer(repo, last)
        commit_all(repo, f"sync: skip {len(skips)} upstream commit(s), nothing to port (upstream {last[:9]})", args.dry_run)
        meta = {"kind": "sync", "upstream": [s["sha"] for s in skips], "window_start": iso(t),
                "last_bot_update": iso(t), "window_hours": cfg["sync_window_hours"], "explicit": False, "round": 1}
        body = "upstream commits with nothing to port. this only moves `UPSTREAM.md` and logs them in `SKIPPED.md`:\n\n" + \
            "\n".join(f"- `{s['sha'][:9]}` {s['subject']} ({s['why']})" for s in skips)
        open_pr(repo, branch, f"chore: skip {len(skips)} upstream commit(s)", with_meta(body + "\n\n" + window_text(meta), meta),
                [LABEL, "rfcbot:sync"], args.dry_run)
        return

    sha, short = chunk["sha"], chunk["sha"][:9]
    diff = sh("git", "-C", up, "show", sha, "--", *cfg["watch_paths"])
    diff_file = write_work(repo, f"upstream-{short}.diff", diff)
    tri_file = write_work(repo, f"triage-{short}.json", json.dumps(chunk["triage"], indent=1))
    skipped_lines = "\n".join(f"- `{s['sha'][:9]}` {s['subject']} ({s['why']})" for s in skips) or "- none"

    if chunk["kind"] == "sync":
        branch = f"rfcbot/sync-{short}"
        start_branch(repo, branch, args.dry_run)
        record_skips(repo, skips)
        checkout_upstream(up, sha, args.dry_run)
        run_agent(prompt("IMPLEMENT_PROMPT.md", SKILL_DIR=os.path.join(KIT, "skill"), GO_DIR=repo,
                         DIFF_FILE=diff_file, TRIAGE_JSON=tri_file, REF_DIR=up, SHA=sha, RFC_FILE="(none: no new public surface)"),
                  repo, args.dry_run)
        go_checks(repo, cfg, args.dry_run)
        commit_all(repo, f"sync: {chunk['subject']} (upstream {short})", args.dry_run)
        notes = _read(repo, "SYNC_NOTES.md", "see diff")
        meta = {"kind": "sync", "upstream": [s["sha"] for s in skips] + [sha], "window_start": iso(t),
                "last_bot_update": iso(t), "window_hours": cfg["sync_window_hours"], "explicit": False, "round": 1}
        body = (f"ports upstream `{short}`: {chunk['subject']}\n\nwhy no RFC: no public surface added or removed "
                f"({'; '.join(chunk['reasons']) or 'wire/behavior change only'}).\n\n"
                f"also skipped (nothing to port):\n{skipped_lines}\n\n### sync notes\n{notes}\n\n{window_text(meta)}")
        open_pr(repo, branch, cc_title(repo, chunk['subject'], "chore", f" (upstream {short})"), with_meta(body, meta), [LABEL, "rfcbot:sync"], args.dry_run)
        return

    # rfc
    n = next_rfc_number(repo, cfg)
    rfc_path = os.path.join(cfg["rfc_dir"], f"{n:04d}-{slug(chunk['subject'])}.md")
    branch = f"rfcbot/rfc-{short}"
    start_branch(repo, branch, args.dry_run)
    checkout_upstream(up, sha, args.dry_run)
    run_agent(prompt("RFC_PROMPT.md", SKILL_DIR=os.path.join(KIT, "skill"), GO_DIR=repo, DIFF_FILE=diff_file,
                     TRIAGE_JSON=tri_file, REF_DIR=up, SHA=sha, RFC_FILE=os.path.join(repo, rfc_path),
                     TEMPLATE=os.path.join(KIT, "bot", "RFC_TEMPLATE.md"), NUMBER=f"{n:04d}",
                     REASONS="; ".join(chunk["reasons"])), repo, args.dry_run)
    commit_all(repo, f"rfc {n:04d}: {chunk['subject']} (upstream {short})", args.dry_run)
    summary = _section(_read(repo, rfc_path, ""), "Summary") or chunk["subject"]
    meta = {"kind": "rfc", "upstream": [s["sha"] for s in skips] + [sha], "skips": skips, "rfc": rfc_path,
            "window_start": iso(t), "last_bot_update": iso(t), "window_hours": cfg["rfc_window_hours"],
            "explicit": chunk["explicit"], "round": 1}
    body = (f"**RFC {n:04d}** for upstream `{short}`: {chunk['subject']}\n\n"
            f"why an RFC: {'; '.join(chunk['reasons'])}\n\n### summary\n{summary}\n\n"
            f"full design doc: `{rfc_path}` (in this PR). merging this PR accepts the design; the bot then opens the implementation PR.\n\n"
            f"{window_text(meta)}")
    open_pr(repo, branch, f"rfc: RFC {n:04d}, {CC_RE.sub('', chunk['subject'])}", with_meta(body, meta), [LABEL, "rfc"], args.dry_run)


def _read(repo, rel, default):
    p = os.path.join(repo, rel)
    return open(p).read().strip() if os.path.exists(p) else default


def _section(md, name):
    m = re.search(rf"^##\s+{name}\s*\n(.*?)(?=^##\s|\Z)", md, re.S | re.M)
    return m.group(1).strip() if m else ""


def comment(number, text, dry_run):
    if dry_run:
        print(f"[dry-run] would comment on #{number}:\n{text}")
        return
    gh("pr", "comment", str(number), "--body", f"{text}\n\n{MARK}")


def update_body(number, body, meta, dry_run):
    if dry_run:
        print(f"[dry-run] would update #{number} meta: {meta}")
        return
    gh("pr", "edit", str(number), "--body", with_meta(body, meta))


def merge(number, dry_run):
    if dry_run:
        print(f"[dry-run] would squash-merge #{number}")
        return
    gh("pr", "merge", str(number), "--squash", "--delete-branch")
    kick_release()


def address_feedback(pr, meta, feedback, cfg, repo, dry_run):
    branch = pr["headRefName"]
    if not dry_run:
        git(repo, "fetch", "-q", "origin", branch)
        git(repo, "checkout", "-q", "-B", branch, f"origin/{branch}")
    fb = "\n\n".join(f"**{e[2]}** ({e[1]}{', ' + e[4] if e[4] else ''}, {iso(e[0])}):\n{e[3]}" for e in feedback)
    fb_file = write_work(repo, f"feedback-{pr['number']}.md", fb)
    reply_file = os.path.join(repo, ".rfcbot", "work", f"reply-{pr['number']}.md")
    run_agent(prompt("FEEDBACK_PROMPT.md", SKILL_DIR=os.path.join(KIT, "skill"), GO_DIR=repo, KIND=meta["kind"],
                     RFC_FILE=os.path.join(repo, meta.get("rfc", "")) if meta.get("rfc") else "(none)",
                     FEEDBACK_FILE=fb_file, REPLY_FILE=reply_file), repo, dry_run)
    if meta["kind"] != "rfc":
        go_checks(repo, cfg, dry_run)
    commit_all(repo, f"address review feedback (round {meta['round']})", dry_run)
    if not dry_run:
        push(repo, branch)
    reply = open(reply_file).read().strip() if os.path.exists(reply_file) else "updated per feedback, see the new commit."
    t = now()
    meta.update(window_start=iso(t), last_bot_update=iso(t), round=meta["round"] + 1, nudged=False)
    comment(pr["number"], f"{reply}\n\nreview window restarted: {deadline_line(meta)}", dry_run)
    update_body(pr["number"], pr["body"], meta, dry_run)


def implement_rfc(meta, rfc_pr, cfg, repo, dry_run):
    sha = meta["upstream"][-1]
    short = sha[:9]
    up = upstream_dir(cfg, repo)
    branch = f"rfcbot/impl-{short}"
    start_branch(repo, branch, dry_run)
    record_skips(repo, meta.get("skips", []))
    diff_file = write_work(repo, f"upstream-{short}.diff", sh("git", "-C", up, "show", sha, "--", *cfg["watch_paths"]))
    tri_file = write_work(repo, f"triage-{short}.json", json.dumps(triage(up, sha, cfg, repo), indent=1))
    checkout_upstream(up, sha, dry_run)
    run_agent(prompt("IMPLEMENT_PROMPT.md", SKILL_DIR=os.path.join(KIT, "skill"), GO_DIR=repo, DIFF_FILE=diff_file,
                     TRIAGE_JSON=tri_file, REF_DIR=up, SHA=sha, RFC_FILE=os.path.join(repo, meta["rfc"])), repo, dry_run)
    go_checks(repo, cfg, dry_run)
    commit_all(repo, f"implement {os.path.basename(meta['rfc'])} (upstream {short})", dry_run)
    t = now()
    m2 = {"kind": "impl", "upstream": meta["upstream"], "rfc": meta["rfc"], "rfc_pr": rfc_pr,
          "window_start": iso(t), "last_bot_update": iso(t), "window_hours": cfg["impl_window_hours"],
          "explicit": False, "round": 1}
    notes = _read(repo, "SYNC_NOTES.md", "see diff")
    body = (f"implements `{meta['rfc']}` (accepted in #{rfc_pr}) for upstream `{short}`.\n\n"
            f"if the code doesn't match the accepted design, say so here.\n\n### sync notes\n{notes}\n\n{window_text(m2)}")
    open_pr(repo, branch, cc_title(repo, f"implement {os.path.basename(meta['rfc'])[:-3]}", "feat"), with_meta(body, m2),
            [LABEL, "rfcbot:impl"], dry_run)


def cmd_sweep(args, cfg, repo):
    t = now()
    for p in bot_prs("open"):
        pr = pr_detail(p["number"])
        meta = parse_meta(pr["body"])
        if not meta:
            continue
        action, detail = decide(meta, pr, t)
        print(f"#{pr['number']} {meta['kind']}: {action} ({detail if isinstance(detail, str) else f'{len(detail)} new item(s)'})")
        if action == "address":
            address_feedback(pr, meta, detail, cfg, repo, args.dry_run)
        elif action == "nudge":
            comment(pr["number"], "the review window is over, but this changes or removes public API, so it needs an "
                                  "explicit `/rfc approve` (or an approving review) before it goes in.", args.dry_run)
            meta["nudged"] = True
            update_body(pr["number"], pr["body"], meta, args.dry_run)
        elif action == "accept":
            how = "accepted: " + detail
            if meta["kind"] == "rfc":
                comment(pr["number"], f"{how}. the reasoning is in `{meta['rfc']}`. merging the RFC and opening the implementation PR.", args.dry_run)
                merge(pr["number"], args.dry_run)
                implement_rfc(meta, pr["number"], cfg, repo, args.dry_run)
            else:
                comment(pr["number"], f"{how}. merging.", args.dry_run)
                merge(pr["number"], args.dry_run)


def cmd_plan(args, cfg, repo):
    up = upstream_dir(cfg, repo)
    skips, chunk = plan_next(cfg, repo, up, set())
    print(json.dumps({"pointer": upstream_pointer(repo), "skips": skips, "next": chunk}, indent=1, default=str))


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("command", choices=["watch", "sweep", "plan"])
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--repo", default=".")
    args = ap.parse_args()
    repo = os.path.abspath(args.repo)
    global PHASE
    PHASE = phase(repo)
    cfg = load_cfg(repo)
    {"watch": cmd_watch, "sweep": cmd_sweep, "plan": cmd_plan}[args.command](args, cfg, repo)


if __name__ == "__main__":
    main()
