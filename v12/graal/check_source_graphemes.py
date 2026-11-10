#!/usr/bin/env python3
"""Check shared-source grapheme operations against the Unicode 16 corpus."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile
import time


ROOT = Path(__file__).resolve().parents[2]
CORPUS = ROOT / "v12/interpreters/go/cmd/ablegraal/testdata/GraphemeBreakTest-16.0.0.txt"
HELPER = '''import able.text.string.*
import able.collections.array.*
import able.core.iteration.{IteratorEnd, SizedIterator}
fn verify_clusters(text:String,expected:Array String)->void {
 count:=expected.len()
 if (text.len_graphemes() as i32)!=count {raise "count"}
 split:=text.split("")
 if split.len()!=count {raise "split count"}
 it:=text.graphemes() as SizedIterator Grapheme
 index:=0
 while index < count {
  if (it.size() as i32)!=count-index {raise "size"}
  if (it.size() as i32)!=count-index {raise "size consumed"}
  it.next() match {
   case value:Grapheme=> {
    if value.as_string()!=expected.read_slot(index) {raise "cluster"}
    if (value.len_bytes() as i32)!=(expected.read_slot(index).len_bytes() as i32) {raise "byte length"}
   },
   case IteratorEnd=>{raise "early end"}
  }
  if split.read_slot(index)!=expected.read_slot(index) {raise "split cluster"}
  index=index+1
 }
 if it.size()!=0_u64 {raise "remaining"}
 it.next() match {case IteratorEnd=>void,case _=>{raise "late end"}}
 it.close()
 if it.size()!=0_u64 {raise "closed"}
}
fn main()->void {
'''


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def cases():
    result = []
    for line in CORPUS.read_text().splitlines():
        if line.startswith("#"):
            continue
        for case in line.split(";"):
            if not case.strip():
                continue
            clusters, current = [], ""
            for token in case.split():
                if token == "÷":
                    if current:
                        clusters.append(current)
                        current = ""
                elif token != "×":
                    current += chr(int(token, 16))
            result.append(("".join(clusters), clusters))
    return result


def literal(text):
    return '"' + "".join('\\u{' + format(ord(c), 'x') + '}' for c in text) + '"'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--compiler", required=True, type=Path)
    parser.add_argument("--reference", required=True, type=Path)
    parser.add_argument("--home", required=True, type=Path)
    parser.add_argument("--java", type=Path, default=Path.home() / ".sdkman/candidates/java/current/bin/java")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    env = dict(os.environ, ABLE_HOME=str(args.home.resolve()), ABLE_SOURCE_ROOT_ONLY="1")
    report = {"compiler_sha256": digest(args.compiler), "reference_sha256": digest(args.reference),
              "harness_sha256": digest(Path(__file__)), "corpus_sha256": digest(CORPUS), "runs": []}
    expected_cases = cases()
    report["cases"] = len(expected_cases)
    with tempfile.TemporaryDirectory(prefix="able-source-graphemes-", dir="/var/tmp") as tmp:
        for start in range(0, len(expected_cases), 50):
            group = expected_cases[start:start + 50]
            directory = Path(tmp) / str(start)
            directory.mkdir()
            (directory / "package.yml").write_text("name: unicode_cases\n")
            source = HELPER + "\n".join("verify_clusters(" + literal(text) + ",[" +
                ",".join(literal(part) for part in clusters) + "])" for text, clusters in group)
            expected = "unicode cases " + str(len(group)) + "\n"
            source += '\nprint("' + expected.strip() + '")\n}\n'
            entry, jar = directory / "main.able", directory / "program.jar"
            entry.write_text(source)
            commands = [(mode, [str(args.reference.resolve()), "--exec-mode=" + mode, str(entry)])
                        for mode in ("treewalker", "bytecode")]
            commands += [("compile", [str(args.compiler.resolve()), "-o", str(jar), str(entry)]),
                         ("jvm", [str(args.java.resolve()), "-jar", str(jar)])]
            for mode, command in commands:
                began = time.monotonic()
                process = subprocess.run(command, cwd=directory, env=env, capture_output=True, text=True, timeout=45)
                row = {"start": start, "cases": len(group), "mode": mode, "command": command,
                       "exit": process.returncode, "stdout": process.stdout, "stderr": process.stderr,
                       "seconds": time.monotonic() - began, "source_sha256": digest(entry), "source": source}
                report["runs"].append(row)
                args.output.write_text(json.dumps(report, indent=2) + "\n")
                if process.returncode or (mode != "compile" and process.stdout != expected):
                    raise RuntimeError(row)
            print(start, len(group), "all modes pass", flush=True)
    report["complete"] = True
    args.output.write_text(json.dumps(report, indent=2) + "\n")
    print("All", len(expected_cases), "cases pass in both Go modes and JVM", flush=True)


if __name__ == "__main__":
    main()
