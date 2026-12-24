#!/usr/bin/env python3
"""Show whether a new atd binary answers as the old one does on real projects.

    atd/scripts/compare.py --base REV [--new REV] PROJECT...

Builds atd at REV and from the current tree (or --new REV), clones each project
into a temporary directory, runs both binaries on the clones and reports what
differs in output, exit status and written files. A project is only ever read
to clone its committed state. Runs have no network and their own HOME.

Exit status: 0 nothing differs, 1 something does, 2 could not compare.
"""

import argparse
import difflib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

READS = [
    ["stats"],
    ["check", "--full"],
    ["lint"],
    ["links"],
    ["links", "--problems"],
    ["crawl", "--gaps"],
    ["search", "--grep", "spec-link"],
    ["search", "--grep", "the"],
    # One term per field, chosen to match most atoms.
    ["query", "--search", "a"],
    ["query", "--field", "id", "--search", "_"],
    ["query", "--field", "human_name", "--search", "a"],
    ["query", "--field", "status", "--search", "a"],
    ["query", "--field", "status", "--search", "deprecated"],
    ["query", "--field", "layer", "--search", "e"],
    ["query", "--field", "type", "--search", "e"],
    ["query", "--field", "tags", "--search", "a"],
]
TRACED = 10
CANDIDATES = 15
TIMEOUT = 120
UNLINKABLE = {"REQUIREMENT", "USER_STORY", "VISION", "CONTRACT"}
NO_ATOM = "zz_compare_no_such_atom"
PROBE = "zz_compare_probe"
SOURCE = re.compile(r"\.(go|ts|tsx|js|jsx|mjs|vue|py|gd|rs|c|h|cc|cpp|hpp|java|kt|cs|rb|php|swift|scala)$")
TAG = re.compile(r"^\s*(//|#)\s*@spec-link +\[\[([\w:.-]+)\]\]\s*$")
COLUMNS = ["Atom", "ID", "Impl", "Tests", "Status"]
OLD_COLUMNS = ["Atom", "ID", "Impl", "Tests", "Semantic", "Status"]
RULE = re.compile(r"^-{20,}$")


class CannotCompare(Exception):
    """Something kept the two binaries from being compared."""


def call(argv, cwd, env=None):
    """Run a command; return its (status, stdout, stderr)."""
    try:
        done = subprocess.run(argv, cwd=cwd, env=env, capture_output=True, timeout=TIMEOUT)
    except (OSError, subprocess.TimeoutExpired) as error:
        raise CannotCompare(f"{Path(argv[0]).name}: {error}") from error
    return (done.returncode, done.stdout.decode(errors="replace"),
            done.stderr.decode(errors="replace"))


def checked(argv, cwd, env=None):
    """The output of a command that has to succeed."""
    status, out, err = call(argv, cwd, env)
    if status != 0:
        raise CannotCompare(f"{' '.join(map(str, argv[:4]))}: {(err or out).strip()[-600:]}")
    return out


def offline_prefix():
    """The command that runs another one without any network, where it works."""
    try:
        if subprocess.run(["unshare", "-rn", "true"], capture_output=True).returncode == 0:
            return ["unshare", "-rn"]
    except OSError:
        pass
    print("compare: no unshare here, runs keep the network", file=sys.stderr)
    return []


