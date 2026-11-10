"""The JVM corpus must use the Go harness's optional output assertions."""

import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import check_conformance as conformance
from check_conformance import execution_matches


class OutputContractTests(unittest.TestCase):
    def test_expected_failure_can_leave_diagnostic_unspecified(self):
        actual = {"exit": 1, "stdout": "try;ensure;\n", "stderr": "division by zero\n"}
        self.assertTrue(execution_matches(actual, {"exit": 1, "stdout": ["try;ensure;"]}))
        self.assertFalse(execution_matches(actual, {"exit": 0, "stdout": ["try;ensure;"]}))
        self.assertFalse(execution_matches(actual, {"exit": 1, "stdout": ["missing"]}))

    def test_explicit_empty_streams_remain_assertions(self):
        actual = {"exit": 0, "stdout": "unexpected\n", "stderr": "diagnostic\n"}
        self.assertTrue(execution_matches(actual, {}))
        self.assertFalse(execution_matches(actual, {"stdout": []}))
        self.assertFalse(execution_matches(actual, {"stderr": []}))
        self.assertTrue(execution_matches(actual, {"stdout": ["unexpected"],
                                                  "stderr": ["diagnostic"]}))

    def test_runtime_failure_needs_expected_exit(self):
        self.assertFalse(execution_matches({"exit": 1, "stdout": "", "stderr": ""}, {}))

    def test_source_setup_metadata_does_not_skip_runtime_assertions(self):
        for execution, expected in [
            ({"exit": 0, "stdout": "ok\n", "stderr": ""}, "pass"),
            ({"exit": 0, "stdout": "wrong\n", "stderr": ""}, "output_mismatch"),
            ({"exit": 1, "stdout": "", "stderr": "failed"}, "output_mismatch"),
        ]:
            with self.subTest(expected=expected), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                fixture = root / "fixture"
                fixture.mkdir()
                manifest = fixture / "manifest.json"
                manifest.write_text(json.dumps({"setup": ["support.able"],
                                               "expect": {"stdout": ["ok"], "exit": 0}}))
                (fixture / "main.able").write_text('fn main(){print("ok")}')
                compiled = {"exit": 0, "stdout": "", "stderr": ""}
                with patch.object(conformance, "ROOT", root), patch.object(
                    conformance, "invoke", side_effect=[compiled, execution]
                ) as invoke:
                    result = conformance.check_fixture(manifest, root / "compiler",
                                                       root / "java", root, 20, False)
                self.assertEqual(result["status"], expected)
                self.assertEqual(invoke.call_count, 2)

    def test_compile_only_cannot_pass_source_setup_fixture(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            manifest = root / "manifest.json"
            manifest.write_text(json.dumps({"setup": ["support.able"],
                                           "expect": {"exit": 0}}))
            with patch.object(conformance, "ROOT", root), patch.object(
                conformance, "invoke", return_value={"exit": 0, "stdout": "", "stderr": ""}
            ) as invoke:
                result = conformance.check_fixture(manifest, root / "compiler",
                                                   root / "java", root, 20, True)
            self.assertEqual(result["status"], "execution_unverified")
            self.assertEqual(invoke.call_count, 1)


if __name__ == "__main__":
    unittest.main()
