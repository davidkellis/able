#!/usr/bin/env python3
"""Imported defaults use original private primitive helpers through UFCS versus native Go."""

import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/producer_ufcs"
WORKLOAD = "producer_ufcs"


def expected(name, count):
    if name != WORKLOAD:
        raise ValueError(name)
    count = max(count, 0)
    value = (count * count * (count + 1) // 2) & ((1 << 64) - 1)
    return value - (1 << 64) if value >= 1 << 63 else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-producer-default-input-", dir="/var/tmp"))
    names = (WORKLOAD,)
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
    isolated_inputs = {}

    def run(command, **kwargs):
        if "-o" in command and command[-1].endswith(".able"):
            source = Path(command[-1])
            isolated = isolated_inputs.get(source)
            if isolated is None:
                isolated = source.parent / source.stem / source.name
                isolated.parent.mkdir(exist_ok=True)
                source.replace(isolated)
                isolated_inputs[source] = isolated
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
                  oracle="Independent wrapping sum n*n*(n+1)/2; n=max(count,0)",
                  scope="A runtime-defined consumer implements an imported interface whose default calls its producer-private primitive helper. Each measured iteration calls that default and its private UFCS helper and updates the counter; native Go directly calls the equivalent helper and concrete methods. Definition and warmup are recorded separately. This is a narrow workload; no application-wide target is established.")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
