#!/usr/bin/env python3
"""Pilot dynamic-call kernels, with native Go controls and separate warmup.

This is boundary evidence, not a broad application scorecard. The compilation
and JVM launch are outside sample times; first definition time is retained.
"""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import statistics
import subprocess
import tempfile
import time
from datetime import datetime, timezone

from bench_records import merge as merge_records, records

SOURCES = Path(__file__).resolve().parent / "benchmarks" / "dynamic"
COUNTS = {"arithmetic": 2_000_000, "array": 2_000_000, "text": 500_000}
EXTRA_COUNTS = {"bool_array": 2_000_000, "text_array": 2_000_000,
                "wide_array": 1_000_000, "float_arithmetic": 1_000_000,
                "wide_bool_array": 1_000_000, "wide_text_array": 1_000_000,
                "spawn_roundtrip": 10_000, "spawn_yield": 10_000,
                "spawn_handoff": 10_000, "interface_values": 1_000_000,
                "wide_integer": 1_000_000, "wide_integer_division": 100_000,
                "interface_composition": 1_000_000, "array_method_fold": 1_000_000,
                "ufcs_pattern": 1_000_000, "union_payload": 1_000_000,
                "function_overloads": 2_000_000, "partial_callables": 2_000_000,
                "pipe_calls": 2_000_000, "generator_linear": 10_000,
                "generator_callback": 10_000, "union_interfaces": 1_000_000,
                "named_implementations": 1_000_000,
                "qualified_composites": 1_000_000, "operator_protocols": 1_000_000,
                "inherited_implementations": 1_000_000,
                "index_protocols": 1_000_000, "module_reexports": 1_000_000,
                "generic_result_context": 1_000_000, "outcome_unions": 1_000_000,
                "method_result_context": 1_000_000, "primitive_string_source": 100_000, "generic_default_constraints": 1_000_000,
                "generic_static_factories": 1_000_000, "hash_kernel": 10_000,
                "map_literal": 1_000}


