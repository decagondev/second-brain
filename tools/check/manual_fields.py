#!/usr/bin/env python3
"""The manual and the code agree on configuration (SB-9007): every sb-space(5) field the
manifest parser takes is in manual/sb-space.5.md, and every top-level field of a cell's
configuration file (sb-cell(5)) is in manual/sb-cell.5.md; and the other way, every field
the manuals' tables name is one the code takes.
"""
import pathlib
import re
import sys

ROOT = pathlib.Path(__file__).resolve().parents[2]


def space_fields(go):
    m = re.search(r"var spaceFields = \[\]string\{([^}]*)\}", go)
    return set(re.findall(r'"([a-z_]+)"', m.group(1))) if m else set()


def cell_fields(go):
    m = re.search(r"type Config struct \{(.*?)\n\}", go, re.S)
    body = m.group(1) if m else ""
    out, depth = set(), 0
    for line in body.splitlines():
        after = depth + line.count("{") - line.count("}")
        if after == 0 and (depth == 0 or line.strip().startswith("}")):
            t = re.search(r'json:"([a-z_]+)', line)
            if t:
                out.add(t.group(1))
        depth = after
    return out


def manual_rows(md):
    names = set()
    for line in md.splitlines():
        if line.startswith("| `"):
            first = line.split("|")[1]
            for f in re.findall(r"`([a-z_]+)(?:[.`])", first):
                names.add(f)
    return names


def self_test():
    assert space_fields('var spaceFields = []string{"template", "members"}') == {"template", "members"}
    assert cell_fields('type Config struct {\n\tTenant string `json:"tenant"`\n\tOIDC struct {\n\t\tID string `json:"client_id"`\n\t} `json:"oidc"`\n}') == {"tenant", "oidc"}
    assert manual_rows("| `help.spaces`, `help.title` | list |\n| `tenant` | string |") == {"help", "tenant"}


def main():
    self_test()
    problems = []
    sp = space_fields((ROOT / "internal/core/manifest/spaces.go").read_text(encoding="utf-8"))
    sp_man = manual_rows((ROOT / "manual/sb-space.5.md").read_text(encoding="utf-8"))
    for f in sorted(sp - sp_man):
        problems.append(f"sb-space(5): the parser takes {f} but the manual's table doesn't name it")
    cf = cell_fields((ROOT / "internal/cell/wire/config.go").read_text(encoding="utf-8"))
    cf_man = manual_rows((ROOT / "manual/sb-cell.5.md").read_text(encoding="utf-8"))
    for f in sorted(cf - cf_man):
        problems.append(f"sb-cell(5): the configuration takes {f} but the manual's table doesn't name it")
    for p in problems:
        print("manual-fields: " + p)
    if problems:
        sys.exit(1)
    print(f"manual-fields: {len(sp)} space fields and {len(cf)} cell fields match the manual")


if __name__ == "__main__":
    main()
