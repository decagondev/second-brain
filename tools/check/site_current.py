"""The committed docs site keeps up with the waves (SB-8204).

`make docs` builds the site from the working tree, so it is always current there; what
readers see is the site committed in `site/`. This check reads the progress table of
epics/README.md for the waves that are built (no open ticket, at least one done), and the
same table in the committed site (`git show HEAD:site/epics/README.html`). It fails when a
built wave, other than the newest, isn't shown there with no open ticket: the site may lag
by the wave being committed, and no more. Rebuild with `make docs` and commit `site/` alone.
"""

import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]


def built_waves(readme: str) -> list[int]:
    """The waves of the progress table with tickets done and none open, in order."""
    out = []
    for m in re.finditer(r"^\| W(\d+) [^|]*\| (\d+) \| (\d+) \| (\d+) \|", readme, re.M):
        done, _review, open_ = int(m.group(2)), int(m.group(3)), int(m.group(4))
        if done > 0 and open_ == 0:
            out.append(int(m.group(1)))
    return sorted(set(out))


def site_built(html: str, wave: int) -> bool:
    """Whether the committed site's progress table shows wave with no open ticket."""
    m = re.search(rf"<td>W{wave} [^<]*</td>\s*<td>(\d+)</td>\s*<td>(\d+)</td>\s*<td>(\d+)</td>", html)
    return bool(m) and int(m.group(1)) > 0 and int(m.group(3)) == 0


def main() -> int:
    waves = built_waves((ROOT / "epics" / "README.md").read_text(encoding="utf-8"))
    if len(waves) < 2:
        return 0
    try:
        html = subprocess.run(["git", "show", "HEAD:site/epics/README.html"], cwd=ROOT, check=True, capture_output=True, text=True).stdout
    except (subprocess.CalledProcessError, FileNotFoundError):
        print("site_current: no committed site to check; skipped")
        return 0
    behind = [w for w in waves[:-1] if not site_built(html, w)]
    if behind:
        print("site_current: the committed site doesn't show these waves as built: " + ", ".join(f"W{w}" for w in behind))
        print("  rebuild it (make docs) and commit site/ alone (SB-8204)")
        return 1
    print(f"site_current: the committed site shows every built wave up to W{waves[-2]}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