def digest(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def run(command, *, env=None, cpu=None):
    def pin():
        os.sched_setaffinity(0, {cpu})

    result = subprocess.run(command, text=True, capture_output=True, env=env,
                            timeout=60, preexec_fn=pin if cpu is not None else None)
    if result.returncode:
        raise RuntimeError(f"command failed: {command!r}\n{result.stdout}{result.stderr}")
    return result.stdout


def expected(name, count):
    if name == "map_literal":
        return 3 * count * (count - 1) // 2 + 5 * count
    if name == "hash_kernel":
        fifths, clones = (count + 4) // 5, (count + 96) // 97
        return count * count + 5 * fifths * (fifths - 1) // 2 + 2 * fifths + 97 * clones * (clones - 1) // 2 + 3 * clones
    if name == "generic_static_factories":
        return count * (count + 2)
    if name == "generic_default_constraints":
        even = (count + 1) // 2
        return count * (count - 1) // 2 + even * (even - 1)
    if name == "primitive_string_source":
        cycles, tail = divmod(count, 26)
        return count * (count - 1) // 2 + 68 * count + 325 * cycles + tail * (tail - 1) // 2
    if name == "outcome_unions":
        absent = (count + 2) // 3
        return count * count + absent - 3 * absent * (absent - 1) // 2
    if name in ("generic_result_context", "method_result_context"):
        return count * (count + 1)
    if name == "module_reexports":
        return count * count
    if name == "index_protocols":
        return count * (count - 1) + 10 * count - 5 * ((count + 4) // 5)
    if name == "inherited_implementations":
        return 3 * count * (count - 1) // 2 + 3 * count
    if name == "operator_protocols":
        return sum(3 * i + 10 + (2 * i + 6) % 17 for i in range(count))
    if name == "qualified_composites":
        return 2 * count * (count + 1)
    if name == "named_implementations":
        return 3 * count * (count - 1) + 9 * count
    if name == "union_interfaces":
        return 3 * count * (count - 1) // 2 + 3 * count + 3 * ((count + 1) // 2)
    if name in ("generator_linear", "generator_callback"):
        return 2 * count * (count - 1) + 6 * count
    if name == "pipe_calls":
        return count * (count - 1) + 6 * count
    if name == "partial_callables":
        return 3 * count * (count - 1) // 2 + 12 * count
    if name == "function_overloads":
        return count * (count - 1) + 4 * count
    if name == "union_payload":
        return count * (count - 1) // 2 + 3 * count - (count + 4) // 5 - (count + 9) // 10
    if name == "ufcs_pattern":
        return count * (count - 1) // 2 + 3 * count + (count + 4) // 5
    if name == "array_method_fold":
        return 2 * count * count + 4 * count
    if name == "interface_composition":
        return count * (count + 1)
    if name == "wide_integer":
        return 3 * count * (count - 1) // 2 + 65529 * count
    if name == "wide_integer_division":
        return count * (count - 1) // 2 + 65535 * count + (1 if count else 0)
    if name == "interface_values":
        return count * (count - 1) + 12 * count
    if name in ("spawn_roundtrip", "spawn_yield", "spawn_handoff"):
        return count * (count + 1) // 2
    if name == "wide_bool_array":
        return sum(i + (3 if ((i+1) % 31) % 3 == 0 else 1) for i in range(count))
    if name == "wide_text_array":
        return sum(i + i % 17 + 1 for i in range(count))
    if name == "float_arithmetic":
        return sum(int((i * 0.125 + 0.5)**2 + (i * 0.0625 - 0.25)**2) for i in range(count))
    if name == "arithmetic":
        return sum((i * 3 + 7) % 65521 for i in range(count))
    if name == "array":
        return sum((i, 2 * i + 3, i + 2, i + 3)[i % 4] for i in range(count))
    if name == "bool_array":
        flags = [True, False, True, False, True, False, True]
        return sum(i + (3 if flags[(i + 1) % 7] else 1) for i in range(count))
    if name == "text_array":
        return sum(i + [3, 2, 2, 5, 0][i % 5] for i in range(count))
    if name == "wide_array":
        return sum(3 * i + (i + 3) % 17 + (i + 5) % 17 + (i + 7) % 17 for i in range(count))
    if name != "text":
        raise ValueError("unknown workload " + name)
    text = "north/south/café/west"
    widths = []
    for i in range(13):
        part = text[i:i + 5]
        widths.append(len(part.encode()) + 1 if "o" in part else len(part))
    return sum(widths[i % 13] for i in range(count))


def program(source):
    return source + "\n" + """
fn install() -> !i64 {
  pkg := dyn.def_package("bench.dynamic")!
  pkg.def(SOURCE)!
  0
}
fn run(n: i64) -> i64 {
  dynimport bench.dynamic.{step}
  sum: i64 := 0
  i: i64 := 0
  while i < n { sum = sum + step(i); i = i + 1 }
  sum
}
fn main() {}
""".replace("SOURCE", json.dumps(source, ensure_ascii=False))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", action="append", required=True,
                        help="label=/absolute/path/to/ablegraal; repeat for A/B")
    parser.add_argument("--java-home", type=Path,
                        default=Path.home() / ".sdkman/candidates/java/current")
    parser.add_argument("--samples", type=int, default=5)
    parser.add_argument("--warmups", type=int, default=5)
    parser.add_argument("--cohorts", type=int, default=1,
                        help="independent alternating process cohorts")
    parser.add_argument("--workload", action="append", choices=list(COUNTS | EXTRA_COUNTS),
                        help="repeat to select kernels; default is arithmetic/array/text")
    parser.add_argument("--cpu", type=int, default=min(os.sched_getaffinity(0)))
    parser.add_argument("--go-source-root", type=Path, default=SOURCES,
                        help="directory of reference*.go controls, allowing frozen preceding sources")
    parser.add_argument("--able-source-root", type=Path, action="append", default=[],
                        help="additional Able module roots for compile and dynamic definition; repeatable")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--compact-warmups", action="store_true",
                        help="retain raw process JSONL beside the report and summarize warmups in memory")
    args = parser.parse_args()
    module_roots = [p.resolve(strict=True) for p in args.able_source_root]
    execution_env = dict(os.environ)
    if module_roots:
        execution_env["ABLE_PATH"] = os.pathsep.join(
            [str(p) for p in module_roots] +
            ([execution_env["ABLE_PATH"]] if execution_env.get("ABLE_PATH") else []))
        execution_env["ABLE_SOURCE_ROOT_ONLY"] = "1"
    if args.samples < 5 or args.warmups < 1 or args.cohorts < 1:
        parser.error("at least five samples, one warmup, and one cohort are required")
    compilers = {}
    for item in args.compiler:
        label, path = item.split("=", 1)
        if label in compilers or label == "go":
            parser.error("compiler labels must be unique and cannot be go")
        compilers[label] = Path(path).resolve(strict=True)
    flags = ["-Xbatch", "-XX:ActiveProcessorCount=1", "-Xms128m", "-Xmx512m"]
    java = args.java_home / "bin/java"
    go_sources = sorted(args.go_source_root.resolve(strict=True).glob("reference*.go"))
    if not go_sources:
        parser.error("Go source root contains no reference*.go controls")
    result = {
        "date": datetime.now(timezone.utc).isoformat(),
        "scope": "pilot dynamic-call kernels; independent alternating process cohorts",
        "timing": "warmup and measured run method only; excludes process launch and source compile",
        "cpu": args.cpu, "jvm_flags": flags, "samples": args.samples,
        "warmups": args.warmups, "java_version": subprocess.check_output(
            [str(java), "-version"], stderr=subprocess.STDOUT, text=True),
        "go_version": run(["go", "version"]).strip(),
        "compiler_sha256": {label: digest(path) for label, path in compilers.items()},
        "harness_sha256": digest(__file__),
        "source_sha256": {p.name: digest(p) for p in sorted(SOURCES.iterdir()) if p.is_file()},
        "native_reference_source_sha256": {str(p): digest(p) for p in go_sources},
        "able_module_source_sha256": {str(p): digest(p) for root in module_roots
                                      for p in sorted(root.rglob("*")) if p.is_file()},
        "rows": [],
        "cohorts": args.cohorts,
        "compact_warmups": args.compact_warmups,
        "raw_records": [],
    }
    work = Path(tempfile.mkdtemp(prefix="able-graal-link-bench-", dir="/var/tmp"))
    try:
        run(["go", "build", "-o", str(work / "reference"), *[str(p) for p in go_sources]])
        run([str(args.java_home / "bin/javac"), "-d", str(work), str(SOURCES / "DynamicBench.java")])
        counts = COUNTS | EXTRA_COUNTS
        for name in args.workload or COUNTS:
            count = counts[name]
            source = (SOURCES / (name + ".able")).read_text()
            # Imported programs load sibling module files. Keep each rendered
            # entry isolated so multiple workloads never merge their main/step.
            entry_dir = work / name
            entry_dir.mkdir()
            entry = entry_dir / "main.able"
            entry.write_text(program(source))
            checksum = expected(name, count)
            row = {"name": name, "iterations": count, "expected_checksum": checksum,
                   "program_sha256": digest(entry), "implementations": {}}
            commands = {"go": [str(work / "reference"), name, str(count), str(checksum),
                               str(args.warmups), str(args.samples)]}
            jars = {}
            build_times = {}
            caches = {}
            for label, compiler in compilers.items():
                jar = work / (name + "-" + label + ".jar")
                caches[label] = work / ("runtime-cache-" + label)
                compile_env = dict(execution_env, ABLEGRAAL_RUNTIME_CACHE=str(caches[label]))
                start = time.perf_counter_ns()
                run([str(compiler), "-o", str(jar), str(entry)], env=compile_env)
                build_times[label] = time.perf_counter_ns() - start
                jars[label] = digest(jar)
                commands[label] = [str(java), *flags, "-cp", str(jar) + os.pathsep + str(work),
                                   "DynamicBench", str(count), str(checksum), str(args.warmups),
                                   str(args.samples)]
            collected = {label: [] for label in commands}
            for cohort in range(args.cohorts):
                order = list(commands)
                if cohort % 2:
                    order.reverse()
                for label in order:
                    env = dict(execution_env, ABLEGRAAL=str(compilers[label]),
                               ABLEGRAAL_RUNTIME_CACHE=str(caches[label])) if label != "go" else None
                    output = run(commands[label], env=env, cpu=args.cpu)
                    if args.compact_warmups:
                        directory = args.output.parent / (args.output.name + ".records")
                        directory.mkdir(parents=True, exist_ok=True)
                        identity = hashlib.sha256(label.encode()).hexdigest()[:12]
                        raw = directory / f"{name}-{identity}-{cohort}.jsonl"
                        with raw.open("x") as stream:
                            stream.write(output)
                        result["raw_records"].append(dict(
                            workload=name, label=label, cohort=cohort,
                            path=str(raw), sha256=digest(raw)))
                    process = records(output, args.samples, checksum, compact=args.compact_warmups)
                    process["cohort"] = cohort
                    collected[label].append(process)
            for label, processes in collected.items():
                measurement = merge_records(processes, args.samples * args.cohorts, checksum)
                if label != "go":
                    measurement["jar_sha256"] = jars[label]
                    measurement["compile_wall_ns"] = build_times[label]
                    measurement["runtime_helper_cache"] = "isolated per compiler label; primed by compiling the program artifact"
                row["implementations"][label] = measurement
            for label, measurement in row["implementations"].items():
                if label != "go":
                    measurement["ratio_to_go"] = measurement["mean_ns"] / row["implementations"]["go"]["mean_ns"]
            result["rows"].append(row)
            print(name + ": " + ", ".join(
                f"{label}={measurement['mean_ns'] / 1e6:.3f}ms"
                for label, measurement in row["implementations"].items()), flush=True)
        args.output.parent.mkdir(parents=True, exist_ok=True)
        args.output.write_text(json.dumps(result, indent=2) + "\n")
    finally:
        shutil.rmtree(work)


if __name__ == "__main__":
    main()
