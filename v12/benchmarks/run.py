#!/usr/bin/env python3
"""Run Able benchmarks against matched native Go programs.

Builds each benchmark's Able program (`able build`, the Graal/JVM target) and
its Go program, checks that their outputs are byte-identical, then times them
in alternating random order so both see the same machine load. A result whose
run-to-run spread exceeds --max-noise is reported as NOISY instead of PASS or
MISS, because a 2% target cannot be judged on a noisy host.

Times are whole-process wall clock: they include JVM startup and JIT warm-up.
CPU time (user + system of the process tree) is reported beside it: on a
shared host it moves far less with other load, but it also counts JVM JIT and
GC threads and every thread of a concurrent program.
Startup alone is reported separately (an empty program).

--warm N measures warmed performance instead, the ratio the completion gate
judges: the Able program's main runs --warm-discard + N times inside one JVM
(WarmDriver.java), the first --warm-discard runs are recorded but not judged,
and the rest are compared with N whole runs of the Go program, which has no
warm-up. Every run's output is still checked.
"""

import argparse
import hashlib
import json
import os
import resource
import random
import shutil
import statistics
import subprocess
import sys
import time

V12 = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def log(message):
    print(message, file=sys.stderr, flush=True)


def run(cmd, cwd, timeout, stdout=subprocess.PIPE):
    """Wall seconds, the process result, and its CPU seconds (user + system,
    including waited-for descendants such as the JVM behind a launcher). CPU
    time moves far less than wall time with other load on a shared host."""
    before = resource.getrusage(resource.RUSAGE_CHILDREN)
    started = time.perf_counter()
    proc = subprocess.run(cmd, cwd=cwd, stdout=stdout, stderr=subprocess.PIPE, timeout=timeout)
    elapsed = time.perf_counter() - started
    after = resource.getrusage(resource.RUSAGE_CHILDREN)
    proc.cpu_seconds = (after.ru_utime - before.ru_utime) + (after.ru_stime - before.ru_stime)
    return elapsed, proc


def wait_idle(threshold, limit):
    """Waits until the 1-minute load average is below threshold."""
    deadline = time.time() + limit
    while os.getloadavg()[0] >= threshold and time.time() < deadline:
        time.sleep(5)
    return os.getloadavg()[0]


