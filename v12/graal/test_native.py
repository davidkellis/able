#!/usr/bin/env python3
"""Builds programs as native executables and compares them with their jars.

    test_native.py --able <able> [--stdlib <able-stdlib>] [--jobs N] [--memory GB] [name...]

Without names it runs the fixtures of FIXTURES, the programs in native/ and
every program of the standard library's examples/. Output, error output and exit status must be the
same. One build takes 1 to 3 minutes on 4 cores and --memory GB (default 2.5);
--jobs builds run at a time. For the night, and before a change of
`able build --native`; the quick tests are in cmd/able and pkg/graal.
"""

import argparse
import concurrent.futures
import json
import os
import subprocess
import sys
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]

# Chosen so that every part of the runtime that an executable does differently,
# or that finds something by name, is used by one of them.
FIXTURES = """
05_10_nested_outcome_patterns
06_01_compiler_integer_overflow
06_01_compiler_map_literal_spread
06_01_compiler_string_interpolation_display
06_03_cast_error_payload_recovery
06_03_wide_integer_arithmetic
06_12_01_stdlib_string_helpers
06_12_04_stdlib_numbers_bigint
06_12_14_stdlib_collections_linked_list_lazy_seq
06_12_15_stdlib_collections_hash_map_set
06_12_19_stdlib_concurrency_channel_mutex_queue
06_12_21_stdlib_fs_path
06_12_22_stdlib_io_temp
06_12_23_stdlib_os
06_12_24_stdlib_process
06_12_25_stdlib_term
06_12_32_utf8_byte_snapshots
06_12_41_stdlib_io_streams
06_12_print_singleton_errors
08_03_nonlocal_break_closures
10_02_08_union_members_json
10_36_derived_recursive_arrays
10_60_using_capture_hash_set
11_02_unwrap_named_union
11_03_ensure_control_transfers
11_03_raise_exit_unhandled
11_03_rescue_rethrow_standard_errors
11_13_error_message_on_report
12_02_future_fairness_cancellation
12_03_spawn_future_status_error
12_05_mutex_lock_unlock
12_07_channel_mutex_error_types
12_08_blocking_io_concurrency
12_17_await_error_cleanup
14_01_05_same_and_eq_dispatch
14_01_05_singleton_eq_hash
14_03_stdlib_map_equality
14_77_identity_interface_values
15_03_main_exit_codes
15_03_os_exit_from_task
15_06_filesystem_capabilities
15_08_output_before_os_exit
""".split()


# Programs whose failure is a matter of luck run this many times.
REPEATED = {"native/echo": 200}


class Failure(Exception):
    pass


def programs(stdlib):
    fixtures = ROOT / "v12" / "fixtures" / "exec"
    found = {}
    for name in FIXTURES:
        manifest = json.loads((fixtures / name / "manifest.json").read_text())
        found[name] = (fixtures / name / manifest.get("entry", "main.able"), manifest.get("env", {}))
    for path in sorted((ROOT / "v12" / "graal" / "native").glob("*.able")):
        found["native/" + path.stem] = (path, {})
    for path in sorted((stdlib / "examples").glob("*.able")):
        found["examples/" + path.stem] = (path, {})
    return found


def run(command, directory, environment, limit):
    try:
        done = subprocess.run(command, cwd=directory, env=environment, stdin=subprocess.DEVNULL,
                              capture_output=True, timeout=limit)
    except subprocess.TimeoutExpired:
        raise Failure(f"{Path(command[0]).name} took more than {limit} s")
    return done.returncode, done.stdout, done.stderr


def check(args, source, extra, times=1):
    """Returns the size of the executable and the seconds that building it took."""
    environment = {**os.environ, **extra}
    builder = {**environment, "NATIVE_IMAGE_OPTIONS": f"-J-Xmx{int(args.memory * 1000)}m --parallelism={args.cores}"}
    with tempfile.TemporaryDirectory(prefix="able-native-test-") as work:
        jar, image = Path(work) / "jar" / "program", Path(work) / "native" / "program"
        code, out, err = run([args.able, "build", "--bin", jar, source], source.parent, environment, 300)
        if code != 0:
            raise Failure("the jar was not built: " + (out + err).decode(errors="replace")[-1500:])
        started = time.monotonic()
        code, out, err = run([args.able, "build", "--native", args.speed, "--bin", image, source], source.parent, builder, 1200)
        seconds = time.monotonic() - started
        if code != 0:
            raise Failure("not built: " + (out + err).decode(errors="replace")[-1500:])
        want = run([jar], source.parent, environment, 120)
        for _ in range(times):
            got = run([image], source.parent, environment, 120 if times == 1 else 10)
            for what, wanted, have in zip(("exit status", "output", "error output"), want, got):
                if wanted != have:
                    raise Failure(f"another {what} than the jar\n--- jar\n{show(wanted)}\n--- native\n{show(have)}")
        return image.stat().st_size, seconds


def show(value):
    return value.decode(errors="replace")[:3000] if isinstance(value, bytes) else str(value)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--able", type=Path, required=True)
    parser.add_argument("--stdlib", type=Path, default=ROOT.parent / "able-stdlib")
    parser.add_argument("--jobs", type=int, default=1)
    parser.add_argument("--memory", type=float, default=2.5, help="GB for each build")
    parser.add_argument("--cores", type=int, default=4, help="threads for each build")
    parser.add_argument("--speed", choices=("--quick", "--small", ""), default="--quick")
    parser.add_argument("names", nargs="*")
    args = parser.parse_args()
    args.able = args.able.resolve()
    if not args.speed:
        args.speed = "--native"  # said twice, for the default speed
    known = programs(args.stdlib.resolve())
    unknown = [name for name in args.names if name not in known]
    if unknown:
        parser.error("no such program: " + ", ".join(unknown))
    chosen = args.names or list(known)
    failed = []
    with concurrent.futures.ThreadPoolExecutor(args.jobs) as pool:
        waiting = {pool.submit(check, args, *known[name], REPEATED.get(name, 1)): name for name in chosen}
        for done in concurrent.futures.as_completed(waiting):
            name = waiting[done]
            try:
                size, seconds = done.result()
                print(f"ok   {name}  {size / 1e6:.1f} MB, built in {seconds:.0f} s", flush=True)
            except Failure as failure:
                failed.append(name)
                print(f"FAIL {name}: {failure}", flush=True)
    print(f"{len(chosen) - len(failed)} of {len(chosen)} the same as their jars")
    if failed:
        print("failed: " + " ".join(sorted(failed)))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
