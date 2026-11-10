#!/usr/bin/env python3
"""Imported function capture and native task preparation versus Go goroutines."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/imported_spawn"


def expected(name, count):
    count = max(count, 0)
    if name == "imported_spawn_call":
        value = count * (count + 1) // 2
    elif name in {"imported_spawn_generic", "imported_spawn_open"}:
        value = count * (count - 1) // 2
    else:
        raise ValueError(name)
    value &= (1 << 64) - 1
    return value - (1 << 64) if value >= (1 << 63) else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-imported-spawn-input-", dir="/var/tmp"))
    scratch = Path(str(output) + ".scratch.json")
    scratch.write_text(json.dumps(dict(source_view=str(view), retained_directories=[]), indent=2) + "\n")
    names = ["imported_spawn_call", "imported_spawn_generic", "imported_spawn_open"]
    for name in names:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS = dict(zip(names, [128, 100_000, 100_000]))
    bench.EXTRA_COUNTS = {}
    bench.expected = expected

    def program(source):
        return """fn install()->!i64 {
  provider:=dyn.def_package("bench.spawn_provider")!
  provider.def(PROVIDER)!
  pkg:=dyn.def_package("bench.spawn_consumer")!
  pkg.def(SOURCE)!
  0_i64
}
fn run(count:i64)->i64 {dynimport bench.spawn_consumer.{step};step(count)}
fn main(){}
""".replace("PROVIDER", json.dumps((SOURCES / "provider.able").read_text())).replace("SOURCE", json.dumps(source))

    bench.program = program
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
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
    try:
        bench.main()
    finally:
        bench.run, shutil.rmtree = original_run, original_rmtree
        scratch.write_text(json.dumps(dict(source_view=str(view), retained_directories=retained), indent=2) + "\n")
    report = json.loads(output.read_text())
    report.update(
        adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        provider_source_sha256=hashlib.sha256((SOURCES / "provider.able").read_bytes()).hexdigest(),
        source_view=str(view), retained_directories=retained,
        oracle="Independent wrapping i64 triangular sums: n(n+1)/2 for call and n(n-1)/2 for generic/open, n=max(count,0)",
        scope="Foreign imported prepared tasks, with small primitive roundtrips or a generic loop on ordinary virtual tasks; native Go uses goroutines/channels and its generic function",
        performance_qualification="Excluded warmup, all checksums/cohorts and independent JIT review required; normal host activity allowed",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
