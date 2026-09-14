# Reconciled current compiled scorecard

- Applications: 66
- Able processes: 330
- Go processes: 330
- Promotion eligible preserved rows: 66/66

| Benchmark | Able mean | Go mean | Able / Go |
|---|---:|---:|---:|
| fib | 3.1220 s | 3.1444 s | 0.9929x |
| binarytrees | 11.0800 s | 12.7663 s | 0.8679x |
| matrixmultiply | 0.9880 s | 0.9757 s | 1.0126x |
| quicksort | 1.5080 s | 2.4865 s | 0.6065x |
| sudoku_masks | 0.9440 s | 0.6315 s | 1.4949x |
| i_before_e | 0.0420 s | 0.0590 s | 0.7119x |
| base64 | 2.0920 s | 2.5653 s | 0.8155x |
| backup_dedup | 0.0320 s | 0.0102 s | 3.1373x |
| binary_event_log | 0.0520 s | 0.0080 s | 6.5000x |
| json | 0.5880 s | 1.6114 s | 0.3649x |
| monte_carlo_pi | 0.1180 s | 0.2262 s | 0.5217x |
| pidigits | 1.0680 s | 1.2558 s | 0.8505x |
| mandelbrot | 0.0720 s | 0.0497 s | 1.4487x |
| reverse_complement | 0.0320 s | 0.0181 s | 1.7680x |
| k_nucleotide | 1.2800 s | 0.0609 s | 21.0181x |
| nbody | 0.0800 s | 0.0370 s | 2.1622x |
| tapelang_alphabet | 3.2900 s | 3.0163 s | 1.0907x |
| distance_field | 0.0320 s | 0.0209 s | 1.5311x |
| rms_norm | 0.0320 s | 0.0136 s | 2.3529x |
| fasta_generation | 0.0320 s | 0.0162 s | 1.9753x |
| fixed_width_128 | 0.0800 s | 0.0076 s | 10.5263x |
| rational_series | 0.0520 s | 0.0163 s | 3.1902x |
| wide_integer_records | 0.0620 s | 0.0350 s | 1.7714x |
| word_frequency | 0.0320 s | 0.0074 s | 4.3243x |
| document_audit | 0.0220 s | 0.0048 s | 4.5833x |
| lexical_rollup | 0.0320 s | 0.0047 s | 6.8085x |
| channel_rollup | 0.0300 s | 0.0070 s | 4.2857x |
| future_pipeline | 0.0300 s | 0.0073 s | 4.1096x |
| future_await_race | 0.0320 s | 0.0043 s | 7.4419x |
| await_channel_mux | 0.0820 s | 0.0053 s | 15.4717x |
| mutex_ledger | 0.0220 s | 0.0051 s | 4.3137x |
| mutex_await_journal | 0.0220 s | 0.0043 s | 5.1163x |
| mutex_work_queue | 0.0320 s | 0.0043 s | 7.4419x |
| regex_suffix_audit | 0.0420 s | 0.0044 s | 9.5455x |
| regex_set_audit | 0.0420 s | 0.0046 s | 9.1304x |
| regex_stream_audit | 0.0420 s | 0.0044 s | 9.5455x |
| log_routing_redaction | 0.0420 s | 0.0041 s | 10.2439x |
| config_validation_extraction | 0.0320 s | 0.0037 s | 8.6486x |
| unicode_scalar_pipeline | 0.0840 s | 0.0112 s | 7.5000x |
| array_slice_window | 0.0220 s | 0.0052 s | 4.2308x |
| dependency_plan | 0.0220 s | 0.0044 s | 5.0000x |
| discrete_event_simulation | 0.0320 s | 0.0164 s | 1.9512x |
| inventory_reconciliation | 0.1020 s | 0.0109 s | 9.3578x |
| option_result_config | 0.0320 s | 0.0050 s | 6.4000x |
| concurrent_text_index | 0.0380 s | 0.0079 s | 4.8101x |
| validated_job_pipeline | 0.0620 s | 0.0048 s | 12.9167x |
| dependency_wave_validation | 0.0320 s | 0.0055 s | 5.8182x |
| concurrent_event_routing | 0.0320 s | 0.0061 s | 5.2459x |
| concurrent_document_pipeline | 0.0220 s | 0.0051 s | 4.3137x |
| concurrent_stencil_reduction | 0.0280 s | 0.0059 s | 4.7458x |
| concurrent_signal_dispatch | 0.0260 s | 0.0066 s | 3.9394x |
| concurrent_transform_chain | 0.0300 s | 0.0064 s | 4.6875x |
| concurrent_policy_callbacks | 0.0300 s | 0.0045 s | 6.6667x |
| concurrent_graph_visitors | 0.0220 s | 0.0044 s | 5.0000x |
| concurrent_audio_voices | 0.0220 s | 0.0044 s | 5.0000x |
| concurrent_packet_codecs | 0.0220 s | 0.0044 s | 5.0000x |
| concurrent_scene_tiles | 0.0220 s | 0.0042 s | 5.2381x |
| concurrent_tree_folds | 0.0220 s | 0.0041 s | 5.3659x |
| concurrent_state_machines | 0.0220 s | 0.0039 s | 5.6410x |
| concurrent_stateful_pipeline | 0.0320 s | 0.0064 s | 5.0000x |
| manifest_normalization | 0.0300 s | 0.0066 s | 4.5455x |
| policy_record_dispatch | 0.0700 s | 0.0076 s | 9.2105x |
| sensor_calibration | 0.0300 s | 0.0075 s | 4.0000x |
| transaction_ledger_audit | 0.0300 s | 0.0103 s | 2.9126x |
| generic_slot_buffer | 0.0200 s | 0.0071 s | 2.8169x |
| versioned_telemetry_pipeline | 0.8160 s | 0.3000 s | 2.7200x |
