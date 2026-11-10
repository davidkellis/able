#!/usr/bin/env python3
"""Producer-private helper aliases through the existing UFCS/native-Go harness."""

import hashlib
import json
from pathlib import Path
import sys

import bench_producer_ufcs as base

bench = base.bench


def main():
    base.WORKLOAD = "producer_alias"
    base.SOURCES = Path(__file__).resolve().parent / "benchmarks/producer_alias"
    base.main()
    output = Path(sys.argv[sys.argv.index("--output") + 1])
    report = json.loads(output.read_text())
    report.update(
        variant="Transparent and closed generic primitive aliases in the original private helper signature; otherwise the producer-UFCS workload and native Go algorithm are unchanged.",
        variant_adapter_sha256=hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
    )
    output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
