#!/usr/bin/env python3
"""Measure typed calls through a foreign nominal interface with nominal arguments and results against native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/foreign_nominal_arguments"


def expected(name, count):
    if name != "foreign_nominal_arguments":
        raise ValueError(name)
    cycles, tail = divmod(count, 3)
    return 9 * cycles * (cycles - 1) // 2 + 4 * cycles + (3 * cycles if tail else 0) + (3 * cycles + 1 if tail == 2 else 0)


def main():
    view = Path(tempfile.mkdtemp(prefix="able-foreign-nominal-input-", dir="/var/tmp"))
    for name in ("foreign_nominal_arguments.able", "defs.able", "package.yml"):
        shutil.copy2(SOURCES / name, view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"foreign_nominal_arguments": 1_000_000}, {}
    bench.expected, bench.program = expected, lambda source: source
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    original_run, original_rmtree = bench.run, shutil.rmtree
    retained = []

    def run(command, **kwargs):
        if "-o" in command and str(command[-1]).endswith("main.able"):
            directory = Path(command[-1]).parent
            for name in ("defs.able", "package.yml"):
                shutil.copy2(view / name, directory)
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
        oracle="Independent sums of cumulative 0,1,2 increments, in complete triples plus a tail",
        scope="Foreign producer object, checked adaptation, shared mutable nominal arguments and results; preceding 71 workloads retained",
        performance_qualification="Requires independent quiet admission and whole-window monitoring",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
