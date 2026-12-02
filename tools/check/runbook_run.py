#!/usr/bin/env python3
"""SB-9204: the local runbook can't go stale.

docs/runbooks/local.md marks the commands CI runs with ```sh run. By default (make check)
this checks every one of them still names things that exist: each `make TARGET` is a target
of the Makefile, each `bin/sb A B` a command of sb. With --exec (CI's local job, with
Postgres and Node) it runs them in order, against the recorded Ollama of
tools/local/fakeollama, and stops what they started at the end.
"""
import os
import re
import subprocess
import sys
import time
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
RUNBOOK = ROOT / "docs" / "runbooks" / "local.md"


def blocks(text):
    return [b.strip() for b in re.findall(r"^```sh run\n(.*?)^```", text, re.M | re.S)]


def problems(text, makefile, cli):
    targets = set(re.findall(r"^([a-z][a-z0-9-]*):", makefile, re.M))
    commands = set(re.findall(r'case "([a-z-]+ [a-z-]+)":', cli))
    out = []
    bs = blocks(text)
    if not bs:
        out.append("no ```sh run blocks")
    for b in bs:
        for t in re.findall(r"\bmake ([a-z][a-z0-9-]*)", b):
            if t not in targets:
                out.append(f"`make {t}` isn't a Makefile target: {b!r}")
        for a, c in re.findall(r"\bbin/sb (?:--json )?([a-z-]+) ([a-z-]+)", b):
            if f"{a} {c}" not in commands:
                out.append(f"`sb {a} {c}` isn't an sb command: {b!r}")
    return out


def selftest():
    mk = "local:\n\tx\nlocal-stop:\n\tx\n"
    cli = 'case "model check":'
    good = "```sh run\nmake local\n```\n```sh run\nbin/sb model check --config x\n```\n"
    assert problems(good, mk, cli) == [], problems(good, mk, cli)
    assert problems(good.replace("make local\n", "make local-start\n"), mk, cli), "a renamed target passed"
    assert problems(good.replace("model check", "model probe"), mk, cli), "a renamed command passed"
    assert problems("no blocks", mk, cli), "a runbook with no run blocks passed"


def execute(bs):
    env = dict(os.environ, SB_OLLAMA="http://127.0.0.1:11998", SB_LOCAL_GATE="later")
    fake = subprocess.Popen(["go", "run", "./tools/local/fakeollama", "--listen", "127.0.0.1:11998"], cwd=ROOT)
    try:
        for _ in range(300):
            try:
                urllib.request.urlopen("http://127.0.0.1:11998/api/version", timeout=1)
                break
            except OSError:
                time.sleep(0.2)
        for b in bs:
            print(f"runbook: $ {b}", flush=True)
            r = subprocess.run(["bash", "-eo", "pipefail", "-c", b], cwd=ROOT, env=env)
            if r.returncode != 0:
                print(f"runbook: the block failed ({r.returncode}): {b}", file=sys.stderr)
                return 1
        return 0
    finally:
        subprocess.run(["bash", "tools/local/local.sh", "stop"], cwd=ROOT, env=env)
        fake.terminate()


def main(argv):
    selftest()
    text = RUNBOOK.read_text(encoding="utf-8")
    probs = problems(text, (ROOT / "Makefile").read_text(encoding="utf-8"), (ROOT / "internal" / "cli" / "cli.go").read_text(encoding="utf-8"))
    for p in probs:
        print(f"runbook: {RUNBOOK.relative_to(ROOT)}: {p}", file=sys.stderr)
    if probs:
        return 1
    if "--exec" in argv:
        return execute(blocks(text))
    print(f"runbook_run: {len(blocks(text))} run blocks name only what exists")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
