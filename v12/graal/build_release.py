#!/usr/bin/env python3
"""Build the single-executable Able JVM distribution for the local platform."""

import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import urllib.request
import zipfile


ROOT = Path(__file__).resolve().parents[2]
GO = ROOT / "v12/interpreters/go"
PAYLOAD = GO / "internal/releaseassets/payload"
STDLIB_REF = "1c028bdbea040a102c37c555ac4e2762cc623be8"
ECJ = "https://repo.maven.apache.org/maven2/org/eclipse/jdt/ecj/3.44.0/ecj-3.44.0"
ECJ_SHA256 = "14c46ddc2e511c46c998da728f6a80f13a689c920f3832402f7ad150f6a6188d"
SOURCE_CONTEXT = "META-INF/able-jvm-source-context"
SCOPED_PROGRAM = "META-INF/able-jvm-scoped-program"
BUILD_ROOT = "/able-release-build"


def run(*command, env=None, cwd=None):
    subprocess.run(command, check=True, env=env, cwd=cwd)


def committed_tree(repository, revision, *paths):
    """Read files of a commit, never the working tree, as {relative path: bytes}."""
    data = subprocess.check_output(["git", "-C", repository, "archive", "--format=zip", revision, *paths])
    with zipfile.ZipFile(io.BytesIO(data)) as archive:
        return {entry.filename: archive.read(entry) for entry in archive.infolist() if not entry.is_dir()}


# Reproducible archives: fixed order, timestamp, permissions, and compression.
FIXED_TIME = (1980, 1, 1, 0, 0, 0)


def add_entry(archive, name, body):
    info = zipfile.ZipInfo(name, FIXED_TIME)
    info.compress_type = zipfile.ZIP_DEFLATED
    info.external_attr = 0o100644 << 16
    info.create_system = 3
    archive.writestr(info, body)


def write_entries(path, entries):
    """Write {name: bytes} with the JAR manifest first and the rest sorted."""
    names = sorted(entries, key=lambda name: (name != "META-INF/MANIFEST.MF", name))
    with zipfile.ZipFile(path, "w") as archive:
        for name in names:
            add_entry(archive, name, entries[name])


def eclipse_compiler(local):
    if local:
        data = local.read_bytes()
    else:
        with urllib.request.urlopen(ECJ + ".jar", timeout=30) as response:
            data = response.read()
    if hashlib.sha256(data).hexdigest() != ECJ_SHA256:
        raise ValueError("ECJ 3.44.0 checksum mismatch")
    return data


def relocatable_repl(repl, work):
    """Strip build-local state from the REPL JAR so rebuilds are byte-identical."""
    marker = str(work).encode()
    entries = {}
    with zipfile.ZipFile(repl) as original:
        if SOURCE_CONTEXT not in original.namelist():
            raise ValueError("REPL JAR lacks source context")
        for entry in original.infolist():
            if entry.is_dir():
                continue
            body = original.read(entry)
            if entry.filename == SOURCE_CONTEXT:
                body = b"ABLE-JVM-SOURCE-CONTEXT-1\n@able-release-repl\n"
            elif entry.filename == SCOPED_PROGRAM:
                # Source provenance paths name the temporary build directory.
                body = body.replace(marker, BUILD_ROOT.encode())
            if marker in body:
                raise ValueError(f"REPL JAR entry {entry.filename} records the build directory")
            entries[entry.filename] = body
    data = io.BytesIO()
    write_entries(data, entries)
    return data.getvalue()


def write_bundle(path, stdlib, kernel, repl, ecj, revision):
    entries = {}
    for files, name in ((stdlib, "stdlib"), (kernel, "kernel")):
        for relative, body in files.items():
            if relative.split("/")[0] in ("package.yml", "src", "LICENSE"):
                entries[name + "/" + relative] = body
    if repl:
        entries["repl.jar"] = repl
    entries["ecj.jar"] = ecj
    entries["SOURCE-NOTICES.txt"] = (
        f"Able standard library (EPL-2.0), revision {revision}\n"
        f"Source and license are in stdlib/ in this payload.\n\n"
        f"Eclipse Compiler for Java 3.44.0 (EPL-2.0), unmodified.\n"
        f"Source: {ECJ}-sources.jar\n"
        f"See about.html inside ecj.jar for license and notices.\n"
    ).encode()
    write_entries(path, entries)


