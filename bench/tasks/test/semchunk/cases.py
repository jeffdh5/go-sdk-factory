import sys
sys.path.insert(0, sys.argv[1])
from rec import Recorder
from corpus import texts
import semchunk

COUNTERS = {"words": lambda s: len(s.split()), "chars": len}
rec = Recorder()
for i, t in enumerate(texts(2, 30)):
    for size in (1, 5, 17, 64):
        for counter in ("words", "chars"):
            for offsets, overlap in ((False, None), (True, None), (True, 0.25), (False, 3)):
                a = {"text": t, "chunk_size": size, "counter": counter, "offsets": offsets, "overlap": overlap}
                rec.call("chunk", a, lambda: semchunk.chunk(t, size, COUNTERS[counter], memoize=False,
                                                            offsets=offsets, overlap=overlap))
rec.write(sys.argv[2] if len(sys.argv) > 2 else None)
