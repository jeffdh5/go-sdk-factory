import sys
sys.path.insert(0, sys.argv[1])
from rec import Recorder
from corpus import texts
from langchain_text_splitters import CharacterTextSplitter, RecursiveCharacterTextSplitter

rec = Recorder()
for t in texts(3, 25):
    for size, ov in ((10, 0), (40, 5), (100, 20), (5, 10)):
        for keep in (False, True, "start", "end"):
            for strip in (True, False):
                for sep, rx in (("\n\n", False), (" ", False), (r"[.!?]", True)):
                    a = {"text": t, "chunk_size": size, "chunk_overlap": ov, "separator": sep,
                         "is_separator_regex": rx, "keep_separator": keep, "strip_whitespace": strip}
                    rec.call("character", a, lambda: CharacterTextSplitter(
                        separator=sep, is_separator_regex=rx, chunk_size=size, chunk_overlap=ov,
                        keep_separator=keep, strip_whitespace=strip).split_text(t))
                for seps in (None, ["\n", " ", ""], [r"\.\s", " "]):
                    rx = seps is not None and seps[0].startswith("\\")
                    a = {"text": t, "chunk_size": size, "chunk_overlap": ov, "separators": seps,
                         "is_separator_regex": rx, "keep_separator": keep, "strip_whitespace": strip}
                    rec.call("recursive", a, lambda: RecursiveCharacterTextSplitter(
                        separators=seps, is_separator_regex=rx, chunk_size=size, chunk_overlap=ov,
                        keep_separator=keep, strip_whitespace=strip).split_text(t))
rec.write(sys.argv[2] if len(sys.argv) > 2 else None)
