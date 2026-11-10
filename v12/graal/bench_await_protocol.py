#!/usr/bin/env python3
"""Warmed general await protocol pilot; retain excluded warmups and native select controls."""

import hashlib
import importlib.util
import json
import os
from pathlib import Path
import shutil
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/await_protocol"


def expected(name, count):
    if name != "await_protocol":
        raise ValueError(name)
    # Even n returns n+1 after a receive; odd n returns n+2 through default.
    return count * (count - 1) // 2 + count + count // 2


def main():
    spec = importlib.util.spec_from_file_location("dynamic_bench", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    view = Path(tempfile.mkdtemp(prefix="able-await-protocol-input-", dir="/var/tmp"))
    for source in [SOURCES / "await_protocol.able"]:
        shutil.copy2(source, view / source.name)
    harness = (SOURCES / "AwaitBench.java").read_text().replace("AwaitBench", "DynamicBench")
    (view / "DynamicBench.java").write_text(harness)
    bench.SOURCES = view
    bench.COUNTS, bench.EXTRA_COUNTS = {"await_protocol": 10_000}, {}
    bench.expected = expected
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
                  scope="General await protocol pilot; all preceding 42 workload inputs remain unchanged")
    routes = {}
    for directory in retained:
        for jar in Path(directory).glob("await_protocol-*.jar"):
            with zipfile.ZipFile(jar) as archive:
                adapters = [name for name in archive.namelist()
                            if name.startswith(("able/prog/AwaitSource_", "able/prog/AwaitNative_"))]
            routes[jar.stem] = {"jar": str(jar), "canonical_adapters": adapters,
                                "route": "loaded" if adapters else "prototype"}
    report["compiler_import_routes"] = routes
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
