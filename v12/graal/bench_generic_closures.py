#!/usr/bin/env python3
"""Warmed typed generic-closure pilot; preserve all earlier benchmark inputs."""

import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/generic_closures"


def expected(name, count):
    if name != "generic_closures":
        raise ValueError(name)
    # Independent closed form for two selected integers, three shared-cell
    # increments and the selected String check over nonnegative bounded inputs.
    cycles, remainder = divmod(count, 17)
    return count * (count - 1) + 6 * count + cycles * 136 + remainder * (remainder - 1) // 2


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-generic-closure-input-", dir="/var/tmp"))
    for source in [SOURCES / "generic_closures.able", ROOT / "benchmarks/dynamic/DynamicBench.java"]:
        shutil.copy2(source, view / source.name)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"generic_closures": 1_000_000}, {}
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
                  oracle="Independent bounded arithmetic closed form",
                  scope="Typed generic-closure pilot; all preceding 40 inputs are unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
