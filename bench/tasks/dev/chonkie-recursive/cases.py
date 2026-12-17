import sys
sys.path.insert(0, sys.argv[1])
from rec import Recorder
from corpus import texts
from chonkie import RecursiveChunker

rec = Recorder()
for t in texts(4, 30):
    for size in (8, 32, 128, 512, 0):
        for mn in (1, 12, 24):
            a = {"text": t, "chunk_size": size, "min_characters_per_chunk": mn}
            rec.call("chunk", a, lambda: [
                {"text": c.text, "start_index": c.start_index, "end_index": c.end_index, "token_count": c.token_count}
                for c in RecursiveChunker(tokenizer="character", chunk_size=size, min_characters_per_chunk=mn).chunk(t)])
rec.write(sys.argv[2] if len(sys.argv) > 2 else None)
