#!/usr/bin/env python3
"""An explicit generic nullable tail on each stable dynamic call versus native Go."""

import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/explicit_nullable_calls"


def expected(name, count):
    if name not in {"explicit_nullable_tail_call"}:
        raise ValueError(name)
    count = max(count, 0)
    value = count * (count - 1) // 2 & ((1 << 64) - 1)
    return value - (1 << 64) if value >= 1 << 63 else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-explicit-nullable-tail-input-", dir="/var/tmp"))
    names = ["explicit_nullable_tail_call"]
    for name in names:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES, bench.COUNTS, bench.EXTRA_COUNTS = view, dict.fromkeys(names, 100_000), {}
    bench.program, bench.expected = lambda source: source, expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    original_run, original_rmtree = bench.run, shutil.rmtree
    retained = []

    def run(command, **kwargs):
        if "-o" in command and command[-1].endswith(".able"):
            source = Path(command[-1])
            isolated = source.parent / source.stem / source.name
            isolated.parent.mkdir(exist_ok=True)
            source.replace(isolated)
            command = [*command[:-1], str(isolated)]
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
        Path(str(output) + ".scratch.json").write_text(json.dumps(dict(
            source_view=str(view), retained_directories=retained), indent=2) + "\n")
    report = json.loads(output.read_text())
    report.update(adapter_sha256=bench.digest(__file__), source_view=str(view), retained_directories=retained,
                  oracle="Independent wrapping triangular sum n(n-1)/2, n=max(count,0)",
                  scope="Every loop iteration calls a stable dynamic function with an explicit generic !nil tail omitted; native Go supplies nil explicitly")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
