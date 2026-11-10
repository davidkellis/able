#!/usr/bin/env python3
"""Measure the complete dynamic pilot corpus without losing failed workloads.

Each row uses the existing sources, native controls, oracle and timing harness.
Launch/compilation and recorded warmups remain outside the steady-state score.
This corpus is performance evidence, not a full language-conformance claim.
"""

import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import sys
import tempfile
import time
from datetime import datetime, timezone


ROOT = Path(__file__).resolve().parent
EXTRA = {
    "recursive_quicksort": "bench_recursive.py",
    "generic_closures": "bench_generic_closures.py",
    "poly_closure_values": "bench_poly_closure_values.py",
    "await_protocol": "bench_await_protocol.py",
    "float_literal_context": "bench_float_context.py",
}
MODULE_ROOT = ROOT / "benchmarks/dynamic/module_sources"


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def workloads():
    spec = importlib.util.spec_from_file_location("frontier_dynamic", ROOT / "bench_dynamic.py")
    bench = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(bench)
    return {name: "bench_dynamic.py" for name in bench.COUNTS | bench.EXTRA_COUNTS} | EXTRA


def child(adapter, arguments):
    """Retain parent artifacts and runtime-generated child JARs for every adapter."""
    original_run, original_rmtree = subprocess.run, shutil.rmtree
    original_mkdtemp = tempfile.mkdtemp
    retained, raw_directories = [], set()

    def mkdtemp(*args, **kwargs):
        directory = original_mkdtemp(*args, **kwargs)
        if Path(directory).name.startswith("able-"):
            retained.append(directory)
        return directory

    def run(command, *args, **kwargs):
        if isinstance(command, (list, tuple)) and "DynamicBench" in command and "-cp" in command:
            command = list(command)
            temporary = next((arg.split("=", 1)[1] for arg in command
                              if arg.startswith("-Djava.io.tmpdir=")), None)
            if temporary is None:
                jar = Path(command[command.index("-cp") + 1].split(os.pathsep)[0])
                temporary = str(jar.parent / "raw" / jar.stem)
                Path(temporary).mkdir(parents=True, exist_ok=True)
                command.insert(1, "-Djava.io.tmpdir=" + temporary)
            raw_directories.add(temporary)
        return original_run(command, *args, **kwargs)

    def retain(directory, *args, **kwargs):
        if Path(directory).name.startswith("able-graal-link-bench-"):
            retained.append(str(directory))
            return
        return original_rmtree(directory, *args, **kwargs)

    subprocess.run, shutil.rmtree = run, retain
    tempfile.mkdtemp = mkdtemp
    sys.argv = [str(ROOT / adapter), *arguments]
    output = Path(arguments[arguments.index("--output") + 1])
    try:
        runpy.run_path(str(ROOT / adapter), run_name="__main__")
    finally:
        subprocess.run, shutil.rmtree = original_run, original_rmtree
        tempfile.mkdtemp = original_mkdtemp
        output.with_suffix(".artifacts.json").write_text(json.dumps({
            "retained_directories": sorted(set(retained)),
            "raw_dynamic_directories": sorted(raw_directories),
            "frontier_harness_sha256": digest(__file__),
        }, indent=2) + "\n")
    report = json.loads(output.read_text())
    report["retained_directories"] = sorted(set(report.get("retained_directories", []) + retained))
    report["raw_dynamic_directories"] = sorted(raw_directories)
    report["frontier_harness_sha256"] = digest(__file__)
    output.write_text(json.dumps(report, indent=2) + "\n")


