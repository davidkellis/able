#!/usr/bin/env python3
"""Do two versions of the compiler make the same jars, byte for byte?

Records a hash of the jar of every fixture and benchmark that a compiler makes,
or why it refuses the program:

    compare_jars.py record --compiler OLD/ablegraal --out old.json
    compare_jars.py record --compiler NEW/ablegraal --out new.json
    compare_jars.py compare old.json new.json

Both recordings must use the same source tree and libraries at the same paths,
since jars hold the paths of their sources. Recording one compiler twice shows
whether its jars are deterministic.

Some jars hold the build ID of the compiler. Link both with the same one, and give
each recording a cache of its own (XDG_CACHE_HOME), since caches go by it too:

    go build -ldflags "-buildid=x/x/x/compare" -o OLD/ablegraal ./cmd/ablegraal

Build OLD from a checkout of the old commit, not from a tree that has the change.
"""
import argparse
import concurrent.futures
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import zipfile

V12 = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def programs(only):
    found = []
    fixtures = os.path.join(V12, "fixtures", "exec")
    for name in sorted(os.listdir(fixtures)):
        manifest = os.path.join(fixtures, name, "manifest.json")
        if os.path.exists(manifest):
            with open(manifest) as file:
                entry = json.load(file).get("entry") or "main.able"
            found.append(os.path.join(fixtures, name, entry))
    with open(os.path.join(V12, "benchmarks", "suite.json")) as file:
        found += [os.path.join(V12, b["able"]) for b in json.load(file)["benchmarks"]]
    return [p for p in found if only in p and os.path.exists(p)]


def digest(compiler, source, keep):
    with tempfile.TemporaryDirectory() as work:
        jar = os.path.join(work, "program.jar")
        run = subprocess.run([compiler, "-o", jar, source], capture_output=True, text=True, timeout=300)
        if run.returncode != 0 or not os.path.exists(jar):
            return {"refused": (run.stdout + run.stderr).replace(work, "WORK")}
        with open(jar, "rb") as file:
            whole = hashlib.sha256(file.read()).hexdigest()
        with zipfile.ZipFile(jar) as archive:
            parts = {i.filename: hashlib.sha256(archive.read(i)).hexdigest()[:16] for i in archive.infolist()}
        if keep:
            os.replace(jar, os.path.join(keep, hashlib.sha256(source.encode()).hexdigest()[:16] + ".jar"))
        return {"jar": whole, "parts": parts}


def record(args):
    sources = programs(args.only)
    if args.keep:
        os.makedirs(args.keep, exist_ok=True)
    with concurrent.futures.ThreadPoolExecutor(args.jobs) as pool:
        results = pool.map(lambda s: digest(os.path.abspath(args.compiler), s, args.keep), sources)
        made = {os.path.relpath(s, V12): r for s, r in zip(sources, results)}
    with open(args.out, "w") as file:
        json.dump(made, file)
    print(f"{len(made)} programs, {sum('jar' in r for r in made.values())} jars")


def compare(args):
    with open(args.old) as a, open(args.new) as b:
        old, new = json.load(a), json.load(b)
    if old.keys() != new.keys():
        sys.exit("the recordings are of different programs")
    different = [name for name in old if old[name] != new[name]]
    for name in different[:40]:
        a, b = old[name], new[name]
        if "jar" in a and "jar" in b:
            parts = [p for p in sorted(a["parts"].keys() | b["parts"].keys()) if a["parts"].get(p) != b["parts"].get(p)]
            print(f"{name}: {', '.join(parts[:6]) or 'order or times of the entries'}")
        else:
            print(f"{name}: {a.get('refused', 'a jar')[:200]!r} / {b.get('refused', 'a jar')[:200]!r}")
    print(f"{len(old)} programs, {len(different)} different")
    sys.exit(1 if different else 0)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest="command", required=True)
    one = commands.add_parser("record")
    one.add_argument("--compiler", required=True)
    one.add_argument("--out", required=True)
    one.add_argument("--jobs", type=int, default=6)
    one.add_argument("--only", default="", help="programs whose path contains this")
    one.add_argument("--keep", help="a directory to keep the jars in")
    two = commands.add_parser("compare")
    two.add_argument("old")
    two.add_argument("new")
    args = parser.parse_args()
    record(args) if args.command == "record" else compare(args)


if __name__ == "__main__":
    main()
