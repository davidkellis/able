#!/usr/bin/env python3
"""Measure runtime-defined generic-callable-field priority with method fallback with matched native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/dynamic_generic_collision"


def expected(name, count):
    if name != "dynamic_generic_collision":
        raise ValueError(name)
    absent = (count + 7) // 8
    return count * (count - 1) // 2 + 7 * count - 14 * absent


def main():
    view = Path(tempfile.mkdtemp(prefix="able-callable-collision-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "dynamic_generic_collision.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"dynamic_generic_collision": 1_000_000}, {}
    bench.expected = expected
    original_program = bench.program

    def program(source):
        # This workload is runtime-defined. Keep its definition text in the
        # installer, without adding an unused statically checked duplicate.
        full = original_program(source)
        if not full.startswith(source + "\n"):
            raise ValueError("unexpected dynamic benchmark bootstrap")
        entry = full[len(source):]
        if json.dumps(source, ensure_ascii=False) not in entry:
            raise ValueError("runtime definition changed")
        return entry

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
        oracle="Independent sum of n+7 for generic callable fields and n-7 for every eighth missing field",
        scope="Supplemental runtime-generated field/method selection workload; preceding 66 workloads unchanged",
        performance_qualification="Requires independent quiet admission and whole-window monitoring",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
