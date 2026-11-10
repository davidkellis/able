#!/usr/bin/env python3
"""Measure checked native and open indexed assignments against native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/index_assignments"


def expected(name, count):
    if name != "index_assignments":
        raise ValueError(name)
    return 4 * count



def main():
    view = Path(tempfile.mkdtemp(prefix="able-checked-assignments-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "index_assignments.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    shutil.copy2(SOURCES / "extension.able", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"index_assignments": 10_000}, {}
    bench.expected = expected
    extension = (SOURCES / "extension.able").read_text()
    def program(source):
        return """fn install()->!i64 {
  pkg:=dyn.def_package("bench.fields")!
  pkg.def(INITIAL)!
  pkg.def(EXTENSION)!
  0_i64
}
fn run(n:i64)->i64 {dynimport bench.fields.{step};step(n)}
fn main(){}
""".replace("INITIAL", json.dumps(source, ensure_ascii=False)).replace("EXTENSION", json.dumps(extension, ensure_ascii=False))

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
        source_view=str(view),
        retained_directories=retained,
        oracle="Independent native checked slice assignments, bounds reads and counter loops",
        scope="Known and open indexed receivers reject String writes without storing and perform matched successful increments; conversions and bounds retain their failure channels",
        performance_qualification="Normal-host policy; warmed phase and compiler identity must be reviewed independently",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