def build(args, work):
    bootstrap = work / "able-bootstrap"
    runtime = work / "runtime.jar"
    bundle = work / "bundle.zip"
    repl = work / "repl.jar"
    env = {
        **os.environ, "JAVA_HOME": str(args.java_home),
        "ABLEGRAAL_JAVAC": str(args.java_home / "bin/javac"),
        "ABLE_HOME": str(work / "home"), "ABLE_SOURCE_ROOT_ONLY": "1",
        "ABLEGRAAL_RUNTIME_CACHE": str(work / "runtime-cache"),
    }
    for name in ("ABLE_PATH", "ABLE_MODULE_PATHS", "ABLE_JAVA"):
        env.pop(name, None)

    revision = subprocess.check_output([
        "git", "-C", args.stdlib, "rev-parse", "--verify", args.stdlib_ref + "^{commit}",
    ], text=True).strip()
    stdlib = committed_tree(args.stdlib, revision, "package.yml", "LICENSE", "src")
    kernel_commit = subprocess.check_output(["git", "-C", ROOT, "rev-parse", "--verify", "HEAD^{commit}"], text=True).strip()
    kernel = {
        name.removeprefix("v12/kernel/"): body
        for name, body in committed_tree(ROOT, kernel_commit, "v12/kernel").items()
    }
    if subprocess.run(["git", "-C", ROOT, "diff", "--quiet", "HEAD", "--", "v12/kernel"]).returncode != 0:
        print("warning: uncommitted v12/kernel changes are not included in the release", flush=True)
    run("go", "build", "-o", bootstrap, "./cmd/able", env=env, cwd=GO)
    run(bootstrap, "__release-runtime", runtime, env=env, cwd=work)
    ecj = eclipse_compiler(args.ecj)
    write_bundle(bundle, stdlib, kernel, None, ecj, revision)

    overlay = work / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {
        str(PAYLOAD / runtime.name): str(runtime),
        str(PAYLOAD / bundle.name): str(bundle),
    }}))
    stage = work / "able-stage"
    run("go", "build", "-overlay", overlay, "-o", stage, "./cmd/able", env=env, cwd=GO)
    root = subprocess.check_output([stage, "__release-root"], cwd=work, env=env, text=True).strip()
    entry = Path(root) / "stdlib/src/repl.able"
    run(stage, "__jvm-compile", "-typecheck", "strict", "-o", repl, entry, env=env, cwd=work)
    write_bundle(bundle, stdlib, kernel, relocatable_repl(repl, work), ecj, revision)

    binary = work / "able"
    run("go", "build", "-overlay", overlay, "-o", binary, "./cmd/able", env=env, cwd=GO)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.NamedTemporaryFile(dir=args.output.parent, prefix=".able-", delete=False) as destination:
        staged = Path(destination.name)
    try:
        shutil.copy2(binary, staged)
        staged.replace(args.output)
    finally:
        staged.unlink(missing_ok=True)
    print(f"built {args.output}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--java-home", type=Path, default=os.getenv("JAVA_HOME"),
                        help="build JDK with javac (default JAVA_HOME)")
    parser.add_argument("--stdlib", type=Path, default=ROOT.parent / "able-stdlib",
                        help="canonical stdlib Git checkout")
    parser.add_argument("--stdlib-ref", default=STDLIB_REF, help="pinned stdlib Git revision")
    parser.add_argument("--ecj", type=Path, help="local ECJ 3.44.0 JAR instead of downloading")
    parser.add_argument("--output", type=Path, default=ROOT / "target/release/able")
    args = parser.parse_args()
    if args.java_home is None or not (args.java_home / "bin/javac").is_file():
        parser.error("--java-home must name a build JDK with javac")
    args.java_home = args.java_home.resolve()
    args.stdlib = args.stdlib.resolve()
    args.output = args.output.resolve()
    with tempfile.TemporaryDirectory(prefix="able-release-") as directory:
        build(args, Path(directory))


if __name__ == "__main__":
    main()
