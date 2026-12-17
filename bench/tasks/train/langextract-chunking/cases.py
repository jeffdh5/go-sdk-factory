import sys
sys.path.insert(0, sys.argv[1])
from rec import Recorder
from corpus import texts
from langextract.core import tokenizer as tok
from langextract import chunking

rec = Recorder()
for t in texts(5, 30):
    a = {"text": t}
    rec.call("tokenize", a, lambda: [[int(x.token_type), x.char_interval.start_pos, x.char_interval.end_pos,
                                      x.first_token_after_newline] for x in tok.tokenize(t).tokens])
    for buf in (1, 20, 80, 400):
        a = {"text": t, "max_char_buffer": buf}
        rec.call("chunks", a, lambda: [c.chunk_text for c in chunking.ChunkIterator(t, max_char_buffer=buf)])
rec.write(sys.argv[2] if len(sys.argv) > 2 else None)
