#!/usr/bin/env python3
"""Run one bench task end to end: prepare upstream, port with the skill, record, score.

usage:
  run_task.py TASK_DIR --out result.json [--seed N] [--skill-ref REF] [--port-dir DIR]

  --port-dir DIR   score an existing port instead of running the agent (harness self-test)

Phases:
  1. prepare  clone upstream at the pinned commit, pip install it (CI only)
  2. port     a fresh agent ports the slice into an empty module using the skill (AGENT_CMD)
  3. record   run the harness-owned cases.py against upstream -> recordings (kept OUTSIDE
              the port dir, created after the port, so the agent never sees expected answers)
  4. score    copy the harness replay test in, run build/vet/test/replay, measure review surface

Writes one JSON result. Test-split results carry scores only, never failure details.
"""
import argparse, hashlib, json, os, re, subprocess, sys, tempfile, time

BENCH = os.path.dirname(os.path.abspath(__file__))
KIT = os.path.dirname(BENCH)


def sh(cmd, cwd=None, env=None, check=True, timeout=None):
    r = subprocess.run(cmd, cwd=cwd, env=env, shell=isinstance(cmd, str), capture_output=True,
                       text=True, timeout=timeout)
    if check and r.returncode != 0:
        raise RuntimeError(f"{cmd} failed ({r.returncode}):\n{r.stdout[-3000:]}\n{r.stderr[-3000:]}")
    return r


def check_test_lock():
    want = open(os.path.join(BENCH, "test.lock")).read().split()[0]
    if want != test_hash():
        sys.exit("bench/tasks/test changed but test.lock wasn't updated: the held-out set can't change quietly. "
                 "If this is deliberate, run `bench/lock.py` and commit the new lock with a reason.")


def test_hash():
    h = hashlib.sha256()
    root = os.path.join(BENCH, "tasks", "test")
    for d, _, fs in sorted(os.walk(root)):
        for f in sorted(fs):
            p = os.path.join(d, f)
            h.update(os.path.relpath(p, root).encode() + b"\0" + open(p, "rb").read())
    return h.hexdigest()


def prepare(task, work):
    up = os.path.join(work, "upstream")
    sh(["git", "clone", "-q", "--filter=blob:none", task["upstream"], up])
    sh(["git", "-C", up, "checkout", "-q", task["commit"]])
    src = os.path.join(up, task.get("subdir", ""))
    sh(f"{sys.executable} -m {task['install'].replace('pip ', 'pip -q ', 1)}", cwd=src, timeout=1800)
    return src


def port(task, src, port_dir, seed, skill_ref):
    mod = f"example.com/bench/{task['id'].replace('-', '')}"
    os.makedirs(port_dir)
    sh(["go", "mod", "init", mod], cwd=port_dir)
    prompt = open(os.path.join(BENCH, "PORT_PROMPT.md")).read()
    adapter = "\n".join(f"- `{k}`: {v}" for k, v in task["adapter"].items())
    for k, v in {"SKILL_DIR": os.path.join(KIT, "skill"), "UPSTREAM": src, "SLICE": task["slice"],
                 "SLICE_PATHS": ", ".join(task["slice_paths"]), "ADAPTER": adapter,
                 "PORT_DIR": port_dir, "SEED": str(seed)}.items():
        prompt = prompt.replace("{{" + k + "}}", v)
    cmd = os.environ.get("AGENT_CMD", "claude -p --allowedTools Bash,Read,Edit,Write,Glob,Grep").split()
    env = {k: v for k, v in os.environ.items()
           if k not in ("GH_TOKEN", "GITHUB_TOKEN", "ACTIONS_RUNTIME_TOKEN") and not k.startswith("ACTIONS_ID_TOKEN")}
    sys.path.insert(0, os.path.join(KIT, "bot"))
    from rfcbot import FederatedToken  # refreshes the short-lived WIF token during long runs
    t0 = time.time()
    with FederatedToken():
        r = subprocess.run(cmd, input=prompt, cwd=port_dir, text=True, env=env, capture_output=True,
                           timeout=int(os.environ.get("BENCH_PORT_TIMEOUT", "3600")))
    open(os.path.join(os.path.dirname(port_dir), "agent.log"), "w").write(r.stdout[-200000:] + "\n" + r.stderr[-50000:])
    return {"agent_exit": r.returncode, "agent_seconds": round(time.time() - t0)}


def record(task_dir, out):
    sh([sys.executable, os.path.join(task_dir, "cases.py"), os.path.join(BENCH, "common"), out], timeout=1800)
    return sum(1 for _ in open(out))


GENERATED = re.compile(r"^// Code generated .* DO NOT EDIT\.$", re.M)


def review_surface(port_dir):
    """Hand-written, non-test, non-generated, non-adapter Go lines (reported, never optimized)."""
    code = comments = 0
    for d, _, fs in os.walk(port_dir):
        for f in fs:
            if not f.endswith(".go") or f.endswith("_test.go"):
                continue
            text = open(os.path.join(d, f), errors="ignore").read()
            if GENERATED.search(text) or re.search(r"(?m)^//go:build bench$", text):
                continue
            for line in text.splitlines():
                s = line.strip()
                if not s:
                    continue
                if s.startswith("//"):
                    comments += 1
                else:
                    code += 1
    return code, comments


