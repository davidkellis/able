#!/usr/bin/env python3
"""Measure source-backed scalar imports using the preceding mixed-scalar oracle/control."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench
import bench_dynamic_scalars as scalar


ROOT = Path(__file__).resolve().parent
PACKAGES = ROOT / "benchmarks/source_packages"


def main():
    view = Path(tempfile.mkdtemp(prefix="able-source-package-input-", dir="/var/tmp"))
    for source in [scalar.SOURCES / "dynamic_scalar_context.able",
                   ROOT / "benchmarks/dynamic/DynamicBench.java"]:
        shutil.copy2(source, view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"dynamic_scalar_context": 1_000_000}, {}
    bench.expected = scalar.expected
    original_program = bench.program

    def program(source):
        original = original_program(source)
        marker = "fn install() -> !i64 {\n"
        if original.count(marker) != 1:
            raise ValueError("dynamic harness install entry changed")
        # Force the source lookup/compilation/link before excluded warmups start.
        setup = ('  dynimport bench.scalar_helpers.{project}\n'
                 '  project("warm",true,1.0_f32,1.0_f64)\n')
        return original.replace(marker, marker + setup, 1)

    bench.program = program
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
    sys.argv += ["--able-source-root", str(PACKAGES)]
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(scalar.SOURCES)]
    try:
        bench.main()
    finally:
        shutil.rmtree = original_rmtree
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
                  source_view=str(view), retained_directories=retained,
                  source_package_sha256={str(p): hashlib.sha256(p.read_bytes()).hexdigest()
                                         for p in sorted(PACKAGES.rglob("*")) if p.is_file()},
                  oracle="Unchanged exact integer 1024-step mixed-scalar oracle",
                  scope="Separate source-backed helper variant; preceding 45 workloads unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
