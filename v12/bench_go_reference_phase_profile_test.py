#!/usr/bin/env python3
"""Tests for the standalone Go reference phase-profile wrapper."""

from __future__ import annotations

import subprocess
import tempfile
import unittest
from pathlib import Path


SCRIPT = Path(__file__).with_name("bench_go_reference_phase_profile.py")


class GoReferencePhaseProfileTests(unittest.TestCase):
    def test_commented_main_declarations_are_ignored(self) -> None:
        source = """\
package main

func main() {
}

// func main() {
// }
"""
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            source_path = root / "reference.go"
            output_dir = root / "profiled"
            source_path.write_text(source, encoding="utf-8")

            subprocess.run(
                [
                    str(SCRIPT),
                    "--source",
                    str(source_path),
                    "--output-dir",
                    str(output_dir),
                ],
                check=True,
            )

            rewritten = (output_dir / "app.go").read_text(encoding="utf-8")
            self.assertEqual(rewritten.count("func benchmarkMain() {"), 1)
            self.assertIn("// func main() {", rewritten)


if __name__ == "__main__":
    unittest.main()
