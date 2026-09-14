#!/usr/bin/env python3
"""Fast contracts for trace-guarded semantic-bytecode measurements."""

from __future__ import annotations

import json
import subprocess
import tempfile
import unittest
from pathlib import Path


SCRIPT_DIR = Path(__file__).resolve().parent
REPO_ROOT = SCRIPT_DIR.parent
BENCH_PERF = SCRIPT_DIR / "bench_perf"
JSON_REPORT = SCRIPT_DIR / "bench_perf_json_report.py"


class SemanticModeTests(unittest.TestCase):
    def test_benchmark_mode_is_isolated_and_selection_guarded(self) -> None:
        source = BENCH_PERF.read_text(encoding="utf-8")
        self.assertIn("--exec-mode=semantic-bytecode", source)
        self.assertIn("ABLE_SEMANTIC_SELECTION_TRACE=1", source)
        self.assertIn('ABLE_SEMANTIC_IMAGE_CACHE_DIR="$workdir/semantic-images"', source)
        self.assertIn("selected before program evaluation", source)
        self.assertIn('record_sample "$mode" "$run_idx" "selection_failed"', source)

    def test_json_retains_selection_and_preparation_evidence(self) -> None:
        with tempfile.TemporaryDirectory() as raw_root:
            root = Path(raw_root)
            rows = root / "rows.tsv"
            validations = root / "validation.tsv"
            samples = root / "samples.tsv"
            output = root / "report.json"
            rows.write_text(
                "semantic-bytecode\t1\t0\t0\t0.1000\t0.0800\t0.0100\t1.00\n",
                encoding="utf-8",
            )
            validations.write_text(
                "semantic-bytecode\tverified\tverify.rb\t1\t0\tabcd\n",
                encoding="utf-8",
            )
            samples.write_text(
                "semantic-bytecode\t1\tok\t0.1\t0.08\t0.01\t1\tn/a\tn/a\tn/a\tabcd\tselected\tmiss\t12345\n",
                encoding="utf-8",
            )
            result = subprocess.run(
                [
                    "python3",
                    str(JSON_REPORT),
                    str(rows),
                    str(validations),
                    str(samples),
                    str(output),
                    "target.able",
                    str(root),
                    "1",
                    "30",
                    "30",
                    "semantic-bytecode",
                    "1",
                    "",
                    "",
                    "",
                    "goroutine",
                    "15",
                    "false",
                    "true",
                ],
                cwd=REPO_ROOT,
                text=True,
                capture_output=True,
                check=False,
            )
            self.assertEqual(result.returncode, 0, result.stderr)
            report = json.loads(output.read_text(encoding="utf-8"))
            self.assertTrue(report["semantic_selection_guarded"])
            sample = report["results"][0]["samples"][0]
            self.assertEqual(sample["semantic_selection"], "selected")
            self.assertEqual(sample["semantic_cache_status"], "miss")
            self.assertEqual(sample["semantic_preparation_ns"], 12345)


if __name__ == "__main__":
    unittest.main()