class Side:
    """One binary with its own clone and HOME."""

    def __init__(self, work, name, binary, offline):
        self.root = work / name
        self.home = work / "home"
        self.binary = binary
        self.offline = offline
        self.head = None
        date = "2000-01-01T00:00:00Z"
        self.env = {
            "PATH": f"{binary.parent}{os.pathsep}{os.environ['PATH']}",
            "HOME": str(self.home),
            "XDG_CACHE_HOME": str(self.home / "cache"),
            "XDG_CONFIG_HOME": str(self.home / "config"),
            "XDG_DATA_HOME": str(self.home / "data"),
            "XDG_STATE_HOME": str(self.home / "state"),
            "TMPDIR": str(self.home / "tmp"),
            "LANG": "C.UTF-8",
            "GIT_CONFIG_GLOBAL": os.devnull,
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_AUTHOR_NAME": "compare",
            "GIT_AUTHOR_EMAIL": "compare@localhost",
            "GIT_AUTHOR_DATE": date,
            "GIT_COMMITTER_NAME": "compare",
            "GIT_COMMITTER_EMAIL": "compare@localhost",
            "GIT_COMMITTER_DATE": date,
        }

    def clone(self, project, commit=None):
        """Make the HOME, and the clone at a commit (default: the project's HEAD)."""
        for sub in ("cache", "config", "data", "state", "tmp"):
            (self.home / sub).mkdir(parents=True)
        checked(["git", "clone", "-q", "--shared", str(project), str(self.root)],
                self.home, self.env)
        if commit:
            self.git("reset", "-q", "--hard", commit)
        self.head = self.git("rev-parse", "HEAD").strip()
        # atd's own logs carry timestamps: they are not what is compared.
        with open(self.root / ".git" / "info" / "exclude", "a") as exclude:
            exclude.write("\n.agent/\n")

    def git(self, *args):
        return checked(["git", *args], self.root, self.env)

    def reset(self):
        self.git("reset", "-q", "--hard", self.head)
        self.git("clean", "-qfd")
        (self.root / ".git" / "hooks" / "pre-commit").unlink(missing_ok=True)

    def plain(self, text):
        return text.replace(str(self.root), "<project>").replace(str(self.home), "<home>")

    def run(self, argv):
        status, out, err = call([*self.offline, *argv], self.root, self.env)
        return status, self.plain(out), self.plain(err)

    def atd(self, *args):
        return self.run([str(self.binary), *args])

    def written(self):
        self.git("add", "-A")
        return self.plain(self.git("diff", "--cached", "--no-color", "--no-renames", self.head))


def canonical(args, text):
    """Output with the lists whose order atd leaves to chance put in order."""
    if args[0] not in ("query", "crawl", "trace"):
        return text
    try:
        data = json.loads(text)
    except ValueError:
        return text

    def key(item):
        return json.dumps(item, sort_keys=True)

    if args[0] == "query" and isinstance(data, list):
        data.sort(key=key)
    elif args[0] == "crawl" and isinstance(data, dict):
        for value in data.values():
            if isinstance(value, list):
                value.sort(key=key)
    elif args[0] == "trace" and isinstance(data, dict):
        lists = data.get("graph_slice") or {}
        for value in [*lists.values(), data.get("warnings")]:
            if isinstance(value, list):
                value.sort(key=key)
    return json.dumps(data, indent=2, sort_keys=True)


def coverage_tables(text, columns):
    """text with each `check` table of these columns reduced to its cells.

    A Semantic cell that is "-" is left out. Returns the reduced text, the
    number of tables, and whether any Semantic cell was something else.
    """
    lines, tables, filled, rules = [], 0, False, None
    for line in text.split("\n"):
        cells = line.split()
        if cells == columns:
            tables, rules = tables + 1, 0
            line = "<table>"
        elif rules is not None and RULE.match(line):
            rules = rules + 1 if rules == 0 else None
            line = "<rule>"
        elif rules == 1:
            if "Semantic" in columns:
                if len(cells) > 1 and cells[-2] == "-":
                    del cells[-2]
                else:
                    filled = True
            line = " ".join(cells)
        lines.append(line)
    return "\n".join(lines), tables, filled


def without_semantic(old, new):
    """Both outputs, comparable where `check` lost its Semantic column.

    The column may go only if every one of its cells was "-". Each row's other
    cells, and every line outside the table, still have to be equal.
    """
    reduced, tables, filled = coverage_tables(old, OLD_COLUMNS)
    other, other_tables, _ = coverage_tables(new, COLUMNS)
    if not tables or tables != other_tables or filled:
        return old, new
    return reduced, other


def excerpt(old, new, limit=6):
    lines = difflib.unified_diff(old.splitlines(), new.splitlines(), lineterm="", n=0)
    changed = [line for line in list(lines)[2:] if not line.startswith("@@")]
    more = [f"... {len(changed) - limit} more lines"] if len(changed) > limit else []
    return [f"      {line[:160]}" for line in changed[:limit] + more]


