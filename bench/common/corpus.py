"""Deterministic test inputs shared by tasks: mixes ASCII, accents, CJK, emoji and
odd whitespace on purpose (Python indexes by code point, Go by byte)."""
import random

WORDS = ("the agent writes code against an sdk and the sdk should make mistakes hard "
         "café naïve résumé 東京 データ 😀 🚀 — “quoted” text, with: punctuation; and "
         "numbers 3.14 42 1e9").split()


def sentence(r):
    n = r.randint(3, 14)
    s = " ".join(r.choice(WORDS) for _ in range(n))
    return s[0].upper() + s[1:] + r.choice([".", "!", "?", "..."])


def paragraph(r):
    return " ".join(sentence(r) for _ in range(r.randint(1, 5)))


def texts(seed=0, n=40):
    r = random.Random(seed)
    out = ["", " ", "\n\n", "a", "😀", "word", "two words", "x" * 300]
    for i in range(n):
        paras = [paragraph(r) for _ in range(r.randint(1, 4))]
        sep = r.choice(["\n\n", "\n", " ", "\n\n\n", "\t"])
        out.append(sep.join(paras))
    return out
