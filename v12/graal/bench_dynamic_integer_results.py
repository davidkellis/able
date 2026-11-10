#!/usr/bin/env python3
"""Measure typed dynamic integer formatting against equivalent native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/dynamic_integer_results"


def expected(name, count):
    if name != "dynamic_integer_results":
        raise ValueError(name)
    digits, lower, width = int(count > 0), 1, 1
    while lower < count:
        digits += (min(count, lower * 10) - lower) * width
        lower, width = lower * 10, width + 1
    return count * (count - 1) // 2 + digits


def main():
    view = Path(tempfile.mkdtemp(prefix="able-integer-results-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "dynamic_integer_results.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"dynamic_integer_results": 1000000}, {}
    bench.expected = expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    original_program, original_run, original_rmtree = bench.program, bench.run, shutil.rmtree
    retained = []

    def program(source):
        return original_program(source).replace(
            "fn install() -> !i64 {\n",
            'fn install() -> !i64 {\n  values:=dyn.def_package("bench.width")!\n'
            '  values.def("fn value(n:i64)->i32 {n as i32}")!\n', 1)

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

    bench.program, bench.run, shutil.rmtree = program, run, retain
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    try:
        bench.main()
    finally:
        bench.program, bench.run, shutil.rmtree = original_program, original_run, original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  source_view=str(view), retained_directories=retained,
                  oracle="Closed-form sum and decimal digit counts",
                  scope="Runtime-defined i32 result formatting; preceding 52 workloads retained")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
