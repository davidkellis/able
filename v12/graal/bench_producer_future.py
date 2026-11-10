#!/usr/bin/env python3
"""Private Future handoff and original scalar helpers versus handwritten native Go."""

import hashlib
import json
from pathlib import Path
import sys

import bench_producer_ufcs as base

bench = base.bench


def main():
    base.WORKLOAD = "producer_future"
    base.SOURCES = Path(__file__).resolve().parent / "benchmarks/producer_future"
    base.main()
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(
        variant="One independent task receives a count through an unbuffered channel. An imported default retains its pending Future through its original private helper before the send, then joins it and runs the existing wrapping counter/helper loop. Native Go uses direct goroutine/channel helpers and the same arithmetic. This mixed workload does not isolate Future-call cost.",
        variant_adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
