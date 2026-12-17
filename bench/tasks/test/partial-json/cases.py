import json, random, sys
sys.path.insert(0, sys.argv[1])  # bench/common
from rec import Recorder
from corpus import texts
import partial_json_parser as pjp
from partial_json_parser import Allow

DOCS = [
    {"a": 1, "b": [1, 2.5, -3e-2, True, False, None], "c": {"d": "café 😀", "e": ""}},
    [1, [2, [3, {"x": "y"}]], "z"],
    "just a string with \"escapes\" and \\ and \n newline",
    12345.678, -0.0, True, None,
    {"nested": {"deep": {"deeper": [{"k": "v"}, {"k2": [1, 2, 3]}]}}},
]
for t in texts(1, 8):
    DOCS.append({"text": t, "n": len(t)})
SPECIAL = ["NaN", "Infinity", "-Infinity", "[1, NaN", "{\"a\": Infinity", "[-Inf"]
ALLOWS = [int(Allow.ALL), int(Allow.STR | Allow.OBJ | Allow.ARR), int(Allow.ARR | Allow.OBJ),
          int(Allow.STR), int(Allow.NUM), 0, int(Allow.SPECIAL | Allow.COLLECTION)]

rec = Recorder()
r = random.Random(7)
inputs = []
for d in DOCS:
    s = json.dumps(d, ensure_ascii=r.random() < 0.5)
    cuts = sorted({0, 1, len(s)} | {r.randint(0, len(s)) for _ in range(12)})
    inputs += [s[:c] for c in cuts]
inputs += SPECIAL + ["  ", "[,", "{\"a\" 1}", "tru", "nul", "\"\\u12", "[1, 2,", "{\"a\": [\"b"]
for s in inputs:
    for allow in ALLOWS:
        a = {"json_string": s, "allow": allow}
        rec.call("loads", a, lambda: pjp.loads(s, allow))
        rec.call("ensure_json", a, lambda: pjp.ensure_json(s, allow))
        rec.call("fix", a, lambda: list(pjp.fix(s, allow)))
rec.write(sys.argv[2] if len(sys.argv) > 2 else None)
