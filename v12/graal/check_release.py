#!/usr/bin/env python3
"""Exercise a released able in an empty workspace with a runtime-only Java."""

import argparse
import os
from pathlib import Path
import pty
import select
import subprocess
import tempfile
import time


def build_and_run(able, root, env, name, source, expected):
    directory = root / name
    directory.mkdir()
    path = directory / (name + ".able")
    path.write_text(source)
    subprocess.run([able, "build", path.name], env=env, cwd=directory, check=True, timeout=45)
    launcher = directory / "target" / "jvm" / name
    if launcher.with_name("ablegraal").exists():
        raise RuntimeError("release build installed a second compiler entry")
    result = subprocess.check_output([launcher, "Ada"], env=env, cwd=directory, text=True, timeout=30)
    if result != expected + "\n":
        raise RuntimeError(f"{name} returned {result!r}, expected {expected!r}")
    print(f"{name}: {expected}", flush=True)


def read_prompt(master):
    received = b""
    deadline = time.monotonic() + 15
    while received != b"> " and not received.endswith(b"\n> "):
        remaining = deadline - time.monotonic()
        if remaining <= 0 or not select.select([master], [], [], remaining)[0]:
            raise RuntimeError(f"REPL prompt timed out after {received!r}")
        try:
            received += os.read(master, 4096)
        except OSError as error:
            raise RuntimeError(f"REPL exited after {received!r}") from error
    return received.replace(b"\r\n", b"\n")


def check_repl(able, root, env):
    master, slave = pty.openpty()
    try:
        repl = subprocess.Popen([able, "repl"], env=env, cwd=root, stdin=slave, stdout=slave, stderr=slave)
    finally:
        os.close(slave)
    try:
        read_prompt(master)
        for source, expected in (
            ("n := 40", "40"),
            ("fn bump(n: i32) -> i32 { n + 1 }", None),
            ("bump(n)", "41"),
            ("fn bump(n: i32) -> i32 { n + 2 }", None),
            ("bump(n)", "42"),
            ("import able.os", None),
            ("os.args().len()", "0"),
        ):
            os.write(master, source.encode() + b"\n")
            reply = read_prompt(master)
            if expected is not None and ("\n" + expected + "\n").encode() not in reply:
                raise RuntimeError(f"{source!r} returned {reply!r}, expected {expected!r}")
            if expected is None:
                lines = [line for line in reply.decode().splitlines() if line not in (source, "> ", "")]
                if lines:
                    raise RuntimeError(f"{source!r} returned {reply!r}, expected no result")
        os.write(master, b":quit\n")
        if repl.wait(timeout=10) != 0:
            raise RuntimeError("REPL exited unsuccessfully")
        print("repl: retained bindings, function redefinition, and stdlib import", flush=True)
    finally:
        if repl.poll() is None:
            repl.kill()
            repl.wait()
        os.close(master)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("able", type=Path)
    parser.add_argument("java", type=Path, help="bin/java in a runtime image without javac or jlink")
    args = parser.parse_args()
    java = args.java.absolute()
    able = args.able.resolve()
    if not java.is_file() or any((java.parent / tool).exists() for tool in ("javac", "jlink", "go", "cc")):
        parser.error("provide a runtime-only java directory with no development tools")

    base = Path("/var/tmp/able-work")
    base.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="able-release-check-", dir=base) as directory:
        root = Path(directory)
        env = {"PATH": str(java.parent), "ABLE_HOME": str(root / "home"), "LANG": "C.UTF-8"}
        build_and_run(able, root, env, "plain", '''
fn main() -> void { print(40 + 2) }
''', "42")
        build_and_run(able, root, env, "stdlib", '''
import able.os
fn main() -> void { print(os.args().get(0) or { "missing" }) }
''', "Ada")
        build_and_run(able, root, env, "extern", '''
extern java fn answer() -> i32 { return 42; }
fn main() -> void { print(answer()) }
''', "42")
        build_and_run(able, root, env, "dynamic", '''
fn main() -> void { print(dyn.eval("40 + 2")!!) }
''', "42")
        interactive = root / "interactive"
        interactive.mkdir()
        check_repl(able, interactive, env)


if __name__ == "__main__":
    main()
