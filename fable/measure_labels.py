#!/usr/bin/env python3
"""Compares `atd links move --json` proposals with fixtures/labels.json.

Usage: measure_labels.py proposals.json labels.json
A proposal is: exact (same set of declarations as the person's label),
partial (a non-empty subset, nothing wrong), wrong (names a declaration the
person did not), or abstain (atd proposed nothing).
"""
import json, sys

def norm(name):
    for p in ("var ", "const ", "func "):
        if name.startswith(p):
            name = name[len(p):]
    return name

props = json.load(open(sys.argv[1]))
labels = json.load(open(sys.argv[2]))
by = {}
for p in props:
    by[(p["tag"]["file"], p["tag"]["id"])] = p
counts = {"exact": 0, "partial": 0, "wrong": 0, "abstain": 0, "abstain-rightly": 0, "not-file-wide": 0}
for l in labels:
    want = {norm(d) for d in l["decls"]}
    p = by.get((l["file"], l["atom"]))
    if p is None:
        verdict, got = "not-file-wide", set()
    else:
        got = {norm(t) for t in (p.get("targets") or [])}
        if not got:
            verdict = "abstain-rightly" if not want else "abstain"
        elif got == want:
            verdict = "exact"
        elif got < want:
            verdict = "partial"
        else:
            verdict = "wrong"
    counts[verdict] += 1
    print(f"{verdict:16} {l['file']} [[{l['atom']}]] ({l['confidence']})")
    print(f"{'':16}   label: {sorted(want)}")
    if p is not None:
        print(f"{'':16}   atd:   {sorted(got)} {p.get('rule') or p.get('reason')}")
print()
for k, v in counts.items():
    print(f"{k:16} {v}")