def build(bench, able, work, args):
    name = bench["name"]
    go_bin = os.path.join(work, "go", name)
    able_bin = os.path.join(work, "able", name, name)
    if args.no_build:
        missing = [p for p in (go_bin, able_bin) if not os.path.exists(p)]
        if missing:
            return None, None, "not built (--no-build): " + ", ".join(missing)
        return go_bin, able_bin, None
    os.makedirs(os.path.dirname(go_bin), exist_ok=True)
    proc = subprocess.run(["go", "build", "-o", go_bin, "."], cwd=os.path.join(V12, bench["go"]),
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if proc.returncode != 0:
        return None, None, "go build failed: " + proc.stdout.decode(errors="replace")[-400:]
    source = os.path.join(V12, bench["able"])
    proc = subprocess.run([able, "build", *bundle_flag(args), "--bin", able_bin, os.path.basename(source)],
                          cwd=os.path.dirname(source),
                          stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    if proc.returncode != 0:
        return None, None, "able build failed: " + proc.stdout.decode(errors="replace")[-400:]
    return go_bin, able_bin, None


def make_words(path, count, per_line=1, vocabulary=0):
    """Deterministic lowercase words, per_line to a line, space separated.
    With a vocabulary, words are drawn from that many distinct ones, skewed
    toward the first (the smaller of two uniform picks), as in real text."""
    state, words = 12345, []
    for _ in range(vocabulary or count):
        state = (state * 1103515245 + 12345) % 2147483648
        size = 2 + state % 13
        word = []
        for _ in range(size):
            state = (state * 1103515245 + 12345) % 2147483648
            word.append(chr(97 + (state >> 16) % 26))
        words.append("".join(word))
    if vocabulary:
        picks = []
        for _ in range(count):
            state = (state * 1103515245 + 12345) % 2147483648
            first = (state >> 8) % vocabulary
            state = (state * 1103515245 + 12345) % 2147483648
            picks.append(words[min(first, (state >> 8) % vocabulary)])
        words = picks
    with open(path, "w") as f:
        for start in range(0, count, per_line):
            f.write(" ".join(words[start:start + per_line]) + "\n")


def make_numbers(path, count):
    """Deterministic comma-separated integers in [-9999, 9999]."""
    state, numbers = 54321, []
    for _ in range(count):
        state = (state * 1103515245 + 12345) % 2147483648
        numbers.append(str((state >> 8) % 19999 - 9999))
    with open(path, "w") as f:
        f.write(",".join(numbers) + "\n")


def prepare_input(bench, args):
    """Makes the benchmark's generated input under <work>/inputs; returns its path."""
    spec = bench.get("input")
    if not spec:
        return None
    path = os.path.join(args.work, "inputs", spec["name"])
    if os.path.exists(path):
        return path
    if args.no_build:
        raise SystemExit(f"input {path} is missing (--no-build)")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    partial = path + ".partial"
    if "words" in spec:
        make_words(partial, spec["words"], spec.get("per_line", 1), spec.get("vocabulary", 0))
    elif "numbers" in spec:
        make_numbers(partial, spec["numbers"])
    else:
        generator = os.path.join(args.work, "go", "input-" + spec["generator"])
        subprocess.run(["go", "build", "-o", generator, "."], cwd=os.path.join(V12, "benchmarks", "go", spec["generator"]),
                       check=True)
        with open(partial, "wb") as f:
            subprocess.run([generator] + spec.get("args", []), stdout=f, check=True)
    os.replace(partial, path)
    return path


def spread(samples):
    """Relative interquartile range: robust run-to-run noise."""
    if len(samples) < 4:
        return 0.0
    q = statistics.quantiles(samples, n=4)
    return (q[2] - q[0]) / statistics.median(samples)


def measure(bench, go_bin, able_bin, args):
    cwd = os.path.join(V12, bench.get("cwd", os.path.dirname(bench["able"])))
    generated = prepare_input(bench, args)
    argv = [generated if a == "{input}" else a for a in bench.get("args", [])]
    _, go_proc = run([go_bin] + argv, cwd, args.timeout)
    _, able_proc = run([able_bin] + argv, cwd, args.timeout)
    if go_proc.returncode != 0 or able_proc.returncode != 0:
        return {"status": "ERROR", "detail": f"exit go={go_proc.returncode} able={able_proc.returncode}: "
                + able_proc.stderr.decode(errors="replace")[-300:]}
    if go_proc.stdout != able_proc.stdout:
        return {"status": "MISMATCH", "detail": f"go {hashlib.sha256(go_proc.stdout).hexdigest()[:12]} "
                f"able {hashlib.sha256(able_proc.stdout).hexdigest()[:12]}: "
                f"go={go_proc.stdout[:120]!r} able={able_proc.stdout[:120]!r}"}
    if args.runs == 0:
        return {"status": "OK"}
    for _ in range(args.warmup):
        run([go_bin] + argv, cwd, args.timeout)
        run([able_bin] + argv, cwd, args.timeout)
    times = {"go": [], "able": []}
    cpu = {"go": [], "able": []}
    loads = []
    for _ in range(args.runs):
        order = ["go", "able"]
        random.shuffle(order)
        for side in order:
            if args.wait_idle is not None:
                loads.append(wait_idle(args.wait_idle, args.idle_limit))
            else:
                loads.append(os.getloadavg()[0])
            binary = go_bin if side == "go" else able_bin
            elapsed, proc = run([binary] + argv, cwd, args.timeout)
            times[side].append(elapsed)
            cpu[side].append(proc.cpu_seconds)
    go_med, able_med = statistics.median(times["go"]), statistics.median(times["able"])
    noise = max(spread(times["go"]), spread(times["able"]))
    ratio = able_med / go_med
    if noise > args.max_noise:
        status = "NOISY"
    elif ratio <= args.target:
        status = "PASS"
    else:
        status = "MISS"
    go_cpu, able_cpu = statistics.median(cpu["go"]), statistics.median(cpu["able"])
    return {"status": status, "ratio": ratio, "go_s": go_med, "able_s": able_med, "noise": noise,
            "load_max": max(loads), "go_runs": times["go"], "able_runs": times["able"],
            "cpu_ratio": able_cpu / go_cpu if go_cpu > 0 else None, "go_cpu_s": go_cpu, "able_cpu_s": able_cpu,
            "cpu_noise": max(spread(cpu["go"]), spread(cpu["able"])),
            "go_cpu_runs": cpu["go"], "able_cpu_runs": cpu["able"]}


def jvm(name):
    home = os.environ.get("JAVA_HOME")
    return os.path.join(home, "bin", name) if home else name


def warm_driver(work):
    """Compiles WarmDriver.java into <work>/warm; returns that directory."""
    out = os.path.join(work, "warm")
    subprocess.run([jvm("javac"), "-d", out, os.path.join(V12, "benchmarks", "WarmDriver.java")], check=True)
    return out


def repeats(path, expected, times):
    """Whether the file holds expected exactly times times, read a run at a time."""
    if os.path.getsize(path) != len(expected) * times:
        return False
    with open(path, "rb") as f:
        return all(f.read(len(expected)) == expected for _ in range(times))


def measure_warm(bench, go_bin, able_bin, args):
    cwd = os.path.join(V12, bench.get("cwd", os.path.dirname(bench["able"])))
    generated = prepare_input(bench, args)
    argv = [generated if a == "{input}" else a for a in bench.get("args", [])]
    total = args.warm_discard + args.warm
    # The jar's manifest grants these to `java -jar`; a class path run does not read it.
    java = [jvm("java"), "--enable-native-access=ALL-UNNAMED", "--add-opens=java.base/java.lang=ALL-UNNAMED",
            "--add-exports=java.base/jdk.internal.misc=ALL-UNNAMED",
            "-cp", able_bin + ".jar" + os.pathsep + args.warm_dir, "WarmDriver", str(total)]
    go_times = []
    expected = None
    for _ in range(args.warm + 1):
        elapsed, proc = run([go_bin] + argv, cwd, args.timeout)
        if proc.returncode != 0:
            return {"status": "ERROR", "detail": f"exit go={proc.returncode}"}
        expected = proc.stdout
        go_times.append(elapsed)
    load = os.getloadavg()[0]
    # To a file: fourteen copies of a large output do not fit in memory.
    printed = os.path.join(args.warm_dir, "stdout")
    with open(printed, "wb") as f:
        _, proc = run(java + argv, cwd, args.timeout * total, stdout=f)
    report = [line for line in proc.stderr.decode(errors="replace").splitlines() if line.startswith("able-warm ")]
    if proc.returncode != 0 or not report:
        return {"status": "ERROR", "detail": f"exit able={proc.returncode}: " + proc.stderr.decode(errors="replace")[-300:]}
    same = repeats(printed, expected, total)
    os.remove(printed)
    if not same:
        return {"status": "MISMATCH", "detail": "a repeated run printed something else than the Go program"}
    able = [int(t) / 1e9 for t in report[-1].split()[1:]]
    go_times, judged = go_times[1:], able[args.warm_discard:]
    go_med, able_med = statistics.median(go_times), statistics.median(judged)
    noise = max(spread(go_times), spread(judged))
    ratio = able_med / go_med
    status = "NOISY" if noise > args.max_noise else "PASS" if ratio <= args.target else "MISS"
    return {"status": status, "ratio": ratio, "go_s": go_med, "able_s": able_med, "noise": noise, "load_max": load,
            "go_runs": go_times, "able_runs": judged, "warmup_runs": able[:args.warm_discard]}


def bundle_flag(args):
    return ["--bundle-runtime"] if args.bundle else []


def startup(able, work, args):
    """Wall time of an empty Able program (JVM launch), median of runs."""
    src_dir = os.path.join(work, "startup")
    os.makedirs(src_dir, exist_ok=True)
    with open(os.path.join(src_dir, "empty.able"), "w") as f:
        f.write("fn main() -> void {}\n")
    binary = os.path.join(src_dir, "bin", "empty")
    if not args.no_build:
        subprocess.run([able, "build", *bundle_flag(args), "--bin", binary, "empty.able"], cwd=src_dir, check=True,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    if args.runs == 0:
        return None
    run([binary], src_dir, args.timeout)  # creates the class-data archive
    return statistics.median(run([binary], src_dir, args.timeout)[0] for _ in range(args.runs))


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("names", nargs="*", help="benchmarks to run (default: all)")
    parser.add_argument("--able", default=shutil.which("able") or "able", help="able binary")
    parser.add_argument("--work", default="/var/tmp/able-bench", help="build and result directory")
    parser.add_argument("--runs", type=int, default=7)
    parser.add_argument("--warmup", type=int, default=1)
    parser.add_argument("--target", type=float, default=1.02, help="Able/Go ratio that passes")
    parser.add_argument("--max-noise", type=float, default=0.02, help="largest relative IQR judged")
    parser.add_argument("--wait-idle", type=float, help="before each run, wait for 1-min load below this")
    parser.add_argument("--idle-limit", type=float, default=600, help="longest wait for idle, seconds")
    parser.add_argument("--timeout", type=float, default=600)
    parser.add_argument("--check-only", action="store_true", help="build and compare outputs, no timing")
    parser.add_argument("--bundle", action="store_true",
                        help="build Able programs with --bundle-runtime, so --work runs on a host without Java")
    parser.add_argument("--no-build", action="store_true",
                        help="use the programs and inputs already in --work (made elsewhere with --bundle)")
    parser.add_argument("--warm", type=int, default=0, metavar="N",
                        help="judge N runs inside one warmed JVM instead of whole processes")
    parser.add_argument("--warm-discard", type=int, default=5, help="warm-up runs before the judged ones")
    args = parser.parse_args()

    with open(os.path.join(V12, "benchmarks", "suite.json")) as f:
        suite = json.load(f)["benchmarks"]
    if args.names:
        suite = [b for b in suite if b["name"] in args.names]
    os.makedirs(args.work, exist_ok=True)
    results = {"host": os.uname().nodename, "cpus": os.cpu_count(), "started": time.strftime("%Y-%m-%d %H:%M:%S"),
               "able": args.able, "benchmarks": {}}
    if args.check_only:
        args.runs, args.warmup = 0, 0
        startup(args.able, args.work, args)  # build the startup probe too, for a later --no-build run
    elif args.warm:
        args.warm_dir = warm_driver(args.work)
    else:
        results["startup_s"] = startup(args.able, args.work, args)
        log(f"startup (empty program): {results['startup_s'] * 1000:.0f} ms")
    out = os.path.join(args.work, "results-" + time.strftime("%Y%m%d-%H%M%S") + ".json")
    for bench in suite:
        name = bench["name"]
        log(f"== {name}")
        go_bin, able_bin, err = build(bench, args.able, args.work, args)
        if err:
            results["benchmarks"][name] = {"status": "BUILD", "detail": err}
        else:
            results["benchmarks"][name] = (measure_warm if args.warm else measure)(bench, go_bin, able_bin, args)
        with open(out, "w") as f:  # after each benchmark, so a killed run keeps what it measured
            json.dump(results, f, indent=2)
    print(f"{'benchmark':26} {'status':9} {'able/go':>8} {'go s':>8} {'able s':>8} {'noise':>6} {'load':>5}"
          f" {'cpu a/g':>8} {'cpu noise':>9}")
    for name, r in results["benchmarks"].items():
        if "ratio" in r:
            cpu_ratio = f"{r['cpu_ratio']:8.3f}" if r.get("cpu_ratio") else f"{'-':>8}"
            print(f"{name:26} {r['status']:9} {r['ratio']:8.3f} {r['go_s']:8.3f} {r['able_s']:8.3f} "
                  f"{r['noise'] * 100:5.1f}% {r['load_max']:5.1f} {cpu_ratio} {r.get('cpu_noise', 0) * 100:8.1f}%")
        else:
            print(f"{name:26} {r['status']:9} {r.get('detail', '')[:160]}")
    print(f"results: {out}")


if __name__ == "__main__":
    main()
