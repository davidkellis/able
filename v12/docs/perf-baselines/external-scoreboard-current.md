# External Application Scoreboard

- Source measurements through: `2026-08-03T15:21:08.410418Z`
- Scope: verifier-backed Able application launches only; tree-walker is intentionally excluded from this performance target.
- Guard: each source scorecard records its process count, CPU-affinity when used, runtime settings, and per-process timeout.
- Compiled: `9/66` selected rankable rows meet the 95%-of-Go target.
- Bytecode: `4/66` selected rankable rows meet both 95%-of-Python and 95%-of-Ruby targets.
- Canonical Able source fingerprints: `132` row fingerprints in JSON; `132` came from the measured source report and the remainder are current-source legacy fingerprints.
- Verifier/declared-input contracts: `132` row fingerprints in JSON; `132` were captured before the timed launch and the remainder are current-contract legacy reconstructions.
- Canonical stdlib runtime sources: `70` `.able` files, tree SHA-256 `6a412c872ee66752de7c4417a5eda99806a7631da3b880c55574c6a640b82d9b`; Git `219eff222c28406487231713753641bc49ee5b9a` (dirty).
- Strict candidate selection: `132` reviewed benchmark/mode rows, SHA-256 `17d7babe33c64c1f17eef97eaabf7bbfba156b0bba20062fd7617e32b259f7fb`; timeout rows remain in full status.
- Matched reference source fingerprints: `198` comparison fingerprints in JSON; `198` came from measured reference reports and the remainder are current-source legacy fingerprints.
- `unranked` means a partial, timed-out, failed, or unavailable matched run/reference; it is never counted as a pass or fail.
- `Unranked reason` identifies whether the Able launch or its required reference prevents ranking; reference-unavailable does not infer why that source has no valid ratio.

