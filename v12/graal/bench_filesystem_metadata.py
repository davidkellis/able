#!/usr/bin/env python3
"""Measure runtime-compiled file metadata operations against native Go stat."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/filesystem_metadata"


def expected(name, count):
    if name != "filesystem_metadata":
        raise ValueError(name)
    return count * (count - 1) // 2 + 17 * count


def main():
    view = Path(tempfile.mkdtemp(prefix="able-fs-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "filesystem_metadata.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    data = view / "metadata-input"
    data.write_bytes(b"abcdefghijklmnopq")
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"filesystem_metadata": 10000}, {}
    bench.expected = expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    os.environ["ABLE_BENCH_FS_PATH"] = str(data)
    original_run, original_rmtree = bench.run, shutil.rmtree
    retained = []

    def run(command, **kwargs):
        if "DynamicBench" in command and "-cp" in command:
            jar = Path(command[command.index("-cp") + 1].split(os.pathsep)[0])
            raw = jar.parent / "raw" / jar.stem
            raw.mkdir(parents=True, exist_ok=True)
            command = [command[0], "--enable-native-access=ALL-UNNAMED",
                       "-Djava.io.tmpdir=" + str(raw), *command[1:]]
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
        bench.run, shutil.rmtree = original_run, original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  source_view=str(view), retained_directories=retained,
                  oracle="Closed-form sum plus fixed 17-byte file metadata",
                  scope="File metadata pilot; preceding 51 workloads retained")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