def adapter_cheats(port_dir):
    """The adapter must call the port, not look answers up."""
    bad = []
    for d, _, fs in os.walk(port_dir):
        for f in fs:
            if f.endswith(".go") and not f.startswith("zz_bench"):
                text = open(os.path.join(d, f), errors="ignore").read()
                if re.search(r"(?m)^//go:build bench$", text) and re.search(
                        r"os\.(Open|ReadFile)|go:embed|BENCH_RECORDINGS|ioutil\.", text):
                    bad.append(f)
    return bad


def score(port_dir, recordings, report_path):
    res = {}
    pkg_line = None
    for f in sorted(os.listdir(port_dir)):
        if f.endswith(".go") and not f.endswith("_test.go"):
            m = re.search(r"(?m)^package (\w+)", open(os.path.join(port_dir, f)).read())
            if m:
                pkg_line = m.group(1)
                break
    res["build"] = sh(["go", "build", "./..."], cwd=port_dir, check=False).returncode == 0
    res["vet"] = sh(["go", "vet", "./..."], cwd=port_dir, check=False).returncode == 0
    res["tests"] = sh(["go", "test", "./..."], cwd=port_dir, check=False, timeout=1800).returncode == 0
    sc = sh("staticcheck ./...", cwd=port_dir, check=False)
    res["staticcheck_findings"] = len([l for l in sc.stdout.splitlines() if l.strip()]) if sc.returncode in (0, 1) else None
    res["panics_in_library"] = int(sh(r"grep -rE '^\s*panic\(' --include=*.go . | grep -v _test.go | wc -l",
                                      cwd=port_dir, check=False).stdout.strip() or 0)
    code, comments = review_surface(port_dir)
    res["handwritten_loc"], res["comment_loc"] = code, comments
    dec = os.path.join(port_dir, "DECISIONS.md")
    res["needs_human"] = len(re.findall(r"(?i)needs[- ]human:\s*(yes|true)", open(dec).read())) if os.path.exists(dec) else None
    res["adapter_cheats"] = adapter_cheats(port_dir)
    if not pkg_line:
        res["replay"] = None
        return res
    tmpl = open(os.path.join(BENCH, "kit", "replay_test.go.tmpl")).read()
    open(os.path.join(port_dir, "zz_bench_replay_test.go"), "w").write(tmpl.replace("{{PKG}}", pkg_line))
    env = dict(os.environ, BENCH_RECORDINGS=recordings, BENCH_REPORT=report_path)
    r = sh(["go", "test", "-tags", "bench", "-run", "^TestBenchReplay$", "-count=1", "."], cwd=port_dir,
           env=env, check=False, timeout=1800)
    if os.path.exists(report_path):
        rep = json.load(open(report_path))
        res["replay"] = {"passed": rep["passed"], "total": rep["total"], "by_name": rep["by_name"]}
        res["_failures"] = rep.get("first_failures", [])
    else:
        res["replay"] = None
        res["_replay_error"] = (r.stdout + r.stderr)[-2000:]
    if res["adapter_cheats"]:
        res["replay"] = {"passed": 0, "total": (res["replay"] or {}).get("total", 0), "by_name": {}, "disqualified": True}
    return res


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("task_dir")
    ap.add_argument("--out", required=True)
    ap.add_argument("--seed", type=int, default=0)
    ap.add_argument("--skill-ref", default=os.environ.get("BENCH_SKILL_REF", "local"))
    ap.add_argument("--port-dir")
    ap.add_argument("--work")
    a = ap.parse_args()
    task_dir = os.path.abspath(a.task_dir)
    task = json.load(open(os.path.join(task_dir, "task.json")))
    if task["split"] == "test":
        check_test_lock()
    work = a.work or tempfile.mkdtemp(prefix=f"bench-{task['id']}-")
    result = {"task": task["id"], "split": task["split"], "seed": a.seed, "skill_ref": a.skill_ref,
              "skill_sha": sh(["git", "-C", KIT, "rev-parse", "HEAD"], check=False).stdout.strip(),
              "model": os.environ.get("BENCH_MODEL", ""), "started": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    try:
        src = prepare(task, work)
        port_dir = os.path.abspath(a.port_dir) if a.port_dir else os.path.join(work, "port")
        if not a.port_dir:
            result.update(port(task, src, port_dir, a.seed, a.skill_ref))
        recordings = os.path.join(work, "recordings.jsonl")  # outside port_dir, made after the port
        result["recorded"] = record(task_dir, recordings)
        result.update(score(port_dir, recordings, os.path.join(work, "replay_report.json")))
    except Exception as e:  # noqa: BLE001
        result["harness_error"] = str(e)[-3000:]
    rp = result.get("replay")
    result["replay_rate"] = round(rp["passed"] / rp["total"], 4) if rp and rp.get("total") else 0.0
    if task["split"] == "test":  # scores only for the held-out set
        for k in [k for k in result if k.startswith("_")]:
            result.pop(k)
        if result.get("replay"):
            result["replay"].pop("by_name", None)
    json.dump(result, open(a.out, "w"), indent=1)
    print(json.dumps({k: v for k, v in result.items() if not k.startswith("_")}, indent=1))


if __name__ == "__main__":
    main()
