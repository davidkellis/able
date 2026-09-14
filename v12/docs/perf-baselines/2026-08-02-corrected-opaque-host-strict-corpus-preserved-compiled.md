# Preserved compiled cohort comparison

Two-phase protocol: build all binaries first, then time 2 cohorts with 5 runs each. Cohort spread limit: 15.0%.

| Benchmark | Able mean | Cohort spread | Go mean | Able / Go | Eligible |
|---|---:|---:|---:|---:|:---:|
| fib | 3.7180 s | 1.1905% | 3.4306 s | 1.0838x | yes |
| binarytrees | 11.1660 s | 6.3193% | 11.1497 s | 1.0015x | yes |
| matrixmultiply | 1.2250 s | 4.8495% | 0.9772 s | 1.2536x | yes |
| quicksort | 1.9430 s | 0.3093% | 2.7157 s | 0.7155x | yes |
| sudoku_masks | 1.7150 s | 10.9471% | 0.7367 s | 2.3279x | yes |
| i_before_e | 0.0610 s | 10.3448% | 0.0626 s | 0.9744x | yes |
| base64 | 2.4670 s | 6.2709% | 2.6798 s | 0.9206x | yes |
| backup_dedup | 0.0560 s | 15.3846% | 0.0115 s | 4.8696x | no |
| binary_event_log | 0.0810 s | 13.1579% | 0.0095 s | 8.5263x | yes |
| json | 0.7160 s | 5.7471% | 1.6067 s | 0.4456x | yes |
| monte_carlo_pi | 0.1790 s | 5.7471% | 0.2173 s | 0.8237x | yes |
| pidigits | 1.5150 s | 25.1114% | 1.3270 s | 1.1417x | no |
| mandelbrot | 0.0840 s | 33.3333% | 0.0582 s | 1.4433x | no |
| reverse_complement | 0.0470 s | 13.6364% | 0.0169 s | 2.7811x | yes |
| k_nucleotide | 1.7240 s | 8.7167% | 0.0682 s | 25.2786x | yes |
| nbody | 0.0910 s | 11.6279% | 0.0417 s | 2.1823x | yes |
| tapelang_alphabet | 3.9430 s | 14.4100% | 3.2507 s | 1.2130x | yes |
| distance_field | 0.0380 s | 11.1111% | 0.0150 s | 2.5333x | yes |
| rms_norm | 0.0370 s | 17.6471% | 0.0130 s | 2.8462x | no |
| fasta_generation | 0.0500 s | 0.0000% | 0.0155 s | 3.2258x | yes |
| fixed_width_128 | 0.1060 s | 16.3265% | 0.0061 s | 17.3770x | no |
| rational_series | 0.0690 s | 22.5806% | 0.0148 s | 4.6622x | no |
| wide_integer_records | 0.0840 s | 15.3846% | 0.0274 s | 3.0657x | no |
| word_frequency | 0.0420 s | 10.0000% | 0.0063 s | 6.6667x | yes |
| document_audit | 0.0360 s | 25.0000% | 0.0052 s | 6.9231x | no |
| lexical_rollup | 0.0450 s | 14.2857% | 0.0056 s | 8.0357x | yes |
| channel_rollup | 0.0460 s | 9.0909% | 0.0075 s | 6.1333x | yes |
| future_pipeline | 0.0440 s | 20.0000% | 0.0072 s | 6.1111x | no |
| future_await_race | 0.0450 s | 4.5455% | 0.0050 s | 9.0000x | yes |
| await_channel_mux | 0.1380 s | 15.6250% | 0.0057 s | 24.2105x | no |
| mutex_ledger | 0.0440 s | 0.0000% | 0.0059 s | 7.4576x | yes |
| mutex_await_journal | 0.0370 s | 17.6471% | 0.0050 s | 7.4000x | no |
| mutex_work_queue | 0.0460 s | 9.0909% | 0.0051 s | 9.0196x | yes |
| regex_suffix_audit | 0.0630 s | 3.2258% | 0.0052 s | 12.1154x | yes |
| regex_set_audit | 0.0610 s | 3.3333% | 0.0057 s | 10.7018x | yes |
| regex_stream_audit | 0.0520 s | 16.6667% | 0.0057 s | 9.1228x | no |
| log_routing_redaction | 0.0530 s | 3.8462% | 0.0050 s | 10.6000x | yes |
| config_validation_extraction | 0.0430 s | 38.8889% | 0.0056 s | 7.6786x | no |
| unicode_scalar_pipeline | 0.1260 s | 13.5593% | 0.0104 s | 12.1154x | yes |
| array_slice_window | 0.0370 s | 46.6667% | 0.0049 s | 7.5510x | no |
| dependency_plan | 0.0260 s | 60.0000% | 0.0042 s | 6.1905x | no |
| discrete_event_simulation | 0.0470 s | 23.8095% | 0.0151 s | 3.1126x | no |
| inventory_reconciliation | 0.1340 s | 12.6984% | 0.0095 s | 14.1053x | yes |
| option_result_config | 0.0430 s | 4.7619% | 0.0046 s | 9.3478x | yes |
| concurrent_text_index | 0.0570 s | 3.5714% | 0.0073 s | 7.8082x | yes |
| validated_job_pipeline | 0.0870 s | 2.3256% | 0.0052 s | 16.7308x | yes |
| dependency_wave_validation | 0.0510 s | 12.5000% | 0.0062 s | 8.2258x | yes |
| concurrent_event_routing | 0.0510 s | 12.5000% | 0.0061 s | 8.3607x | yes |
| concurrent_document_pipeline | 0.0380 s | 11.1111% | 0.0045 s | 8.4444x | yes |
| concurrent_stencil_reduction | 0.0420 s | 10.0000% | 0.0059 s | 7.1186x | yes |
| concurrent_signal_dispatch | 0.0420 s | 10.0000% | 0.0071 s | 5.9155x | yes |
| concurrent_transform_chain | 0.0460 s | 0.0000% | 0.0064 s | 7.1875x | yes |
| concurrent_policy_callbacks | 0.0380 s | 37.5000% | 0.0054 s | 7.0370x | no |
| concurrent_graph_visitors | 0.0350 s | 18.7500% | 0.0050 s | 7.0000x | no |
| concurrent_audio_voices | 0.0370 s | 5.5556% | 0.0052 s | 7.1154x | yes |
| concurrent_packet_codecs | 0.0370 s | 5.5556% | 0.0044 s | 8.4091x | yes |
| concurrent_scene_tiles | 0.0380 s | 11.1111% | 0.0046 s | 8.2609x | yes |
| concurrent_tree_folds | 0.0370 s | 5.5556% | 0.0050 s | 7.4000x | yes |
| concurrent_state_machines | 0.0380 s | 0.0000% | 0.0047 s | 8.0851x | yes |
| concurrent_stateful_pipeline | 0.0480 s | 0.0000% | 0.0059 s | 8.1356x | yes |
| manifest_normalization | 0.0400 s | 10.5263% | 0.0055 s | 7.2727x | yes |
| policy_record_dispatch | 0.0940 s | 8.8889% | 0.0058 s | 16.2069x | yes |
| sensor_calibration | 0.0460 s | 19.0476% | 0.0055 s | 8.3636x | no |
| transaction_ledger_audit | 0.0500 s | 0.0000% | 0.0079 s | 6.3291x | yes |
| generic_slot_buffer | 0.0470 s | 13.6364% | 0.0064 s | 7.3438x | yes |
| versioned_telemetry_pipeline | 2.4330 s | 6.0119% | 0.2301 s | 10.5737x | yes |

Overall promotion eligible: **no**