| Benchmark | Mode | Able status | Able (s) | Go / ratio | Python / ratio | Ruby / ratio | Target | Unranked reason |
| --- | --- | --- | ---: | --- | --- | --- | --- | --- |
| `fib` | `compiled` | `verified` | 3.1220 | 3.1444 / 0.99x | n/a | n/a | `meets` | — |
| `binarytrees` | `compiled` | `verified` | 11.0800 | 12.7663 / 0.87x | n/a | n/a | `meets` | — |
| `matrixmultiply` | `compiled` | `verified` | 0.9880 | 0.9757 / 1.01x | n/a | n/a | `meets` | — |
| `quicksort` | `compiled` | `verified` | 1.5080 | 2.4865 / 0.61x | n/a | n/a | `meets` | — |
| `sudoku_masks` | `compiled` | `verified` | 0.9440 | 0.6315 / 1.49x | n/a | n/a | `miss` | — |
| `i_before_e` | `compiled` | `verified` | 0.0420 | 0.0590 / 0.71x | n/a | n/a | `meets` | — |
| `base64` | `compiled` | `verified` | 2.0920 | 2.5653 / 0.82x | n/a | n/a | `meets` | — |
| `backup_dedup` | `compiled` | `verified` | 0.0320 | 0.0102 / 3.14x | n/a | n/a | `miss` | — |
| `binary_event_log` | `compiled` | `verified` | 0.0520 | 0.0080 / 6.50x | n/a | n/a | `miss` | — |
| `json` | `compiled` | `verified` | 0.5880 | 1.6114 / 0.36x | n/a | n/a | `meets` | — |
| `monte_carlo_pi` | `compiled` | `verified` | 0.1180 | 0.2262 / 0.52x | n/a | n/a | `meets` | — |
| `pidigits` | `compiled` | `verified` | 1.0680 | 1.2558 / 0.85x | n/a | n/a | `meets` | — |
| `mandelbrot` | `compiled` | `verified` | 0.0720 | 0.0497 / 1.45x | n/a | n/a | `miss` | — |
| `reverse_complement` | `compiled` | `verified` | 0.0320 | 0.0181 / 1.77x | n/a | n/a | `miss` | — |
| `k_nucleotide` | `compiled` | `verified` | 1.2800 | 0.0609 / 21.02x | n/a | n/a | `miss` | — |
| `nbody` | `compiled` | `verified` | 0.0800 | 0.0370 / 2.16x | n/a | n/a | `miss` | — |
| `tapelang_alphabet` | `compiled` | `verified` | 3.2900 | 3.0163 / 1.09x | n/a | n/a | `miss` | — |
| `distance_field` | `compiled` | `verified` | 0.0320 | 0.0209 / 1.53x | n/a | n/a | `miss` | — |
| `rms_norm` | `compiled` | `verified` | 0.0320 | 0.0136 / 2.35x | n/a | n/a | `miss` | — |
| `fasta_generation` | `compiled` | `verified` | 0.0320 | 0.0162 / 1.98x | n/a | n/a | `miss` | — |
| `fixed_width_128` | `compiled` | `verified` | 0.0800 | 0.0076 / 10.53x | n/a | n/a | `miss` | — |
| `rational_series` | `compiled` | `verified` | 0.0520 | 0.0163 / 3.19x | n/a | n/a | `miss` | — |
| `wide_integer_records` | `compiled` | `verified` | 0.0620 | 0.0350 / 1.77x | n/a | n/a | `miss` | — |
| `word_frequency` | `compiled` | `verified` | 0.0320 | 0.0074 / 4.32x | n/a | n/a | `miss` | — |
| `document_audit` | `compiled` | `verified` | 0.0220 | 0.0048 / 4.58x | n/a | n/a | `miss` | — |
| `lexical_rollup` | `compiled` | `verified` | 0.0320 | 0.0047 / 6.81x | n/a | n/a | `miss` | — |
| `channel_rollup` | `compiled` | `verified` | 0.0300 | 0.0070 / 4.29x | n/a | n/a | `miss` | — |
| `future_pipeline` | `compiled` | `verified` | 0.0300 | 0.0073 / 4.11x | n/a | n/a | `miss` | — |
| `future_await_race` | `compiled` | `verified` | 0.0320 | 0.0043 / 7.44x | n/a | n/a | `miss` | — |
| `await_channel_mux` | `compiled` | `verified` | 0.0820 | 0.0053 / 15.47x | n/a | n/a | `miss` | — |
| `mutex_ledger` | `compiled` | `verified` | 0.0220 | 0.0051 / 4.31x | n/a | n/a | `miss` | — |
| `mutex_await_journal` | `compiled` | `verified` | 0.0220 | 0.0043 / 5.12x | n/a | n/a | `miss` | — |
| `mutex_work_queue` | `compiled` | `verified` | 0.0320 | 0.0043 / 7.44x | n/a | n/a | `miss` | — |
| `regex_suffix_audit` | `compiled` | `verified` | 0.0420 | 0.0044 / 9.55x | n/a | n/a | `miss` | — |
| `regex_set_audit` | `compiled` | `verified` | 0.0420 | 0.0046 / 9.13x | n/a | n/a | `miss` | — |
| `regex_stream_audit` | `compiled` | `verified` | 0.0420 | 0.0044 / 9.55x | n/a | n/a | `miss` | — |
| `log_routing_redaction` | `compiled` | `verified` | 0.0420 | 0.0041 / 10.24x | n/a | n/a | `miss` | — |
| `config_validation_extraction` | `compiled` | `verified` | 0.0320 | 0.0037 / 8.65x | n/a | n/a | `miss` | — |
| `unicode_scalar_pipeline` | `compiled` | `verified` | 0.0840 | 0.0112 / 7.50x | n/a | n/a | `miss` | — |
| `array_slice_window` | `compiled` | `verified` | 0.0220 | 0.0052 / 4.23x | n/a | n/a | `miss` | — |
| `dependency_plan` | `compiled` | `verified` | 0.0220 | 0.0044 / 5.00x | n/a | n/a | `miss` | — |
| `discrete_event_simulation` | `compiled` | `verified` | 0.0320 | 0.0164 / 1.95x | n/a | n/a | `miss` | — |
| `inventory_reconciliation` | `compiled` | `verified` | 0.1020 | 0.0109 / 9.36x | n/a | n/a | `miss` | — |
| `option_result_config` | `compiled` | `verified` | 0.0320 | 0.0050 / 6.40x | n/a | n/a | `miss` | — |
| `concurrent_text_index` | `compiled` | `verified` | 0.0380 | 0.0079 / 4.81x | n/a | n/a | `miss` | — |
| `validated_job_pipeline` | `compiled` | `verified` | 0.0620 | 0.0048 / 12.92x | n/a | n/a | `miss` | — |
| `dependency_wave_validation` | `compiled` | `verified` | 0.0320 | 0.0055 / 5.82x | n/a | n/a | `miss` | — |
| `concurrent_event_routing` | `compiled` | `verified` | 0.0320 | 0.0061 / 5.25x | n/a | n/a | `miss` | — |
| `concurrent_document_pipeline` | `compiled` | `verified` | 0.0220 | 0.0051 / 4.31x | n/a | n/a | `miss` | — |
| `concurrent_stencil_reduction` | `compiled` | `verified` | 0.0280 | 0.0059 / 4.75x | n/a | n/a | `miss` | — |
| `concurrent_signal_dispatch` | `compiled` | `verified` | 0.0260 | 0.0066 / 3.94x | n/a | n/a | `miss` | — |
| `concurrent_transform_chain` | `compiled` | `verified` | 0.0300 | 0.0064 / 4.69x | n/a | n/a | `miss` | — |
| `concurrent_policy_callbacks` | `compiled` | `verified` | 0.0300 | 0.0045 / 6.67x | n/a | n/a | `miss` | — |
| `concurrent_graph_visitors` | `compiled` | `verified` | 0.0220 | 0.0044 / 5.00x | n/a | n/a | `miss` | — |
| `concurrent_audio_voices` | `compiled` | `verified` | 0.0220 | 0.0044 / 5.00x | n/a | n/a | `miss` | — |
| `concurrent_packet_codecs` | `compiled` | `verified` | 0.0220 | 0.0044 / 5.00x | n/a | n/a | `miss` | — |
| `concurrent_scene_tiles` | `compiled` | `verified` | 0.0220 | 0.0042 / 5.24x | n/a | n/a | `miss` | — |
| `concurrent_tree_folds` | `compiled` | `verified` | 0.0220 | 0.0041 / 5.37x | n/a | n/a | `miss` | — |
| `concurrent_state_machines` | `compiled` | `verified` | 0.0220 | 0.0039 / 5.64x | n/a | n/a | `miss` | — |
| `concurrent_stateful_pipeline` | `compiled` | `verified` | 0.0320 | 0.0064 / 5.00x | n/a | n/a | `miss` | — |
| `manifest_normalization` | `compiled` | `verified` | 0.0300 | 0.0066 / 4.55x | n/a | n/a | `miss` | — |
| `policy_record_dispatch` | `compiled` | `verified` | 0.0700 | 0.0076 / 9.21x | n/a | n/a | `miss` | — |
| `sensor_calibration` | `compiled` | `verified` | 0.0300 | 0.0075 / 4.00x | n/a | n/a | `miss` | — |
| `transaction_ledger_audit` | `compiled` | `verified` | 0.0300 | 0.0103 / 2.91x | n/a | n/a | `miss` | — |
| `generic_slot_buffer` | `compiled` | `verified` | 0.0200 | 0.0071 / 2.82x | n/a | n/a | `miss` | — |
| `versioned_telemetry_pipeline` | `compiled` | `verified` | 0.8160 | 0.3000 / 2.72x | n/a | n/a | `miss` | — |
| `fib` | `bytecode` | `verified` | 0.2240 | n/a | 5.3779 / 0.04x | 4.2102 / 0.05x | `meets` | — |
| `binarytrees` | `bytecode` | `verified` | 11.9640 | n/a | 0.5736 / 20.86x | 0.5706 / 20.97x | `miss` | — |
| `matrixmultiply` | `bytecode` | `verified` | 0.8500 | n/a | 3.1556 / 0.27x | 2.9754 / 0.29x | `meets` | — |
| `quicksort` | `bytecode` | `verified` | 12.7260 | n/a | 0.6842 / 18.60x | 0.6378 / 19.95x | `miss` | — |
| `sudoku_masks` | `bytecode` | `verified` | 25.6580 | n/a | 1.8199 / 14.10x | 2.1608 / 11.87x | `miss` | — |
| `i_before_e` | `bytecode` | `verified` | 0.5320 | n/a | 0.0819 / 6.50x | 0.1182 / 4.50x | `miss` | — |
| `base64` | `bytecode` | `verified` | 2.7200 | n/a | 3.7278 / 0.73x | 2.3467 / 1.16x | `miss` | — |
| `backup_dedup` | `bytecode` | `verified` | 1.8080 | n/a | 0.2250 / 8.04x | 0.1291 / 14.00x | `miss` | — |
| `binary_event_log` | `bytecode` | `verified` | 6.0080 | n/a | 0.1766 / 34.02x | 0.2709 / 22.18x | `miss` | — |
| `json` | `bytecode` | `verified` | 0.7880 | n/a | 2.5969 / 0.30x | 1.6684 / 0.47x | `meets` | — |
| `monte_carlo_pi` | `bytecode` | `verified` | 2.7540 | n/a | 1.4855 / 1.85x | 1.5328 / 1.80x | `miss` | — |
| `pidigits` | `bytecode` | `verified` | 2.5060 | n/a | 4.0013 / 0.63x | 10.0006 / 0.25x | `meets` | — |
| `mandelbrot` | `bytecode` | `verified` | 6.5120 | n/a | 1.2157 / 5.36x | 1.9118 / 3.41x | `miss` | — |
| `reverse_complement` | `bytecode` | `verified` | 3.4240 | n/a | 0.0249 / 137.51x | 0.0786 / 43.56x | `miss` | — |
| `k_nucleotide` | `bytecode` | `verified` | 44.7220 | n/a | 1.2890 / 34.70x | 1.2372 / 36.15x | `miss` | — |
| `nbody` | `bytecode` | `verified` | 9.2180 | n/a | 0.2021 / 45.61x | 0.3465 / 26.60x | `miss` | — |
| `tapelang_alphabet` | `bytecode` | `verified` | 21.5720 | n/a | 0.6373 / 33.85x | 0.7584 / 28.44x | `miss` | — |
| `distance_field` | `bytecode` | `verified` | 5.8320 | n/a | 0.5944 / 9.81x | 0.3203 / 18.21x | `miss` | — |
| `rms_norm` | `bytecode` | `verified` | 4.7380 | n/a | 0.8700 / 5.45x | 0.5295 / 8.95x | `miss` | — |
| `fasta_generation` | `bytecode` | `verified` | 1.7420 | n/a | 0.2038 / 8.55x | 0.3125 / 5.57x | `miss` | — |
| `fixed_width_128` | `bytecode` | `verified` | 8.4980 | n/a | 0.3352 / 25.35x | 0.6135 / 13.85x | `miss` | — |
| `rational_series` | `bytecode` | `verified` | 4.1260 | n/a | 0.0970 / 42.54x | 0.1387 / 29.75x | `miss` | — |
| `wide_integer_records` | `bytecode` | `verified` | 5.8120 | n/a | 0.0636 / 91.38x | 0.1394 / 41.69x | `miss` | — |
| `word_frequency` | `bytecode` | `verified` | 1.4540 | n/a | 0.0179 / 81.23x | 0.0507 / 28.68x | `miss` | — |
| `document_audit` | `bytecode` | `verified` | 0.3100 | n/a | 0.0134 / 23.13x | 0.0398 / 7.79x | `miss` | — |
| `lexical_rollup` | `bytecode` | `verified` | 0.4180 | n/a | 0.0161 / 25.96x | 0.0456 / 9.17x | `miss` | — |
| `channel_rollup` | `bytecode` | `verified` | 0.4480 | n/a | 0.0379 / 11.82x | 0.0524 / 8.55x | `miss` | — |
| `future_pipeline` | `bytecode` | `verified` | 0.5340 | n/a | 0.0560 / 9.54x | 0.0643 / 8.30x | `miss` | — |
| `future_await_race` | `bytecode` | `verified` | 0.1420 | n/a | 0.0283 / 5.02x | 0.0503 / 2.82x | `miss` | — |
| `await_channel_mux` | `bytecode` | `verified` | 0.2280 | n/a | 0.1104 / 2.07x | 0.0901 / 2.53x | `miss` | — |
| `mutex_ledger` | `bytecode` | `verified` | 0.3900 | n/a | 0.0309 / 12.62x | 0.0490 / 7.96x | `miss` | — |
| `mutex_await_journal` | `bytecode` | `verified` | 0.2140 | n/a | 0.0193 / 11.09x | 0.0415 / 5.16x | `miss` | — |
| `mutex_work_queue` | `bytecode` | `verified` | 0.3920 | n/a | 0.0247 / 15.87x | 0.0446 / 8.79x | `miss` | — |
| `regex_suffix_audit` | `bytecode` | `verified` | 3.6940 | n/a | 0.0173 / 213.53x | 0.0406 / 90.99x | `miss` | — |
| `regex_set_audit` | `bytecode` | `verified` | 4.3380 | n/a | 0.0201 / 215.82x | 0.0455 / 95.34x | `miss` | — |
| `regex_stream_audit` | `bytecode` | `verified` | 3.6500 | n/a | 0.0181 / 201.66x | 0.0431 / 84.69x | `miss` | — |
| `log_routing_redaction` | `bytecode` | `verified` | 3.2400 | n/a | 0.0172 / 188.37x | 0.0441 / 73.47x | `miss` | — |
| `config_validation_extraction` | `bytecode` | `verified` | 1.4260 | n/a | 0.0180 / 79.22x | 0.0397 / 35.92x | `miss` | — |
| `unicode_scalar_pipeline` | `bytecode` | `verified` | 3.8060 | n/a | 0.2169 / 17.55x | 0.3095 / 12.30x | `miss` | — |
| `array_slice_window` | `bytecode` | `verified` | 0.7220 | n/a | 0.0273 / 26.45x | 0.0571 / 12.64x | `miss` | — |
| `dependency_plan` | `bytecode` | `verified` | 0.4880 | n/a | 0.0163 / 29.94x | 0.0464 / 10.52x | `miss` | — |
| `discrete_event_simulation` | `bytecode` | `verified` | 4.8160 | n/a | 0.1668 / 28.87x | 0.1987 / 24.24x | `miss` | — |
| `inventory_reconciliation` | `bytecode` | `verified` | 2.6080 | n/a | 0.0703 / 37.10x | 0.0922 / 28.29x | `miss` | — |
| `option_result_config` | `bytecode` | `verified` | 0.8660 | n/a | 0.0180 / 48.11x | 0.0450 / 19.24x | `miss` | — |
| `concurrent_text_index` | `bytecode` | `verified` | 0.6640 | n/a | 0.0620 / 10.71x | 0.0760 / 8.74x | `miss` | — |
| `validated_job_pipeline` | `bytecode` | `verified` | 0.3800 | n/a | 0.0212 / 17.92x | 0.0437 / 8.70x | `miss` | — |
| `dependency_wave_validation` | `bytecode` | `verified` | 0.5080 | n/a | 0.0294 / 17.28x | 0.0456 / 11.14x | `miss` | — |
| `concurrent_event_routing` | `bytecode` | `verified` | 3.1060 | n/a | 0.0307 / 101.17x | 0.0502 / 61.87x | `miss` | — |
| `concurrent_document_pipeline` | `bytecode` | `verified` | 0.2920 | n/a | 0.0186 / 15.70x | 0.0415 / 7.04x | `miss` | — |
| `concurrent_stencil_reduction` | `bytecode` | `verified` | 1.8900 | n/a | 0.0852 / 22.18x | 0.0938 / 20.15x | `miss` | — |
| `concurrent_signal_dispatch` | `bytecode` | `verified` | 1.4880 | n/a | 0.0617 / 24.12x | 0.0777 / 19.15x | `miss` | — |
| `concurrent_transform_chain` | `bytecode` | `verified` | 2.7880 | n/a | 0.1217 / 22.91x | 0.1271 / 21.94x | `miss` | — |
| `concurrent_policy_callbacks` | `bytecode` | `verified` | 0.4380 | n/a | 0.0505 / 8.67x | 0.0489 / 8.96x | `miss` | — |
| `concurrent_graph_visitors` | `bytecode` | `verified` | 1.2100 | n/a | 0.0670 / 18.06x | 0.0575 / 21.04x | `miss` | — |
| `concurrent_audio_voices` | `bytecode` | `verified` | 1.4480 | n/a | 0.1298 / 11.16x | 0.1186 / 12.21x | `miss` | — |
| `concurrent_packet_codecs` | `bytecode` | `verified` | 0.7820 | n/a | 0.0888 / 8.81x | 0.0887 / 8.82x | `miss` | — |
| `concurrent_scene_tiles` | `bytecode` | `verified` | 0.6640 | n/a | 0.0744 / 8.92x | 0.0725 / 9.16x | `miss` | — |
| `concurrent_tree_folds` | `bytecode` | `verified` | 0.4760 | n/a | 0.0680 / 7.00x | 0.0663 / 7.18x | `miss` | — |
| `concurrent_state_machines` | `bytecode` | `verified` | 0.3540 | n/a | 0.0624 / 5.67x | 0.0564 / 6.28x | `miss` | — |
| `concurrent_stateful_pipeline` | `bytecode` | `verified` | 0.4640 | n/a | 0.0656 / 7.07x | 0.0520 / 8.92x | `miss` | — |
| `manifest_normalization` | `bytecode` | `verified` | 1.5580 | n/a | 0.0171 / 91.11x | 0.0500 / 31.16x | `miss` | — |
| `policy_record_dispatch` | `bytecode` | `verified` | 7.7540 | n/a | 0.0214 / 362.34x | 0.0447 / 173.47x | `miss` | — |
| `sensor_calibration` | `bytecode` | `verified` | 2.7100 | n/a | 0.0270 / 100.37x | 0.0679 / 39.91x | `miss` | — |
| `transaction_ledger_audit` | `bytecode` | `verified` | 4.8060 | n/a | 0.0326 / 147.42x | 0.0843 / 57.01x | `miss` | — |
| `generic_slot_buffer` | `bytecode` | `verified` | 2.3180 | n/a | 0.2015 / 11.50x | 0.1080 / 21.46x | `miss` | — |
| `versioned_telemetry_pipeline` | `bytecode` | `verified` | 3.1660 | n/a | 0.1902 / 16.65x | 0.1153 / 27.46x | `miss` | — |

## Source scorecards

- `v12/docs/perf-baselines/2026-08-03-compiled-closure-refresh-scorecard.json` — `custom` (`2026-08-03T13:44:25.818051Z`)
- `v12/docs/perf-baselines/2026-08-03-bytecode-frontier-refresh-scorecard.json` — `coverage` (`2026-08-03T15:21:08.410418Z`)

Regenerate after a new verifier-backed source scorecard with:

```sh
just bench-scoreboard
```

To replace the selected sources, pass each new scorecard explicitly, for example
`just bench-scoreboard --input path/to/compiled.json --input path/to/bytecode.json`.

Validate the checked-in report without running performance workloads with:

```sh
just bench-scoreboard-check
```
