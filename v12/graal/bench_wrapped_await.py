#!/usr/bin/env python3
"""Measure runtime-defined await callback wrappers against ordinary native Go channels."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile
import zipfile
import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/wrapped_await"


def expected(name, count):
    if name != "wrapped_await":
        raise ValueError(name)
    return count * (count - 1) // 2 + 7 * count


def main():
    view = Path(tempfile.mkdtemp(prefix="able-await-protocol-input-", dir="/var/tmp"))
    for source in [SOURCES / "wrapped_await.able"]:
        shutil.copy2(source, view / source.name)
    harness = (SOURCES / "AwaitBench.java").read_text().replace("AwaitBench", "DynamicBench")
    (view / "DynamicBench.java").write_text(harness)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"wrapped_await": 1_000}, {}
    bench.expected = expected

    def program(source):
        return """fn install()->!i64 {
  pkg:=dyn.def_package("bench.dynamic")!
  pkg.def(SOURCE)!
  0_i64
}
fn run(count:i64)->i64 {
  dynimport bench.dynamic.{step}
  sum:=0_i64;index:=0_i64
  while index < count {sum+=step(index);index+=1_i64}
  sum
}
fn main(){}
""".replace("SOURCE", json.dumps(source, ensure_ascii=False))

    bench.program = program
    # Entries and runtime definitions are isolated source roots. Loading the
    # surrounding checkout would traverse unrelated archival workspaces.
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
    # Preserve artifacts and raw measurements, just as the preceding corpus does.
    original_rmtree = shutil.rmtree
    retained = []

    def retain(directory, *args, **kwargs):
        path = Path(directory)
        if path.name.startswith("able-graal-link-bench-"):
            retained.append(str(path))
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
                  oracle="Independent bounded arithmetic closed form",
                  scope="A runtime-defined wrapper supplies receive callback input context while retaining native i64 results",
                  performance_qualification="Excluded warmup, paired cohorts and recursive JIT phase review are required; normal background activity is permitted")
    routes = {}
    for directory in retained:
        for jar in Path(directory).glob("wrapped_await-*.jar"):
            with zipfile.ZipFile(jar) as archive:
                adapters = [name for name in archive.namelist()
                            if name.startswith(("able/prog/AwaitSource_", "able/prog/AwaitNative_"))]
            routes[jar.stem] = {"jar": str(jar), "canonical_adapters": adapters,
                                "route": "loaded" if adapters else "prototype"}
    report["compiler_import_routes"] = routes
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
