#!/usr/bin/env python3
"""Late producer-owned generic interface overrides versus standalone native Go."""

import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/late_captured_generics"


def expected(name, count):
    if name not in {"captured_override", "merged_override", "static_dependency"}:
        raise ValueError(name)
    count = max(count, 0)
    value = (7 * count + (count - 1) * count * (count + 1) * (count + 2) // 24 + 7 + (count - 1) * count * (count + 1) // 6) & ((1 << 64) - 1)
    return value - (1 << 64) if value >= 1 << 63 else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-scoped-member-input-", dir="/var/tmp"))
    names = ["captured_override", "merged_override", "static_dependency"]
    for name in names:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES, bench.COUNTS, bench.EXTRA_COUNTS = view, dict.fromkeys(names, 1_000), {}
    bench.program, bench.expected = lambda source: source, expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    sys.argv += ["--able-source-root", str(SOURCES / "modules/captured_bench")]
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
                  oracle="Wrapping sum of successive prefix sums plus mutable receiver; n>=0: 7*n+(n-1)*n*(n+1)*(n+2)/24+7+(n-1)*n*(n+1)/6",
                  scope="Late generic override body uses original private helper, typed namespace cell and mutable receiver; consumer creation and specialization are excluded initial warmup. Native Go uses an ordinary interface over the same scalar state, with the same loop and reset; normal Go optimization is enabled.")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
