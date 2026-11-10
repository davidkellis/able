#!/usr/bin/env python3
"""Measure runtime-defined open result joins against native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/uncontextualized_results"


def expected(name, count):
    if name != "uncontextualized_results":
        raise ValueError(name)
    count = max(count, 0)
    value = ((count // 2) ** 2) & ((1 << 64) - 1)
    return value - (1 << 64) if value >= (1 << 63) else value


def main():
    view = Path(tempfile.mkdtemp(prefix="able-late-results-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "uncontextualized_results.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"uncontextualized_results": 100_000}, {}
    bench.expected = expected

    def program(source):
        return """fn install()->!i64 {
  pkg:=dyn.def_package("bench.late_results")!
  pkg.def(SOURCE)!
  0_i64
}
fn run(count:i64)->i64 {dynimport bench.late_results.{step};step(count)}
fn main(){}
""".replace("SOURCE", json.dumps(source, ensure_ascii=False))

    bench.program = program
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    original_run, original_rmtree = bench.run, shutil.rmtree
    retained = []

    def run(command, **kwargs):
        if "DynamicBench" in command and "-cp" in command:
            jar = Path(command[command.index("-cp") + 1].split(os.pathsep)[0])
            raw = jar.parent / "raw" / jar.stem
            raw.mkdir(parents=True, exist_ok=True)
            command = [command[0], "-Djava.io.tmpdir=" + str(raw), *command[1:]]
        return original_run(command, **kwargs)

    def retain(directory, *args, **kwargs):
        if Path(directory).name.startswith("able-graal-link-bench-"):
            retained.append(str(directory))
            return
        return original_rmtree(directory, *args, **kwargs)

    bench.run, shutil.rmtree = run, retain
    try:
        bench.main()
    finally:
        bench.run, shutil.rmtree = original_run, original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(
        adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        source_view=str(view), retained_directories=retained,
        oracle="Independent signed-i64 wrapping odd-index sum: floor(max(n,0)/2)^2",
        scope="A runtime-defined loop consumes a late-bound boolean through a mixed rescue join, retaining both true and false outcomes; signed-i64 accumulation wraps",
        performance_qualification="Requires excluded warmup, retained checksums, independent cohorts and JIT phase review; normal host activity is permitted",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
