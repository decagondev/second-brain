#!/usr/bin/env python3
"""The wall-clock ratchet (SB-9001): tests that read the real clock are the class behind the
flakes that failed now and then (a time of day, a month's first working day). Every Go test
file's unmarked time.Now() is counted; the count may only go down. A use that is safe (a
fixture's dates relative to today, never compared with a clock the code reads) is marked on
its line with a "wall clock ok" comment and isn't counted. Lower BASELINE when you remove
some; never raise it.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]
BASELINE = 171
USE = re.compile(r"\btime\.Now\(\)")


def count(root):
    n, where = 0, []
    for p in sorted(root.rglob("*_test.go")):
        if any(part in ("node_modules", "build", "site", "vendor") for part in p.parts):
            continue
        for i, line in enumerate(p.read_text(encoding="utf-8").splitlines(), 1):
            if USE.search(line) and "wall clock ok" not in line:
                n += len(USE.findall(line))
                where.append(f"{p.relative_to(root)}:{i}")
    return n, where


def self_test():
    import tempfile
    with tempfile.TemporaryDirectory() as d:
        p = pathlib.Path(d) / "a_test.go"
        p.write_text("x := time.Now()\ny := time.Now() // wall clock ok: a fixture's date\n", encoding="utf-8")
        n, _ = count(pathlib.Path(d))
        assert n == 1, n


def main():
    self_test()
    n, where = count(ROOT)
    if n > BASELINE:
        print(f"wallclock: {n} unmarked time.Now() in tests, more than the ratchet's {BASELINE}; use a fake clock, or mark a safe use 'wall clock ok'")
        for w in where[-(n - BASELINE):]:
            print("  " + w)
        sys.exit(1)
    print(f"wallclock: {n} unmarked time.Now() in tests (ratchet {BASELINE})")


if __name__ == "__main__":
    main()
