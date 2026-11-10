#!/usr/bin/env python3
"""Measure stored late-bound indexed values against equivalent native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/dynamic_index_values"


def expected(name, count):
    if name != "dynamic_index_values":
        raise ValueError(name)
    return (count // 4) * 26 + sum((3, 5, 7, 11)[:count % 4])


def main():
    view = Path(tempfile.mkdtemp(prefix="able-dynamic-index-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "dynamic_index_values.able", view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES = view
    bench.COUNTS = {"dynamic_index_values": 1_000_000}
    bench.EXTRA_COUNTS = {}
    bench.expected = expected

    def program(source):
        return """struct CountError;impl Error for CountError {fn message(self:Self)->String {"count out of range"};fn cause(self:Self)->?Error {nil}}
fn install()->!i64 {
  pkg:=dyn.def_package("bench.dynamic")!
  pkg.def(SOURCE)!
  pkg.def(EXTENSION)!
  0_i64
}
fn run(count:i64)->i64 {
  if count < 0_i64 || count > 1000000_i64 {raise CountError}
  dynimport bench.dynamic.{total}
  total(count)
}
fn main(){}
""".replace("SOURCE", json.dumps(source, ensure_ascii=False)).replace(
            "EXTENSION", json.dumps((SOURCES / "extension.able").read_text(), ensure_ascii=False)
        )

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
        oracle="Independent periodic sum: 26*(n//4)+sum([3,5,7,11][:n%4])",
        scope="A runtime-defined Array producer is replaced before warmup; a separate dynamic consumer stores its result, reads through Index and handles returned Errors before native accumulation",
        performance_qualification="Requires independent quiet admission and whole-window monitoring",
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
