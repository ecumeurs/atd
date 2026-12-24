"""Tests of compare.py against a fake atd: offline, no Go build."""

import io
import os
import subprocess
import sys
import tempfile
import unittest
from contextlib import redirect_stdout
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))
import compare  # noqa: E402

# A stand-in for atd. PLANT, a comma-separated list, changes one behaviour.
FAKE = r'''#!{python}
import json, os, pathlib, random, re, sys

PLANT = "{plant}".split(",")
args = sys.argv[1:]
cmd = " ".join(args)
docs = pathlib.Path("docs")

def shuffled(items):
    items = list(items)
    random.shuffle(items)
    return items

if args[0] == "stats":
    if "broken" in PLANT:
        sys.exit("no config")
    print("atoms: %d" % (len(list(docs.glob("*.atom.md"))) + ("count" in PLANT)))
elif args[0] == "lint":
    sys.exit(1 if "status" in PLANT else 0)
elif args[:2] == ["check", "--full"]:
    print("root " + os.getcwd())
elif args[0] == "query":
    atoms = shuffled({{"id": p.name}} for p in docs.glob("*.atom.md"))
    print(json.dumps(atoms, indent=2))
elif args[0] == "crawl":
    print(json.dumps({{"orphaned_stable_atoms": shuffled(["a", "b", "c"])}}))
elif args[0] == "trace":
    files = shuffled(["x.go", "y.go", "z.go"])
    if "lost-file" in PLANT:
        files.remove("y.go")
    print(json.dumps({{"target": args[1], "graph_slice": {{"code_links": files}}}}))
elif args[:2] == ["links", "--help"]:
    print("  --staged")
elif args[:2] == ["links", "--staged"]:
    staged = os.popen("git diff --cached -U0").read()
    if "zz_compare_no_such_atom" in staged and "hook" not in PLANT:
        print("unknown atom")
        sys.exit(2)
elif args[:2] == ["links", "add"]:
    path, line = args[3].rsplit(":", 1)
    lines = pathlib.Path(path).read_text().split("\n")
    lines.insert(int(line) - 1, "// @spec-link [[%s]]" % args[2])
    pathlib.Path(path).write_text("\n".join(lines))
elif args[:2] == ["init", "--upgrade"]:
    hook = pathlib.Path(".git/hooks/pre-commit")
    hook.write_text("#!/bin/sh\natd links --staged\n")
    hook.chmod(0o755)
elif args[0] == "update":
    path = pathlib.Path(args[args.index("-f") + 1])
    text = path.read_text()
    if "--set" in args:
        key, value = args[args.index("--set") + 1].split("=")
        text = re.sub("(?m)^%s:.*$" % key, "%s: %s" % (key, value), text)
    else:
        old, new = args[args.index("--replace") + 1], args[args.index("--with") + 1]
        text = text.replace(old, new + (" planted" if "written" in PLANT else ""))
    path.write_text(text)
elif args[0] == "weave":
    probe = (docs / "zz_compare_probe.atom.md").read_text()
    parent = re.search(r"parents: \[\[\[(\w+)\]\]\]", probe).group(1)
    path = docs / (parent + ".atom.md")
    path.write_text(path.read_text().replace(
        "dependents: []", "dependents: [[[zz_compare_probe]]]"))
'''

ATOM = """---
id: {name}
type: RULE
layer: IMPLEMENTATION
version: 1.0
status: DRAFT
parents: []
dependents: []
---
# Title of {name}

## INTENT
Something.
"""


def git(cwd, *args):
    return subprocess.run(["git", *args], cwd=cwd, check=True, capture_output=True,
                          text=True).stdout


