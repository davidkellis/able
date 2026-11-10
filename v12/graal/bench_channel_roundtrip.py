#!/usr/bin/env python3
"""Measure a fresh buffered channel round trip against equivalent native Go."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile
import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/channel_roundtrip"


def expected(name, count):
    if name != "channel_roundtrip":
        raise ValueError(name)
    return max(count, 0) * (max(count, 0)-1) // 2


def main():
    view = Path(tempfile.mkdtemp(prefix="able-channel-roundtrip-input-", dir="/var/tmp"))
    shutil.copy2(SOURCES / "channel_roundtrip.able", view / "channel_roundtrip.able")
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view / "DynamicBench.java")
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"channel_roundtrip": 1000}, {}
    bench.expected = expected

    def program(source):
        return """fn install()->!i64 {
  pkg:=dyn.def_package("bench.dynamic")!
  pkg.def(SOURCE)!
  0_i64
}
fn run(count:i64)->i64 {
  dynimport bench.dynamic.{step}
  step(count)
}
fn main(){}
""".replace("SOURCE", json.dumps(source, ensure_ascii=False))

    bench.program = program
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    original_run = bench.run

    def run_with_raw_artifacts(command, **kwargs):
        if "DynamicBench" in command and "-cp" in command:
            jar = Path(command[command.index("-cp") + 1].split(os.pathsep)[0])
            raw = jar.parent / "raw" / jar.stem
            raw.mkdir(parents=True, exist_ok=True)
            command = [command[0], "-Djava.io.tmpdir=" + str(raw), *command[1:]]
        return original_run(command, **kwargs)

    bench.run = run_with_raw_artifacts
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(SOURCES)]
    original_rmtree = shutil.rmtree
    retained = []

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
                  source_root_only=True,
                  oracle="Sum of indices 0<=index<count: n*(n-1)/2, n=max(count,0)",
                  scope="Fresh local buffered channel with nullable constructor context, typed send/receive and wrapping accumulation; native Go uses the same capacity, work and closed-read check",
                  performance_qualification="Excluded warmup, paired cohorts and recursive JIT phase review required; normal background activity permitted")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
