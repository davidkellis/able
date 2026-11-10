import json
import unittest

from bench_records import merge, records


class BenchmarkRecordsTests(unittest.TestCase):
    def output(self, warmups=2, allocation=4):
        return "\n".join(json.dumps(row) for row in [
            {"phase": "install", "ns": 900},
            *({"phase": "warmup", "ns": 100, "checksum": 7} for _ in range(warmups)),
            {"phase": "sample", "ns": 20, "checksum": 7, "allocated_bytes": allocation},
            {"phase": "sample", "ns": 40, "checksum": 7, "allocated_bytes": allocation},
        ])

    def test_compact_preserves_measurements_and_excludes_warmup_storage(self):
        output = self.output(warmups=10000)
        inline, compact = records(output, 2, 7), records(output, 2, 7, compact=True)
        self.assertEqual(len(compact["records"]), 3)
        self.assertEqual(len(inline["records"]), 10003)
        for key in ("mean_ns", "mean_allocated_bytes", "warmup_records", "warmup_total_ns", "warmup_checksum"):
            self.assertEqual(compact[key], inline[key])
        self.assertEqual(compact["mean_ns"], 30)
        self.assertEqual(compact["warmup_total_ns"], 1000000)

    def test_every_warmup_checksum_is_checked(self):
        output = self.output().replace('"checksum": 7', '"checksum": 9', 1)
        for compact in (False, True):
            with self.subTest(compact=compact), self.assertRaisesRegex(RuntimeError, "checksum in warmup"):
                records(output, 2, 7, compact)

    def test_every_sample_checksum_and_count_is_checked(self):
        rows = [json.loads(line) for line in self.output().splitlines()]
        rows[-1]["checksum"] = 9
        with self.assertRaisesRegex(RuntimeError, "checksum in sample"):
            records("\n".join(json.dumps(row) for row in rows), 2, 7, True)
        with self.assertRaisesRegex(RuntimeError, "samples"):
            records(self.output(), 3, 7, True)

    def test_merge_preserves_cohorts_and_summaries_without_serializing(self):
        for compact in (False, True):
            with self.subTest(compact=compact):
                processes = [dict(records(self.output(warmups=n), 2, 7, compact), cohort=i) for i, n in enumerate((2, 3))]
                report = merge(processes, 4, 7)
                self.assertEqual(report["warmup_records"], 5)
                self.assertEqual(report["warmup_total_ns"], 500)
                self.assertEqual(report["process_mean_ns"], [30, 30])
                self.assertEqual(report["mean_ns"], 30)
                self.assertEqual({row["cohort"] for row in report["records"]}, {0, 1})

    def test_unknown_allocation_is_preserved(self):
        self.assertIsNone(records(self.output(allocation=-1), 2, 7, True)["mean_allocated_bytes"])


if __name__ == "__main__":
    unittest.main()
