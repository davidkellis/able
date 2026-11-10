#!/usr/bin/env python3
"""Measure typed mixed-scalar dynamic calls with an independent integer oracle."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile


ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/dynamic_scalars"


def expected(name, count):
    if name != "dynamic_scalar_context":
        raise ValueError(name)
    # All floats are exact on these bounded inputs. Model the result entirely
    # with integers, independently of both the Able and Go implementations.
    period = [(n if n % 2 == 0 else -n) + (4 if n % 2 == 0 else 3)
              for n in range(1024)]
    cycles, tail = divmod(count, 1024)
    return count * (count - 1) + cycles * sum(period) + sum(period[:tail])


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-dynamic-scalar-input-", dir="/var/tmp"))
    for source in [SOURCES / "dynamic_scalar_context.able", SOURCES / "helpers.able",
                   ROOT / "benchmarks/dynamic/DynamicBench.java"]:
        shutil.copy2(source, view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"dynamic_scalar_context": 1_000_000}, {}
    bench.expected = expected
    original_program = bench.program
    helper = (SOURCES / "helpers.able").read_text()

    def program(source):
        original = original_program(source)
        marker = "fn install() -> !i64 {\n"
        if original.count(marker) != 1:
            raise ValueError("dynamic harness install entry changed")
        setup = ('  helpers:=dyn.def_package("bench.scalar_helpers")!\n'
                 '  helpers.def(' + json.dumps(helper, ensure_ascii=False) + ')!\n')
        return original.replace(marker, marker + setup, 1)

    bench.program = program
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    original_run, original_rmtree = bench.run, shutil.rmtree
    retained = []

    def retain_dynamic_children(command, **kwargs):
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

    bench.run, shutil.rmtree = retain_dynamic_children, retain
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
                  oracle="Exact integer 1024-step period; no host floating-point oracle",
                  scope="Separate typed mixed-scalar pilot; preceding 44 workloads are unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
