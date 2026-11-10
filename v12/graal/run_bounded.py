#!/usr/bin/env python3
"""Serialize build/test jobs in a Linux cgroup with a verified 3 GiB limit."""

import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import time


GIB = 1024**3
LIMITS = {
    "memory.max": 3 * GIB,
    "memory.high": 2 * GIB,
    "memory.swap.max": 0,
    "pids.max": 128,
}


def available_memory():
    for line in Path("/proc/meminfo").read_text().splitlines():
        if line.startswith("MemAvailable:"):
            return int(line.split()[1]) * 1024
    raise RuntimeError("MemAvailable is unavailable")


def child(proof, command):
    relative = next(
        line[3:] for line in Path("/proc/self/cgroup").read_text().splitlines()
        if line.startswith("0::")
    )
    group = Path("/sys/fs/cgroup") / relative.lstrip("/")
    actual = {name: int((group / name).read_text()) for name in LIMITS}
    if actual != LIMITS:
        raise RuntimeError(f"Refusing to execute with unverified limits: {actual}")
    pending = Path(proof).with_suffix(".pending")
    pending.write_text(json.dumps({"cgroup": str(group), "limits": actual}) + "\n")
    pending.replace(proof)
    os.execvpe(command[0], command, os.environ)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--workspace", type=Path, required=True)
    parser.add_argument("--label", required=True)
    parser.add_argument("--timeout", type=float, default=180)
    parser.add_argument("--env-json", type=Path)
    parser.add_argument("command", nargs=argparse.REMAINDER)
    args = parser.parse_args()
    command = args.command[1:] if args.command[:1] == ["--"] else args.command
    if not command or not re.fullmatch(r"[A-Za-z0-9_-]+", args.label) or args.timeout <= 0:
        parser.error("Supply a safe label, positive timeout and command after --")
    workspace = args.workspace.resolve()
    workspace.mkdir(parents=True, exist_ok=True)
    report = workspace / (args.label + "-resources.json")
    log = workspace / (args.label + ".log")
    proof = workspace / (args.label + "-limits.json")
    if any(path.exists() for path in (report, log, proof)):
        parser.error("This label already has evidence; use a new label")

    # All workspaces for this checkout share a lock. Waiting does not hold a scope.
    checkout = Path(__file__).resolve().parents[2]
    key = hashlib.sha256(str(checkout).encode()).hexdigest()[:16]
    lock_root = Path("/run/user") / str(os.getuid())
    if not lock_root.is_dir():
        lock_root = Path("/var/tmp")
    lock_path = lock_root / f"able-graal-bounded-{os.getuid()}-{key}.lock"
    lock_fd = os.open(lock_path, os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    with os.fdopen(lock_fd, "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        if available_memory() < 11 * GIB:
            raise RuntimeError("Need 8 GiB host reserve plus the 3 GiB task limit")
        environment = dict(os.environ)
        if args.env_json:
            overrides = json.loads(args.env_json.read_text())
            if not isinstance(overrides, dict) or not all(
                isinstance(k, str) and isinstance(v, str) for k, v in overrides.items()
            ):
                parser.error("--env-json must contain a string-to-string object")
            environment.update(overrides)
        for name, value in {
            "GOMAXPROCS": "2", "GOMEMLIMIT": "768MiB", "GOFLAGS": "-p=1",
            "JAVA_TOOL_OPTIONS": (
                "-Xmx384m -XX:MaxMetaspaceSize=256m "
                "-XX:ReservedCodeCacheSize=128m -XX:ActiveProcessorCount=2"
            ),
        }.items():
            environment.setdefault(name, value)
        for name, suffix in [("TMPDIR", "tmp"), ("GOCACHE", "go-cache")]:
            directory = workspace / suffix
            directory.mkdir(exist_ok=True)
            environment.setdefault(name, str(directory))
        unit = f"able-graal-bounded-{args.label}-{os.getpid()}.scope"
        scope_command = [
            "systemd-run", "--user", "--scope", "--quiet", "--collect", "--unit=" + unit,
            "-p", "MemoryMax=3G", "-p", "MemoryHigh=2G", "-p", "MemorySwapMax=0",
            "-p", "TasksMax=128", sys.executable, "-B", str(Path(__file__).resolve()),
            "--_child", str(proof), *command,
        ]
        samples = []
        observed = {}
        reason = None
        caught_signal = None

        def interrupted(signum, _frame):
            nonlocal caught_signal
            caught_signal = signum

        handlers = {sig: signal.signal(sig, interrupted) for sig in (signal.SIGINT, signal.SIGTERM)}
        start = time.monotonic()
        process = None
        try:
            with log.open("x") as output:
                process = subprocess.Popen(
                    scope_command, env=environment, stdout=output, stderr=subprocess.STDOUT
                )
                while process.poll() is None:
                    sample = {"seconds": time.monotonic() - start, "available": available_memory()}
                    if proof.exists():
                        group = Path(json.loads(proof.read_text())["cgroup"])
                        for name in [*LIMITS, "memory.current", "memory.peak", "memory.events"]:
                            try:
                                observed[name] = (group / name).read_text().strip()
                            except FileNotFoundError:
                                continue
                        for name in ["memory.current", "memory.peak"]:
                            if name in observed:
                                sample[name] = int(observed[name])
                    samples.append(sample)
                    if caught_signal:
                        reason = f"Received signal {caught_signal}"
                    elif sample["available"] < 8 * GIB:
                        reason = "Host memory reserve reached"
                    elif sample.get("memory.current", 0) > 2.5 * GIB:
                        reason = "Task memory reserve reached"
                    elif sample["seconds"] > args.timeout:
                        reason = "Command deadline reached"
                    if reason:
                        break
                    time.sleep(0.5)
        finally:
            if process is not None and process.poll() is None:
                for sig in ["SIGTERM", "SIGKILL"]:
                    subprocess.run(
                        ["systemctl", "--user", "kill", "--kill-whom=all", "--signal=" + sig, unit],
                        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=False,
                    )
                    try:
                        process.wait(timeout=3)
                        break
                    except subprocess.TimeoutExpired:
                        continue
            for sig, previous in handlers.items():
                signal.signal(sig, previous)
        code = process.wait() if process is not None else 1
        result = {
            "command": command, "cwd": str(Path.cwd()), "unit": unit,
            "exit": code, "reason": reason, "seconds": time.monotonic() - start,
            "verified_limits": json.loads(proof.read_text()) if proof.exists() else None,
            "peak_observed_bytes": max((s.get("memory.peak", 0) for s in samples), default=0),
            "last_cgroup": observed, "samples": samples,
        }
        report.write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps({k: v for k, v in result.items() if k not in ["samples", "command"]}))
        if caught_signal:
            return 128 + caught_signal
        if reason or not proof.exists():
            return 1
        return code if code >= 0 else 128 - code


if __name__ == "__main__":
    if sys.argv[1:2] == ["--_child"]:
        child(sys.argv[2], sys.argv[3:])
    else:
        sys.exit(main())
