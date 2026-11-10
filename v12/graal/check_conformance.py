#!/usr/bin/env python3
"""Run the existing v12 exec corpus on the JVM, retaining every failure.

Passing this corpus is necessary, but does not establish full spec coverage.
The report inventories every numbered spec heading, including untested ones.
"""

import argparse
import collections
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parents[2]
FIXTURES = ROOT / "v12/fixtures/exec"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def invoke(command, cwd, env, timeout):
    started = time.monotonic()
    try:
        process = subprocess.run(command, cwd=cwd, env=env, capture_output=True,
                                 text=True, timeout=timeout)
        return {"exit": process.returncode, "stdout": process.stdout,
                "stderr": process.stderr, "seconds": time.monotonic() - started}
    except subprocess.TimeoutExpired as exc:
        def decoded(value):
            return value.decode(errors="replace") if isinstance(value, bytes) else value or ""
        return {"exit": None, "stdout": decoded(exc.stdout),
                "stderr": decoded(exc.stderr), "seconds": time.monotonic() - started,
                "timeout": True}


def execution_matches(executed, expected):
    # As in the Go fixture harness, omission leaves a stream unchecked;
    # an explicit empty array asserts that it produced no lines.
    return (executed["exit"] == expected.get("exit", 0) and
            all(expected.get(stream) is None or
                executed[stream].splitlines() == expected[stream]
                for stream in ("stdout", "stderr")))


def check_fixture(path, compiler, java, directory, timeout, compile_only, runs=1):
    manifest = json.loads(path.read_text())
    expected = manifest["expect"]
    entry = path.parent / "main.able"
    result = {"fixture": "exec/" + path.parent.name, "expect": expected,
              "source_sha256": {str(p.relative_to(ROOT)): digest(p)
                                for p in sorted(path.parent.rglob("*")) if p.is_file()}}
    # Match the Go exec harness: each fixture supplies its source root and any
    # explicit env roots; the repository CWD contains archived language sources.
    env = dict(os.environ, ABLEGRAAL=str(compiler), ABLE_SOURCE_ROOT_ONLY="1")
    for key, value in manifest.get("env", {}).items():
        if key in ("ABLE_PATH", "ABLE_MODULE_PATHS"):
            value = os.pathsep.join(str((path.parent / part).resolve())
                                   for part in value.split(os.pathsep))
        env[key] = value
    jar = directory / (path.parent.name + ".jar")
    compiled = invoke([str(compiler), "-o", str(jar), str(entry)], ROOT, env, timeout)
    result["compile"] = compiled
    if compiled.get("timeout"):
        result["status"] = "compile_timeout"
    elif expected.get("typecheckDiagnostics"):
        # An unsupported lowering rejection never proves the expected diagnostic.
        result["status"] = "diagnostic_unverified"
    elif compiled["exit"] != 0:
        result["status"] = "compile_error"
    elif compile_only:
        result["status"] = "execution_unverified"
    else:
        # Match Go's exec_fixtures source lane: imports load dependencies.
        # Explicit manifest.setup evaluation belongs to its AST/module.json lane.
        executions = [invoke([str(java), "-jar", str(jar)], ROOT, env, timeout)
                      for _ in range(runs)]
        result["run"] = executions[0]
        if runs > 1:
            result["runs"] = executions
        matches = all(execution_matches(executed, expected) for executed in executions)
        result["status"] = ("runtime_timeout" if any(r.get("timeout") for r in executions) else
                            "pass" if matches else "output_mismatch")
    jar.unlink(missing_ok=True)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", required=True, type=Path)
    parser.add_argument("--java", type=Path, default=Path.home() /
                        ".sdkman/candidates/java/current/bin/java")
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--filter", default="")
    parser.add_argument("--timeout", type=float, default=20)
    parser.add_argument("--compile-only", action="store_true")
    parser.add_argument("--runs", type=int, default=1,
                        help="independent executions per compiled fixture; all must match")
    args = parser.parse_args()
    compiler, java = args.compiler.resolve(), args.java.resolve()
    compiler_digest = digest(compiler)
    if not 0 < args.timeout < 60:
        parser.error("--timeout must be greater than zero and below 60 seconds")
    if args.runs < 1:
        parser.error("--runs must be at least one")
    paths = sorted(FIXTURES.glob("*/manifest.json"))
    selected = [path for path in paths if args.filter in path.parent.name]
    if not selected:
        parser.error("no fixtures selected")
    records = []
    with tempfile.TemporaryDirectory(prefix="able-graal-conformance-", dir="/var/tmp") as tmp:
        for path in selected:
            result = check_fixture(path, compiler, java, Path(tmp), args.timeout, args.compile_only, args.runs)
            records.append(result)
            print(f"{result['status']}: {result['fixture']}", flush=True)
    index = json.loads((FIXTURES / "coverage-index.json").read_text())
    by_fixture = {entry["id"]: entry.get("spec_sections", []) for entry in index}
    headings = []
    spec = ROOT / "spec/full_spec_v12.md"
    for line, text in enumerate(spec.read_text().splitlines(), 1):
        match = re.match(r"^#{1,6}\s+(\d+(?:\.\d+)*)(?:\.|\s)\s*(.*)", text)
        if not match:
            continue
        section, title = match.groups()
        related = [r for r in records if any(s == section or s.startswith(section + ".")
                   for s in by_fixture.get(r["fixture"], []))]
        headings.append({"section": section, "title": title, "line": line,
                         "review": "unverified", "related_fixtures": len(related),
                         "passing_related_fixtures": sum(r["status"] == "pass" for r in related)})
    if digest(compiler) != compiler_digest:
        raise RuntimeError("compiler changed during conformance run; discard mixed results")
    report = {"schema": 1, "compiler": str(compiler), "compiler_sha256": compiler_digest,
              "harness_sha256": digest(Path(__file__)),
              "java": str(java), "spec_sha256": digest(spec), "spec_headings": headings,
              "selected_fixtures": len(selected), "available_fixtures": len(paths),
              "runs_per_fixture": args.runs,
              "counts": dict(collections.Counter(r["status"] for r in records)),
              "corpus_passed": len(selected) == len(paths) and
                               all(r["status"] == "pass" for r in records),
              "full_spec_conformance_established": False,
              "fixtures": records}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report["counts"], sort_keys=True))
    return 0 if report["corpus_passed"] else 1


if __name__ == "__main__":
    sys.exit(main())
