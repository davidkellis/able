#!/usr/bin/env python3
"""Check warmed dynamic float literal contexts against native Go and an integer oracle."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/float_context"


def round_even_multiple(value, step):
    quotient, remainder = divmod(value, step)
    if remainder * 2 > step or remainder * 2 == step and quotient % 2:
        quotient += 1
    return quotient * step


def expected(name, count):
    if name != "float_literal_context":
        raise ValueError(name)
    # At 2^24, f32 addition rounds to multiples of two; the next addition
    # crosses 2^25 and rounds to multiples of four. Odd weights prevent rounding errors from cancelling in the checksum.
    # No host floats in this oracle.
    period = [((1 << 24) + round_even_multiple(round_even_multiple(n, 2), 4))
              * (2 * (n % 8) + 1) for n in range(1024)]
    cycles, tail = divmod(count, 1024)
    return count * (count - 1) // 2 + cycles * sum(period) + sum(period[:tail])


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-float-context-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "float_literal_context.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"float_literal_context": 1_000_000}, {}
    bench.expected = expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    original_run = bench.run

    def retain_dynamic_children(command, **kwargs):
        if "DynamicBench" in command and "-cp" in command:
            jar = Path(command[command.index("-cp") + 1].split(os.pathsep)[0])
            raw = jar.parent / "raw" / jar.stem
            raw.mkdir(parents=True, exist_ok=True)
            command = [command[0], "-Djava.io.tmpdir=" + str(raw), *command[1:]]
        return original_run(command, **kwargs)

    bench.run = retain_dynamic_children
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    original_rmtree, retained = shutil.rmtree, []

    def retain(directory, *args, **kwargs):
        if Path(directory).name.startswith("able-graal-link-bench-"):
            retained.append(str(directory))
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
                  oracle="Independent exact integer ties-to-even model with a 1024-step period",
                  scope="Dynamic generic/optional float literal pilot; preceding 43 inputs unchanged")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
