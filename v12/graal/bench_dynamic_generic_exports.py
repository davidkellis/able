#!/usr/bin/env python3
"""Compare late generic specialization and open argument guards with native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/dynamic_generic_exports"


def expected(name, count):
    if name not in {"dynamic_generic_exports", "dynamic_generic_open"}:
        raise ValueError(name)
    value = ((max(count, 0) // 2) ** 2) & ((1 << 64) - 1)
    return value - (1 << 64) if value >= (1 << 63) else value


def main():
    view = Path(tempfile.mkdtemp(prefix="able-generic-exports-input-", dir="/var/tmp"))
    for name in ["dynamic_generic_exports", "dynamic_generic_open"]:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS = {"dynamic_generic_exports": 100_000, "dynamic_generic_open": 100_000}
    bench.EXTRA_COUNTS = {}
    bench.expected = expected

    def program(source):
        # Each workload owns a namespace; the provider is separate from both.
        namespace = "bench.generic_open" if "bench.generic_open.{flag}" in source else "bench.generic_native"
        return """fn install()->!i64 {
  provider:=dyn.def_package("bench.generic_provider")!
  provider.def("fn identity<T>(value:T)->T{value}")!
  pkg:=dyn.def_package(NAMESPACE)!
  pkg.def(SOURCE)!
  0_i64
}
fn run(count:i64)->i64 {dynimport PACKAGE.{step};step(count)}
fn main(){}
""".replace("NAMESPACE", json.dumps(namespace)).replace("PACKAGE", namespace).replace("SOURCE", json.dumps(source))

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
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(
        adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        source_view=str(view), retained_directories=retained,
        oracle="Independent signed-i64 wrapping odd-index sum: floor(max(n,0)/2)^2",
        scope="Runtime-defined generic identity in a foreign package, with either known boolean arguments or producer-owned open values; native Go uses its ordinary generic identity",
        performance_qualification="Excluded warmup, all checksums/cohorts and independent JIT review required; normal host activity allowed",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