class Project:
    """One project's two sides and what comparing them found."""

    def __init__(self, label):
        self.label = label
        self.old = self.new = None
        self.report = []
        self.differences = 0
        self.failures = 0
        self.commands = 0

    def differ(self, name, what, old="", new=""):
        self.differences += 1
        self.report += [f"{self.label}: {name}: {what}", *excerpt(old, new)]

    def fail(self, name, why):
        self.failures += 1
        self.report.append(f"{self.label}: {name}: could not compare: {why}")

    def judge(self, name, args, old, new):
        """Compare two (status, stdout, stderr) results."""
        self.commands += 1
        if old[0] < 0:
            return self.fail(name, f"the base binary was killed by signal {-old[0]}")
        out, err = without_semantic(old[1], new[1]), without_semantic(old[2], new[2])
        old, new = (old[0], out[0], err[0]), (new[0], out[1], err[1])
        if old[0] != new[0]:
            self.differ(name, f"exit status {old[0]} -> {new[0]}", old[1] + old[2], new[1] + new[2])
            return
        first, second = canonical(args, old[1]), canonical(args, new[1])
        if first != second:
            self.differ(name, "output differs", first, second)
        elif old[2] != new[2]:
            self.differ(name, "error output differs", old[2], new[2])

    def read(self, name, args):
        self.judge(name, args, self.old.atd(*args), self.new.atd(*args))

    def step(self, name, candidates, prepare, argv, accept):
        """One writing command, from a clean clone on each side.

        The base binary picks the first candidate it accepts, so that the step
        is known to exercise something; the new binary gets the same one.
        """
        for candidate in candidates:
            old = self.write(self.old, candidate, prepare, argv)
            if not accept(candidate, *old):
                continue
            new = self.write(self.new, candidate, prepare, argv)
            self.judge(name, argv(self.old, candidate), old[0], new[0])
            if old[1] != new[1]:
                self.differ(name, "written files differ", old[1], new[1])
            return candidate
        self.fail(name, f"nothing here that the base binary does ({len(candidates)} tried)")
        return None

    def write(self, side, candidate, prepare, argv):
        side.reset()
        prepare(side, candidate)
        command = argv(side, candidate)
        result = side.run(command)
        return result, side.written()


def docs_dir(root):
    """Where the project keeps its atoms, relative to its root."""
    path = root / ".atd"
    config = json.loads(path.read_text()) if path.exists() else {}
    return (config.get("docs_path") or "docs").strip("/")


def front(text):
    """The frontmatter's one-line fields."""
    match = re.match(r"---\r?\n(.*?)\r?\n---", text, re.S)
    if not match:
        return {}
    return dict(re.findall(r"(?m)^(\w+):[ \t]*(.*?)\r?$", match.group(1)))


def atoms_of(root):
    """(id, path, frontmatter, text) of the project's tracked atoms, by id."""
    listed = checked(["git", "ls-files", "-z", "--", f"{docs_dir(root)}/*.atom.md"], root)
    atoms = []
    for path in filter(None, listed.split("\0")):
        text = (root / path).read_text(errors="replace")
        atoms.append((Path(path).name[: -len(".atom.md")], path, front(text), text))
    return sorted(atoms)


