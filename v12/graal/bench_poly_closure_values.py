#!/usr/bin/env python3
"""Warmed typed polymorphic-closure-value pilot; preserve all earlier benchmark inputs."""

import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/poly_closure_values"


def expected(name, count):
    if name != "poly_closure_values":
        raise ValueError(name)
    # Each step returns 3*n + n%17 + 8, plus 2 for odd n. This oracle
    # contains no closures and is independent of both language implementations.
    cycles, remainder = divmod(count, 17)
    return (3 * count * (count - 1) // 2 + 8 * count + 2 * (count // 2)
            + cycles * 136 + remainder * (remainder - 1) // 2)


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-polymorphic-closure-value-input-", dir="/var/tmp"))
    for source in [SOURCES / "poly_closure_values.able", ROOT / "benchmarks/dynamic/DynamicBench.java"]:
        shutil.copy2(source, view / source.name)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"poly_closure_values": 1_000_000}, {}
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
                  scope="Typed polymorphic-closure-value pilot; all preceding 41 inputs are unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
