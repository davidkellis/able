#!/usr/bin/env python3
"""Channels, pipe IO and function cleanup versus equivalent native Go."""

import json
import os
from pathlib import Path
import shutil
import sys
import tempfile

import bench_dynamic as bench

ROOT = Path(__file__).resolve().parent
SOURCES = ROOT / "benchmarks/concurrency"


def expected(name, count):
    count = max(count, 0)
    if name in {"channel_buffered", "channel_rendezvous"}:
        value = count * (count - 1) // 2
    elif name == "ensure_cleanup":
        value = count * (count - 1) // 2 + count
    elif name == "pipe_stream":
        full, tail = divmod(count, 251)
        value = full * 251 * 250 // 2 + tail * (tail - 1) // 2
    else:
        raise ValueError(name)
    value &= (1 << 64) - 1
    return value - (1 << 64) if value >= 1 << 63 else value


def main():
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    view = Path(tempfile.mkdtemp(prefix="able-concurrency-input-", dir=os.environ.get("ABLEGRAAL_BENCH_TMPDIR", "/var/tmp")))
    names = ("channel_buffered", "channel_rendezvous", "pipe_stream", "ensure_cleanup")
    for name in names:
        shutil.copy2(SOURCES / (name + ".able"), view)
    shutil.copy2(ROOT / "benchmarks/dynamic/DynamicBench.java", view)
    bench.SOURCES, bench.COUNTS, bench.EXTRA_COUNTS = view, {"channel_buffered": 65_536, "channel_rendezvous": 2_048, "pipe_stream": 65_536, "ensure_cleanup": 1_000}, {}
    bench.program, bench.expected = lambda source: source, expected
    os.environ["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if "--go-source-root" not in sys.argv:
        sys.argv += ["--go-source-root", str(ROOT / "benchmarks/cleanup_direct")]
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
        Path(str(output) + ".scratch.json").write_text(json.dumps(dict(
            source_view=str(view), retained_directories=retained), indent=2) + "\n")
    report = json.loads(output.read_text())
    report.update(adapter_sha256=bench.digest(__file__), source_view=str(view),
                  retained_directories=retained,
                  oracle="Independent wrapping n(n-1)/2 for channels; sum(i mod 251) for pipe bytes; sum(i)+count for successful function cleanup",
                  scope="Real spawned producers, channel blocking and joins; pipe allocation, host IO and complete EOF drain are timed. Native Go uses direct goroutines, channels, os.Pipe and io.ReadAll; cleanup uses a directly inlinable native helper for the non-panicking successful body.")
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
