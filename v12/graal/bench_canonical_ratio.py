#!/usr/bin/env python3
"""Measure canonical shared-source Ratio operators against native Go."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile
from fractions import Fraction


ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/canonical_ratio"


def expected(name, count):
    if name != "canonical_ratio":
        raise ValueError(name)
    checksum = 0
    for n in range(count):
        result = (Fraction(n % 127 + 1, 3) + Fraction(n % 89 + 1, 5)) * Fraction(3, 7)
        checksum += result.numerator + result.denominator
    return checksum


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-canonical-ratio-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "canonical_ratio.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"canonical_ratio": 10_000}, {}
    bench.expected = expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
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
                  oracle="Independent exact Python Fraction model over every input",
                  scope="Additional canonical-source Ratio workload; preceding 56 inputs retained")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
