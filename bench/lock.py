#!/usr/bin/env python3
"""Re-lock the held-out test set. Only run this deliberately, and say why in the commit."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from run_task import test_hash, BENCH
open(os.path.join(BENCH, "test.lock"), "w").write(test_hash() + "  tasks/test (held out: scores only, never tune on it)\n")
print(test_hash())
