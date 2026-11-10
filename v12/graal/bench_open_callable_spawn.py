#!/usr/bin/env python3
"""Measure dynamically obtained callable spawn/join against native Go goroutines."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/open_callable_spawn"


def expected(name, count):
    if name != "open_callable_spawn":
        raise ValueError(name)
    return max(count, 0) * (max(count, 0) + 1) // 2



def main():
    view = Path(tempfile.mkdtemp(prefix="able-open-spawn-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "open_callable_spawn.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    shutil.copy2(SOURCES / "extension.able", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"open_callable_spawn": 100}, {}
    bench.expected = expected
    extension = (SOURCES / "extension.able").read_text()
    def program(source):
        return """fn install()->!i64 {
  producer:=dyn.def_package("bench.spawn.producer")!
  producer.def(INITIAL)!
  pkg:=dyn.def_package("bench.fields")!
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
        oracle="Independent native Go function-value calls in goroutines, channel completion and summation",
        scope="A dynamically obtained callable is prepared in the caller, spawned on a virtual thread, and joined; native Go snapshots the function and argument before goroutine submission",
        performance_qualification="Normal-host policy; warmed phase and compiler identity must be reviewed independently",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