def score(report, name):
    if len(report["rows"]) != 1 or report["rows"][0]["name"] != name:
        raise ValueError("missing workload row")
    row = report["rows"][0]
    counts = {"warmup": 0, "sample": 0}
    for implementation in row["implementations"].values():
        for record in implementation["records"]:
            if record["phase"] in counts:
                if record["checksum"] != row["expected_checksum"]:
                    raise ValueError("checksum mismatch, including excluded warmups")
                counts[record["phase"]] += 1
    expected = {phase: report[key] * report["cohorts"] * 2
                for phase, key in [("warmup", "warmups"), ("sample", "samples")]}
    if counts != expected:
        raise ValueError(f"missing checksum records: {counts!r} != {expected!r}")
    native, current = (row["implementations"][label] for label in ["go", "current"])
    ratio = current["mean_ns"] / native["mean_ns"]
    return {"status": "pass" if ratio <= 1.02 else "performance_miss",
            "ratio_to_go": ratio, "go_mean_ns": native["mean_ns"],
            "current_mean_ns": current["mean_ns"], "checksums": counts,
            "cohort_ratios": [a / b for a, b in zip(current["process_mean_ns"],
                                                  native["process_mean_ns"], strict=True)]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--samples", type=int, default=100)
    parser.add_argument("--warmups", type=int, default=200)
    parser.add_argument("--cohorts", type=int, default=5)
    parser.add_argument("--await-samples", type=int, default=5000)
    parser.add_argument("--await-warmups", type=int, default=1000)
    parser.add_argument("--cpu", type=int, default=min(os.sched_getaffinity(0)))
    parser.add_argument("--able-source-root", type=Path, action="append", default=[],
                        help="additional module root; existing pilot module roots are always included")
    parser.add_argument("--workload", action="append", choices=list(workloads()))
    args = parser.parse_args()
    if min(args.samples, args.await_samples) < 5 or min(args.warmups, args.await_warmups, args.cohorts) < 1:
        parser.error("at least five samples, one warmup and one cohort are required")
    compiler = args.compiler.resolve(strict=True)
    module_roots = sorted({(ROOT.parent / "kernel/src").resolve(strict=True)}
                          | {p.parent.resolve() for p in MODULE_ROOT.glob("*/package.yml")}
                          | {p.resolve(strict=True) for p in args.able_source_root})
    output = args.output.resolve()
    output.parent.mkdir(parents=True, exist_ok=True)
    evidence = output.with_suffix("")
    evidence.mkdir(exist_ok=False)
    inputs = {str(p): digest(p) for p in sorted((ROOT / "benchmarks").rglob("*")) if p.is_file()}
    inputs.update({str(p): digest(p) for p in sorted(ROOT.glob("bench*.py"))})
    inputs.update({str(p): digest(p) for root in module_roots
                   for p in sorted(root.rglob("*")) if p.is_file()})
    compiler_hash = digest(compiler)
    report = {"date": datetime.now(timezone.utc).isoformat(), "compiler": str(compiler),
              "compiler_sha256": compiler_hash, "input_sha256": inputs,
              "able_home": os.environ.get("ABLE_HOME"), "cpu": args.cpu,
              "able_source_roots": [str(p) for p in module_roots],
              "timing": "Existing warmed run-method timing; includes GC; excludes launch, compilation and separately recorded warmups",
              "await_window": "Longer fixed window retained because prior short-window results straddled 1.02",
              "scope": "All selected representative pilots; does not establish full v12 coverage",
              "rows": [], "complete": False}
    selected = args.workload or list(workloads())
    env = dict(os.environ, ABLE_SOURCE_ROOT_ONLY="1")
    for name in selected:
        if digest(compiler) != compiler_hash or any(digest(p) != h for p, h in inputs.items()):
            raise RuntimeError("compiler or benchmark input changed during measurement")
        samples = args.await_samples if name == "await_protocol" else args.samples
        warmups = args.await_warmups if name == "await_protocol" else args.warmups
        result_path, log_path = evidence / (name + ".json"), evidence / (name + ".log")
        command = [sys.executable, str(Path(__file__).resolve()), "--child", workloads()[name],
                   "--compiler", "current=" + str(compiler), "--samples", str(samples),
                   "--warmups", str(warmups), "--cohorts", str(args.cohorts), "--cpu", str(args.cpu),
                   "--output", str(result_path)]
        for module_root in module_roots:
            command += ["--able-source-root", str(module_root)]
        if name not in EXTRA:
            command += ["--workload", name]
        row = {"name": name, "command": command, "report": str(result_path), "log": str(log_path)}
        started = time.monotonic()
        try:
            with log_path.open("w") as log:
                process = subprocess.run(command, env=env, stdout=log, stderr=subprocess.STDOUT, timeout=900)
            row["exit"] = process.returncode
            if process.returncode != 0:
                row["status"] = "benchmark_failed"
            else:
                measured = json.loads(result_path.read_text())
                if measured["compiler_sha256"] != {"current": compiler_hash}:
                    raise ValueError("child used a different compiler")
                row.update(score(measured, name))
                row["report_sha256"] = digest(result_path)
        except (OSError, ValueError, KeyError, subprocess.TimeoutExpired) as exc:
            row.update(status="benchmark_failed", error=str(exc))
        row["seconds"] = time.monotonic() - started
        report["rows"].append(row)
        report["counts"] = {status: sum(r["status"] == status for r in report["rows"])
                            for status in ["pass", "performance_miss", "benchmark_failed"]}
        report["complete"] = len(report["rows"]) == len(selected)
        report["all_native_limits_met"] = report["complete"] and report["counts"]["pass"] == len(selected)
        output.write_text(json.dumps(report, indent=2) + "\n")
        print(f"{len(report['rows'])}/{len(selected)} {name}: {row['status']} "
              + (f"{row['ratio_to_go']:.6f}x Go" if "ratio_to_go" in row else str(log_path)), flush=True)
    if digest(compiler) != compiler_hash or any(digest(p) != h for p, h in inputs.items()):
        raise RuntimeError("compiler or benchmark input changed during measurement")


if __name__ == "__main__":
    if len(sys.argv) > 1 and sys.argv[1] == "--child":
        child(sys.argv[2], sys.argv[3:])
    else:
        main()
