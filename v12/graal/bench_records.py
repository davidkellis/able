"""Checked benchmark records with optional compact warmup summaries."""

import io
import json
import statistics


def summarize(records, samples, checksum, compact=False):
    kept, times, allocations = [], [], []
    warmups, warmup_ns = 0, 0
    for record in records:
        phase = record["phase"]
        if phase in ("warmup", "sample") and record["checksum"] != checksum:
            raise RuntimeError("invalid benchmark checksum in " + phase)
        if phase == "warmup":
            warmups += 1
            warmup_ns += record["ns"]
        if phase == "sample":
            times.append(record["ns"])
            allocations.append(record["allocated_bytes"])
        if not compact or phase != "warmup":
            kept.append(record)
    if len(times) != samples:
        raise RuntimeError("missing or invalid benchmark samples")
    return {
        "records": kept,
        "mean_ns": statistics.mean(times),
        "mean_allocated_bytes": statistics.mean(allocations) if all(n >= 0 for n in allocations) else None,
        "warmup_records": warmups,
        "warmup_total_ns": warmup_ns,
        "warmup_checksum": checksum if warmups else None,
    }


def records(output, samples, checksum, compact=False):
    # Avoid both splitlines() and a second complete list of parsed warmups.
    return summarize((json.loads(line) for line in io.StringIO(output)), samples, checksum, compact)


def merge(processes, samples, checksum):
    rows = (
        dict(record, cohort=process["cohort"])
        for process in processes for record in process["records"]
    )
    measurement = summarize(rows, samples, checksum)
    measurement["warmup_records"] = sum(p["warmup_records"] for p in processes)
    measurement["warmup_total_ns"] = sum(p["warmup_total_ns"] for p in processes)
    measurement["warmup_checksum"] = checksum if measurement["warmup_records"] else None
    measurement["process_mean_ns"] = [p["mean_ns"] for p in processes]
    return measurement