class Comparison(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.tmp = Path(tmp.name)
        self.project = self.tmp / "proj"
        (self.project / "docs").mkdir(parents=True)
        for name in ("mech_one", "mech_two"):
            (self.project / "docs" / (name + ".atom.md")).write_text(ATOM.format(name=name))
        (self.project / "a.go").write_text(
            "package a\n\n// @spec-link [[mech_one]]\nfunc A() {}\n")
        git(self.project, "init", "-q")
        git(self.project, "add", "-A")
        git(self.project, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init")
        self.old = self.fake("old")

    def fake(self, side, plant=""):
        path = self.tmp / "bin" / side / "atd"
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(FAKE.format(python=sys.executable, plant=plant))
        path.chmod(0o755)
        return path

    def compare(self, plant="", jobs=2, projects=None, old=None):
        out = io.StringIO()
        with redirect_stdout(out):
            status = compare.compare(projects or [self.project], old or self.old,
                                     self.fake("new", plant), jobs)
        return status, out.getvalue()

    def test_same_behaviour_reports_nothing(self):
        before = (git(self.project, "status", "--porcelain"), git(self.project, "rev-parse", "HEAD"))
        status, out = self.compare()
        self.assertEqual(status, 0, out)
        self.assertIn("0 differences, 0 not compared", out)
        self.assertEqual(before, (git(self.project, "status", "--porcelain"),
                                  git(self.project, "rev-parse", "HEAD")))
        self.assertFalse((self.project / ".git" / "hooks" / "pre-commit").exists())

    def test_planted_count_is_reported(self):
        status, out = self.compare("count")
        self.assertEqual(status, 1, out)
        self.assertIn("proj: stats: output differs", out)

    def test_planted_status_is_reported(self):
        status, out = self.compare("status")
        self.assertEqual(status, 1, out)
        self.assertIn("proj: lint: exit status 0 -> 1", out)

    def test_planted_written_file_is_reported(self):
        status, out = self.compare("written")
        self.assertEqual(status, 1, out)
        self.assertIn("proj: update --replace: written files differ", out)

    def test_each_side_runs_its_own_hook_check(self):
        status, out = self.compare("hook")
        self.assertEqual(status, 1, out)
        self.assertIn("proj: commit of a bad tag: exit status 1 -> 0", out)

    def test_a_missing_file_in_a_shuffled_list_is_reported(self):
        status, out = self.compare("lost-file")
        self.assertEqual(status, 1, out)
        self.assertIn("proj: trace mech_one: output differs", out)

    def test_result_does_not_depend_on_workers(self):
        self.assertEqual(self.compare("count", jobs=1), self.compare("count", jobs=4))

    def test_a_base_that_cannot_answer_is_not_no_difference(self):
        status, out = self.compare("broken", old=self.fake("old", "broken"))
        self.assertEqual(status, 2, out)
        self.assertIn("could not compare", out)

    def test_a_missing_project_is_not_no_difference(self):
        status, out = self.compare(projects=[self.project, self.tmp / "absent"])
        self.assertEqual(status, 2, out)
        self.assertIn("absent: setup or run: could not compare", out)

    def test_a_step_the_base_cannot_exercise_is_not_no_difference(self):
        (self.project / "a.go").write_text("package a\n")
        git(self.project, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "untag")
        status, out = self.compare()
        self.assertEqual(status, 2, out)
        self.assertIn("proj: links add: could not compare", out)


if __name__ == "__main__":
    unittest.main()


def report(semantic=None, rows=(("rule_a", 1, 1, "OK"), ("rule_b", 0, 0, "NO_IMPL")),
           total="Summary: 2 atoms | 1 with impl | 1 with tests"):
    """What `check` prints; semantic holds one cell per row, for the old column."""
    head = ["Atom ID", "Impl", "Tests"] + (["Semantic"] if semantic else []) + ["Status"]
    lines = ["# ATD Coverage Report (mode: full)", "", " ".join(head), "-" * (90 if semantic else 80)]
    for index, (atom_id, impl, tests, status) in enumerate(rows):
        cell = f" {semantic[index]:>9}" if semantic else ""
        lines.append(f"{atom_id:<50} {impl:>6} {tests:>6}{cell} {status:>14}")
    return "\n".join(lines + [lines[3], "", total, ""])


class SemanticColumn(unittest.TestCase):
    """The one difference accepted: a column that held only dashes is gone."""

    def judge(self, old, new, stream=1):
        project = compare.Project("p")
        sides = []
        for text in (old, new):
            result = [0, "", ""]
            result[stream] = text
            sides.append(tuple(result))
        project.judge("check --full", ["check", "--full"], *sides)
        return project.differences

    def test_the_column_of_dashes_may_go(self):
        for stream in (1, 2):
            self.assertEqual(self.judge(report(semantic="--"), report(), stream), 0)

    def test_a_changed_count_is_reported(self):
        new = report(rows=(("rule_a", 2, 1, "OK"), ("rule_b", 0, 0, "NO_IMPL")))
        self.assertEqual(self.judge(report(semantic="--"), new), 1)
        new = report(rows=(("rule_a", 1, 0, "OK"), ("rule_b", 0, 0, "NO_IMPL")))
        self.assertEqual(self.judge(report(semantic="--"), new), 1)

    def test_a_changed_status_is_reported(self):
        new = report(rows=(("rule_a", 1, 1, "OK"), ("rule_b", 0, 0, "N/A")))
        self.assertEqual(self.judge(report(semantic="--"), new), 1)

    def test_a_changed_summary_is_reported(self):
        new = report(total="Summary: 2 atoms | 2 with impl | 1 with tests")
        self.assertEqual(self.judge(report(semantic="--"), new), 1)

    def test_a_changed_or_missing_row_is_reported(self):
        new = report(rows=(("rule_c", 1, 1, "OK"), ("rule_b", 0, 0, "NO_IMPL")))
        self.assertEqual(self.judge(report(semantic="--"), new), 1)
        new = report(rows=(("rule_a", 1, 1, "OK"),))
        self.assertEqual(self.judge(report(semantic="--"), new), 1)

    def test_a_base_cell_that_is_not_a_dash_is_reported(self):
        self.assertEqual(self.judge(report(semantic=["-", "PASS"]), report()), 1)

    def test_the_column_may_not_appear(self):
        self.assertEqual(self.judge(report(), report(semantic="--")), 1)

    def test_a_cell_left_behind_in_the_new_report_is_reported(self):
        new = report().replace("             OK", "         - OK")
        self.assertEqual(self.judge(report(semantic="--"), new), 1)
