#!/usr/bin/env python3
"""Recursive sorting pilot using the existing warmed dynamic-call protocol.

The 39 earlier inputs remain unchanged. Python's sorted() supplies an independent
order-sensitive oracle; both measured programs use the same in-place quicksort.
"""

import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/recursive"


def expected(name, count):
    if name != "recursive_quicksort":
        raise ValueError(name)
    total = 0
    for seed in range(count):
        value, values = seed % 10007, []
        for _ in range(64):
            value = (value * 73 + 19) % 10007
            values.append(value)
        checksum = 0
        for value in sorted(values):
            checksum = (checksum * 131 + value) % 1000000007
        total += checksum
    return total


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-recursive-input-", dir="/var/tmp"))
    for source in [SOURCES / "recursive_quicksort.able", ROOT / "benchmarks/dynamic/DynamicBench.java"]:
        shutil.copy2(source, view / source.name)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"recursive_quicksort": 1000}, {}
    bench.expected = expected
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    # Preserve artifacts and raw measurements, just as the preceding corpus does.
    original_rmtree = shutil.rmtree
    retained = []

    def retain(directory, *args, **kwargs):
        path = Path(directory)
        if path.name.startswith("able-graal-link-bench-"):
            retained.append(str(path))
            return
        return original_rmtree(directory, *args, **kwargs)

    shutil.rmtree = retain
    try:
        bench.main()
    finally:
        shutil.rmtree = original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  source_view=str(view), retained_directories=retained,
                  oracle="Python sorted plus order-sensitive polynomial hash",
                  scope="Recursive in-place sorting pilot; the preceding 39 inputs are unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