def spread(items, count):
    """count items taken evenly across the list."""
    if len(items) <= count:
        return list(items)
    return [items[i * len(items) // count] for i in range(count)]


def tags_of(root):
    """(file, line number, line, atom id) of the @spec-link comment lines."""
    status, out, _ = call(["git", "grep", "-n", "-I", "-z", "@spec-link"], root)
    if status > 1:
        raise CannotCompare("git grep failed")
    found = {}
    for row in out.split("\n"):
        parts = row.split("\0")
        if len(parts) != 3 or not SOURCE.search(parts[0]):
            continue
        match = TAG.match(parts[2])
        if match:
            found[parts[0], int(parts[1])] = match.group(2)
    return [(path, number, atom_id) for (path, number), atom_id in sorted(found.items())]


def tagged_code(lines, number):
    """The number of the code line directly under a tag's comment block, or None.

    None under a blank line or a file header: such a tag is on no declaration.
    """
    for index in range(number, len(lines)):
        text = lines[index].strip()
        if text.startswith(("//", "#", "@")) and not text.startswith("#define"):
            continue
        header = text.startswith(("package", "import"))
        return index + 1 if text and not header else None
    return None


def traced(atoms, tags):
    """Ten atoms, those that code names first: they have file lists."""
    ids = [atom[0] for atom in atoms]
    linked = sorted(set(ids) & {tag[2] for tag in tags})
    chosen = spread(linked, TRACED)
    rest = [i for i in ids if i not in chosen]
    return chosen + spread(rest, TRACED - len(chosen))


def link_candidates(root, atoms, tags):
    """(file, tag's line, its code's line, its atom, another linkable atom), one a file."""
    linkable = [a[0] for a in atoms
                if a[2].get("type") not in UNLINKABLE and a[2].get("status") != "DEPRECATED"]
    found = {}
    for path, number, tagged in tags:
        if path in found:
            continue
        text = (root / path).read_text(errors="replace")
        code = tagged_code(text.split("\n"), number)
        other = next((i for i in linkable if i not in text), None)
        if code and other:
            found[path] = (path, number, code, tagged, other)
    return spread(sorted(found.values()), CANDIDATES)


def add_tag(side, candidate, atom_id):
    """Repeat an existing tag line, naming another atom: same place, same syntax."""
    path, number, _, tagged, _ = candidate
    target = side.root / path
    lines = target.read_bytes().split(b"\n")
    line = lines[number - 1].replace(f"[[{tagged}]]".encode(), f"[[{atom_id}]]".encode())
    lines.insert(number - 1, line)
    target.write_bytes(b"\n".join(lines))


def nothing(side, candidate):
    pass


def changed(candidate, result, diff):
    return result[0] == 0 and diff != ""


def atom_steps(project, atoms):
    """update --set, update --replace and weave."""
    full = {"id", "type", "version", "status", "parents", "dependents"}
    editable = []
    for atom_id, path, fields, text in atoms:
        body = text.split("\n---", 1)[-1]
        title = re.search(r"(?m)^# .+$", body)
        if full <= set(fields) and title and body.count(title.group().rstrip("\r")) == 1:
            editable.append((path, title.group().rstrip("\r")))
    editable = spread(editable, CANDIDATES)

    project.step("update --set", editable, nothing,
                 lambda side, c: [str(side.binary), "update", "-f", c[0], "--set", "version=9.9", "--force"],
                 changed)
    project.step("update --replace", editable, nothing,
                 lambda side, c: [str(side.binary), "update", "-f", c[0], "--replace", c[1],
                                  "--with", c[1] + " (compared)", "--force"],
                 changed)

    parents = [(a[0], a[1]) for a in atoms
               if a[2].get("type") not in UNLINKABLE and a[2].get("status") != "DEPRECATED"]

    def child(side, parent):
        folder = (side.root / parent[1]).parent
        (folder / f"{PROBE}.atom.md").write_text(
            f"---\nid: {PROBE}\nhuman_name: Probe\ntype: RULE\nlayer: IMPLEMENTATION\n"
            f"version: 1.0\nstatus: DRAFT\nparents: [[[{parent[0]}]]]\ndependents: []\n---\n"
            "# Probe\n\n## INTENT\nProbe.\n")

    project.step("weave", spread(parents, CANDIDATES), child,
                 lambda side, c: [str(side.binary), "weave"],
                 lambda c, result, diff: result[0] == 0 and f"b/{c[1]}\n" in diff)


def hook_steps(project, candidates):
    """The hook each binary installs, then commits through it."""
    hooks = {}
    for side in (project.old, project.new):
        side.reset()
        result = side.atd("init", "--upgrade")
        hook = side.root / ".git" / "hooks" / "pre-commit"
        text = hook.read_text(errors="replace") if hook.exists() else ""
        hooks[side] = (result, side.written(), text)
    old, new = hooks[project.old], hooks[project.new]
    if old[0][0] != 0 or not old[2]:
        project.fail("init --upgrade", "the base binary installed no hook")
        return
    project.judge("init --upgrade", ["init"], old[0], new[0])
    if old[1] != new[1]:
        project.differ("init --upgrade", "written files differ", old[1], new[1])
    if old[2] != new[2]:
        project.differ("init --upgrade", "installed hook differs", old[2], new[2])

    def staged(atom_of):
        def prepare(side, candidate):
            side.atd("init", "--upgrade")
            side.git("reset", "-q", "--hard", side.head)
            side.git("clean", "-qfd")
            add_tag(side, candidate, atom_of(candidate))
            side.git("add", "--", candidate[0])
        return prepare

    def commit(side, candidate):
        return ["git", "commit", "-qm", "compare"]

    refused = project.step("commit of a bad tag", candidates, staged(lambda c: NO_ATOM), commit,
                           lambda c, result, diff: result[0] != 0 and NO_ATOM in diff)
    # The same place with a real atom: a commit the hook lets through.
    first = [refused] if refused else []
    project.step("commit of a good tag", first + [c for c in candidates if c != refused],
                 staged(lambda c: c[4]), commit,
                 lambda c, result, diff: result[0] == 0)


def compare_project(project):
    """Run every read and write on the project's two sides."""
    stats = project.old.atd("stats")
    if stats[0] != 0:
        project.fail("stats", f"the base binary exits {stats[0]}: {stats[2].strip()[-300:]}")
        return
    root = project.old.root
    atoms, tags = atoms_of(root), tags_of(root)
    for args in READS:
        project.read(" ".join(args), args)
    for atom_id in traced(atoms, tags):
        project.read(f"trace {atom_id}", ["trace", atom_id])
    left = [side.git("status", "--porcelain") for side in (project.old, project.new)]
    if left[0] != left[1]:
        project.differ("read commands", "files left in the clone differ", *left)

    candidates = link_candidates(root, atoms, tags)
    project.step("links add", candidates, nothing,
                 lambda side, c: [str(side.binary), "links", "add", c[4], f"{c[0]}:{c[2]}"],
                 changed)
    atom_steps(project, atoms)
    hook_steps(project, candidates)


def one(label, path, work, old_bin, new_bin, offline):
    """Clone one project twice and compare on it."""
    project = Project(label)
    try:
        if not path.is_dir():
            raise CannotCompare(f"{path} is not a directory")
        project.old = Side(work / "old", path.name, old_bin, offline)
        project.new = Side(work / "new", path.name, new_bin, offline)
        project.old.clone(path)
        # The same commit, even if another session commits in between.
        project.new.clone(path, project.old.head)
        compare_project(project)
    except Exception as error:  # anything unexpected is "could not compare"
        project.fail("setup or run", f"{type(error).__name__}: {error}")
    return project


def compare(projects, old_bin, new_bin, jobs):
    """Compare two binaries on the projects; print the report, return the status."""
    offline = offline_prefix()
    paths = [Path(p).resolve() for p in projects]
    with tempfile.TemporaryDirectory(prefix="atd-compare-") as tmp:
        with ThreadPoolExecutor(max_workers=jobs) as pool:
            done = list(pool.map(
                lambda item: one(item[1].name, item[1], Path(tmp).resolve() / str(item[0]),
                                 Path(old_bin), Path(new_bin), offline),
                enumerate(paths)))
    for project in done:
        for line in project.report:
            print(line)
    differences = sum(p.differences for p in done)
    failures = sum(p.failures for p in done)
    print(f"compare: {differences} differences, {failures} not compared "
          f"({len(done)} projects, {sum(p.commands for p in done)} commands)")
    if failures:
        return 2
    return 1 if differences else 0


def build(tree, output):
    """Build atd from a source tree, whether it has one Go module or two."""
    env = dict(os.environ, GOPROXY="off")  # no download: cached modules and toolchain
    checked(["go", "build", "-trimpath", "-buildvcs=false", "-o", str(output), "."],
            tree / "atd" / "cmd" / "atd", env)


def binaries(tree, base, new, tmp):
    """Build both sides at once; a commit named twice is built once."""
    wanted = {}
    sides = []
    for rev in (base, new):
        sha = None
        if rev is not None:
            sha = checked(["git", "rev-parse", "--verify", f"{rev}^{{commit}}"], tree).strip()
        sides.append(sha)

    def make(sha):
        source = tree
        if sha is not None:
            source = tmp / f"src-{sha}"
            source.mkdir()
            archive = source / "atd.tar"
            checked(["git", "archive", "-o", str(archive), sha, "atd"], tree)
            checked(["tar", "-xf", str(archive), "-C", str(source)], tree)
        output = tmp / f"bin-{sha or 'tree'}" / "atd"
        build(source, output)
        return output

    with ThreadPoolExecutor(max_workers=2) as pool:
        for sha in dict.fromkeys(sides):
            wanted[sha] = pool.submit(make, sha)
    return [wanted[sha].result() for sha in sides]


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    parser.add_argument("--base", required=True, help="commit the old binary is built from")
    parser.add_argument("--new", help="commit for the new binary (default: the current tree)")
    parser.add_argument("--tree", type=Path, default=Path(__file__).resolve().parents[2],
                        help="atd checkout to build from (default: the one holding this script)")
    parser.add_argument("--jobs", type=int, default=max(1, min(8, (os.cpu_count() or 2) - 4)),
                        help="projects compared side by side")
    parser.add_argument("projects", nargs="+", help="git checkouts to compare on")
    args = parser.parse_args(argv)
    if args.jobs < 1:
        parser.error("--jobs must be at least 1")
    with tempfile.TemporaryDirectory(prefix="atd-compare-bin-") as tmp:
        try:
            old, new = binaries(args.tree.resolve(), args.base, args.new, Path(tmp).resolve())
        except (CannotCompare, OSError) as error:
            print(f"compare: could not compare: {error}")
            return 2
        return compare(args.projects, old, new, args.jobs)


if __name__ == "__main__":
    sys.exit(main())
