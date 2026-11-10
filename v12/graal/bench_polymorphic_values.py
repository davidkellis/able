#!/usr/bin/env python3
"""Opaque polymorphic closure field calls versus equivalent native Go."""

import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/polymorphic_values"


def expected(name, count):
    if name not in {"polymorphic_field", "polymorphic_profile"}:
        raise ValueError(name)
    count = max(count, 0)
    value = (count * (count + 1) // 2 if name == "polymorphic_profile" else count * (count - 1) * (count + 1) // 6) & ((1 << 64) - 1)
    return value - (1 << 64) if value >= 1 << 63 else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-polymorphic-input-", dir="/var/tmp"))
    names = ("polymorphic_field", "polymorphic_profile")
    for name in names:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES, bench.COUNTS, bench.EXTRA_COUNTS = view, {name: 1_000_000 for name in names}, {}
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
    report.update(adapter_sha256=bench.digest(__file__), source_view=str(view),
                  retained_directories=retained,
                  oracle="Independent wrapping sums: field n(n-1)(n+1)/6; profile n(n+1)/2; n=max(count,0)",
                  scope="Runtime generic fields share captured accumulators across invocations and alternating inferred i8/bool argument shapes; standalone native Go invokes equivalent captured function fields")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
