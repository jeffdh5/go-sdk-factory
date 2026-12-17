"""Shared recording helpers for bench cases.py files (harness-owned: the porting
agent never sees recordings). Each record: {"name", "args", "result"} or {"name", "args", "error"}."""
import dataclasses, enum, json, math, sys


def to_json(v):
    """Python value -> plain JSON (dataclasses/objects become dicts of public fields)."""
    if v is None or isinstance(v, (bool, str)):
        return v
    if isinstance(v, enum.Enum):
        return to_json(v.value)
    if isinstance(v, int):
        return int(v)
    if isinstance(v, float):
        if math.isnan(v):
            return "NaN"
        if math.isinf(v):
            return "Infinity" if v > 0 else "-Infinity"
        return v
    if isinstance(v, dict):
        return {str(k): to_json(x) for k, x in v.items()}
    if isinstance(v, (list, tuple)):
        return [to_json(x) for x in v]
    if dataclasses.is_dataclass(v):
        return {f.name: to_json(getattr(v, f.name)) for f in dataclasses.fields(v) if not f.name.startswith("_")}
    if hasattr(v, "__dict__"):
        return {k: to_json(x) for k, x in vars(v).items() if not k.startswith("_")}
    raise TypeError(f"can't record {type(v).__name__}")


class Recorder:
    def __init__(self):
        self.recs = []

    def call(self, name, args, fn):
        """Run fn() and record its result or exception against args (a JSON dict)."""
        try:
            res = fn()
        except Exception as e:  # noqa: BLE001
            self.recs.append({"name": name, "args": args, "error": type(e).__name__})
            return
        try:
            self.recs.append({"name": name, "args": args, "result": to_json(res)})
        except TypeError:
            pass

    def write(self, path=None):
        out = open(path, "w") if path else sys.stdout
        for r in self.recs:
            out.write(json.dumps(r, ensure_ascii=False) + "\n")
        if path:
            out.close()
        print(f"recorded {len(self.recs)} calls", file=sys.stderr)
