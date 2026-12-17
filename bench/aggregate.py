#!/usr/bin/env python3
"""Aggregate bench results: per task mean and spread across seeds, per skill ref.

usage: aggregate.py RESULTS_DIR [--compare REF_A REF_B]

A change counts as an improvement only if the mean gain on a task is larger than the
run-to-run spread (max - min across seeds) of both refs on that task.
"""
import collections, glob, json, os, statistics, sys

METRICS = ["replay_rate", "handwritten_loc", "needs_human", "staticcheck_findings", "panics_in_library"]


def load(d):
    rows = []
    for p in glob.glob(os.path.join(d, "**", "*.json"), recursive=True):
        try:
            r = json.load(open(p))
        except Exception:
            continue
        if "task" in r:
            rows.append(r)
    return rows


def summarize(rows):
    g = collections.defaultdict(list)
    for r in rows:
        g[(r.get("skill_ref"), r["split"], r["task"])].append(r)
    out = {}
    for k, rs in sorted(g.items()):
        s = {"n": len(rs), "green": sum(bool(r.get("build") and r.get("tests")) for r in rs)}
        for m in METRICS:
            vals = [r[m] for r in rs if isinstance(r.get(m), (int, float))]
            if vals:
                s[m] = {"mean": round(statistics.mean(vals), 4), "min": min(vals), "max": max(vals)}
        out[k] = s
    return out


def main():
    rows = load(sys.argv[1])
    summ = summarize(rows)
    lines = []
    for (ref, split, task), s in summ.items():
        rr = s.get("replay_rate", {})
        loc = s.get("handwritten_loc", {})
        lines.append(f"- {ref} · {split} · {task}: replay {rr.get('mean', 0):.1%} "
                     f"(range {rr.get('min', 0):.1%}–{rr.get('max', 0):.1%}, n={s['n']}), green {s['green']}/{s['n']}, "
                     f"hand-written LOC {loc.get('mean', '?')}")
    if "--compare" in sys.argv:
        a, b = sys.argv[sys.argv.index("--compare") + 1:][:2]
        lines.append(f"\ncompare {a} -> {b} (replay_rate; 'real' = gain beyond both spreads):")
        for (ref, split, task), s in summ.items():
            if ref != a or (b, split, task) not in summ:
                continue
            x, y = s.get("replay_rate"), summ[(b, split, task)].get("replay_rate")
            if not x or not y:
                continue
            gain = y["mean"] - x["mean"]
            noise = max(x["max"] - x["min"], y["max"] - y["min"])
            verdict = "real" if abs(gain) > noise else "noise"
            lines.append(f"- {split} · {task}: {gain:+.1%} (spread {noise:.1%}) -> {verdict}")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
