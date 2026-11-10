#!/usr/bin/env python3
"""Measure runtime-compiled OS environment access against native Go lookup."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/os_environment"


def expected(name, count):
    if name != "os_environment":
        raise ValueError(name)
    # Independent sum plus one for present and three for absent keys.
    return count * (count - 1) // 2 + (count + 1) // 2 + 3 * (count // 2)


def main():
    view = Path(tempfile.mkdtemp(prefix="able-os-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "os_environment.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"os_environment": 1_000_000}, {}
    bench.expected = expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    os.environ["ABLE_BENCH_OS_PRESENT"] = "present"
    os.environ.pop("ABLE_BENCH_OS_ABSENT", None)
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
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    try:
        bench.main()
    finally:
        shutil.rmtree = original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  source_view=str(view), retained_directories=retained,
                  oracle="Independent closed-form sum oracle",
                  scope="New runtime-compiled environment pilot; preceding 50 workloads retained")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
