# External Benchmark Comparison

- Generated: `2026-08-03T15:21:08.410418Z`
- External results: `/home/david/sync/projects/benchmarks/results.json`
- Fresh Python/Ruby reference rows: `v12/docs/perf-baselines/2026-08-03-bytecode-frontier-refresh-python-ruby-references.json`
- Suite: `coverage`
- Able benchmarks: `fib, binarytrees, matrixmultiply, quicksort, sudoku_masks, i_before_e, base64, backup_dedup, binary_event_log, json, monte_carlo_pi, pidigits, mandelbrot, reverse_complement, k_nucleotide, nbody, tapelang_alphabet, distance_field, rms_norm, fasta_generation, fixed_width_128, rational_series, wide_integer_records, word_frequency, document_audit, lexical_rollup, channel_rollup, future_pipeline, future_await_race, await_channel_mux, mutex_ledger, mutex_await_journal, mutex_work_queue, regex_suffix_audit, regex_set_audit, regex_stream_audit, log_routing_redaction, config_validation_extraction, unicode_scalar_pipeline, array_slice_window, dependency_plan, discrete_event_simulation, inventory_reconciliation, option_result_config, concurrent_text_index, validated_job_pipeline, dependency_wave_validation, concurrent_event_routing, concurrent_document_pipeline, concurrent_stencil_reduction, concurrent_signal_dispatch, concurrent_transform_chain, concurrent_policy_callbacks, concurrent_graph_visitors, concurrent_audio_voices, concurrent_packet_codecs, concurrent_scene_tiles, concurrent_tree_folds, concurrent_state_machines, concurrent_stateful_pipeline, manifest_normalization, policy_record_dispatch, sensor_calibration, transaction_ledger_audit, generic_slot_buffer, versioned_telemetry_pipeline`
- Able modes: `bytecode`
- Reference languages: `python, ruby`
- CPU pool: `15` (each row records its resolved catalog budget)

| Benchmark | Mode | Able Status | Validation | Stdout SHA-256 | Able Real (s) | python Real (s) | Able/python | ruby Real (s) | Able/ruby |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `fib` | `bytecode` | ok (5) | verified (5) | a9c936c441fe6280cabd79ab1abac782a93ac7ad3495f87b8040d653a046ff36 | 0.2240 | 5.3779 | 0.04x | 4.2102 | 0.05x |
| `binarytrees` | `bytecode` | ok (5) | verified (5) | 92b6df65f712164fc10a53dbc1085312406b233110001316a85b78ed0a16cfab | 11.9640 | 0.5736 | 20.86x | 0.5706 | 20.97x |
| `matrixmultiply` | `bytecode` | ok (5) | verified (5) | 4841d03fe93e0d4db2f42144f0a035ad7b5443bfdfca828012d5dbeed584a144 | 0.8500 | 3.1556 | 0.27x | 2.9754 | 0.29x |
| `quicksort` | `bytecode` | ok (5) | verified (5) | 88148e21399796b608b9762acf30ecb3a1d938a57a60945c20653dc74c6b3e60 | 12.7260 | 0.6842 | 18.60x | 0.6378 | 19.95x |
| `sudoku_masks` | `bytecode` | ok (5) | verified (5) | 9354bc257cae59f24fce2f106308db1c36a10976f52089fa54a6d50b7e50b506 | 25.6580 | 1.8199 | 14.10x | 2.1608 | 11.87x |
| `i_before_e` | `bytecode` | ok (5) | verified (5) | 981f0d37a277be25f359c097e10df2ef68009fea2d3e322aeed3a65d0fbaca39 | 0.5320 | 0.0819 | 6.50x | 0.1182 | 4.50x |
| `base64` | `bytecode` | ok (5) | verified (5) | 5f4c00cd811078942fc98cd5dbca3b47fac2f8d8210f07ea116c1a7c0d6ac316 | 2.7200 | 3.7278 | 0.73x | 2.3467 | 1.16x |
| `backup_dedup` | `bytecode` | ok (5) | verified (5) | bf4d5c89239bd78c6dcb9d755b8df4e90bc092c2a64bf15e45786e815918504e | 1.8080 | 0.2250 | 8.04x | 0.1291 | 14.00x |
| `binary_event_log` | `bytecode` | ok (5) | verified (5) | fb075dc8606582c1e6a1d5e520fa8dda237fc7304044b84b3f8f3a2c6b1c36e9 | 6.0080 | 0.1766 | 34.02x | 0.2709 | 22.18x |
| `json` | `bytecode` | ok (5) | verified (5) | 7cbf9736119f7683d59646bea566591a2ef278db54286b8e2525aa39e907839e | 0.7880 | 2.5969 | 0.30x | 1.6684 | 0.47x |
| `monte_carlo_pi` | `bytecode` | ok (5) | verified (5) | dab6ddc0a42f6644dd620c574b8b552697477be92433e886b7116ec8723123d2 | 2.7540 | 1.4855 | 1.85x | 1.5328 | 1.80x |
| `pidigits` | `bytecode` | ok (5) | verified (5) | bdfa7b6c756d96492f472f97aee9cc139bee954d271eacedfd7ace5d2875f06c | 2.5060 | 4.0013 | 0.63x | 10.0006 | 0.25x |
| `mandelbrot` | `bytecode` | ok (5) | verified (5) | d1560cadc49ab9dca30a4cfbe4123c1fcc0240ed80de27ad37d7fcc97159173e | 6.5120 | 1.2157 | 5.36x | 1.9118 | 3.41x |
| `reverse_complement` | `bytecode` | ok (5) | verified (5) | db06a593d68950aa91293fb57ffed87ad57040c4ac7ab81ae9dc43d50b400bb7 | 3.4240 | 0.0249 | 137.51x | 0.0786 | 43.56x |
| `k_nucleotide` | `bytecode` | ok (5) | verified (5) | d628623daa677c00673df8d4961d14eb271b4112cdcb65b8233f07b69d7b49b8 | 44.7220 | 1.2890 | 34.70x | 1.2372 | 36.15x |
| `nbody` | `bytecode` | ok (5) | verified (5) | 2fbaf2f7d37b8b9be70d2ee8f8fb8c5ac6d91c030077463353667e2e3fad5208 | 9.2180 | 0.2021 | 45.61x | 0.3465 | 26.60x |
| `tapelang_alphabet` | `bytecode` | ok (5) | verified (5) | a8ac3a1054c1aa7ac25f9b1e652a96a7ac86a1c1130687fc53b90e20c766d149 | 21.5720 | 0.6373 | 33.85x | 0.7584 | 28.44x |
| `distance_field` | `bytecode` | ok (5) | verified (5) | cdaaf4451b236346af59b6a407f3136da96004e0c7c39c165546b7b9b21eda94 | 5.8320 | 0.5944 | 9.81x | 0.3203 | 18.21x |
| `rms_norm` | `bytecode` | ok (5) | verified (5) | 255c3e1c7ae7f523918e96244a6ac395b58699c4d2220549b097702faaa1037b | 4.7380 | 0.8700 | 5.45x | 0.5295 | 8.95x |
| `fasta_generation` | `bytecode` | ok (5) | verified (5) | 2907f3fb66fea247549c0f26b5b5d5cd1940a055574b72dad344283e1eb0fd10 | 1.7420 | 0.2038 | 8.55x | 0.3125 | 5.57x |
| `fixed_width_128` | `bytecode` | ok (5) | verified (5) | eceabf5869b1abca8d6dd228b64a09f89e4e98ba8cabc4833ffee1218dafa56a | 8.4980 | 0.3352 | 25.35x | 0.6135 | 13.85x |
| `rational_series` | `bytecode` | ok (5) | verified (5) | 127f0f44ee4870b57a188a7948f80a0a5d14584a326c345a48d4285594069f0c | 4.1260 | 0.0970 | 42.54x | 0.1387 | 29.75x |
| `wide_integer_records` | `bytecode` | ok (5) | verified (5) | f373537521cc6bfb0fb9e1a1eb36eb93a057654b526a4521878bc269261713e5 | 5.8120 | 0.0636 | 91.38x | 0.1394 | 41.69x |
| `word_frequency` | `bytecode` | ok (5) | verified (5) | 7dc1dae393e2c070eb0b9c9e611e154b2e6cce1b4a4268aa1bc73f8ff0e2fd07 | 1.4540 | 0.0179 | 81.23x | 0.0507 | 28.68x |
| `document_audit` | `bytecode` | ok (5) | verified (5) | 0dad030a80c8a883cbb56fbcfebfd530d521075e15d5d91ba538bc93e66c0aab | 0.3100 | 0.0134 | 23.13x | 0.0398 | 7.79x |
| `lexical_rollup` | `bytecode` | ok (5) | verified (5) | a6a1f91069e8c95a38fba1a3cb7fb3f582434245605091f200ee90cdb190e604 | 0.4180 | 0.0161 | 25.96x | 0.0456 | 9.17x |
| `channel_rollup` | `bytecode` | ok (5) | verified (5) | a6a1f91069e8c95a38fba1a3cb7fb3f582434245605091f200ee90cdb190e604 | 0.4480 | 0.0379 | 11.82x | 0.0524 | 8.55x |
| `future_pipeline` | `bytecode` | ok (5) | verified (5) | 3db937fdd21b5719ab57c25679a1944e8f30128695c8edbfae4940aba7aa6d98 | 0.5340 | 0.0560 | 9.54x | 0.0643 | 8.30x |
| `future_await_race` | `bytecode` | ok (5) | verified (5) | 33297798eeb96d6d471a6afe97ec8a8bf09eda0ce30e13917aed1db40fb930e4 | 0.1420 | 0.0283 | 5.02x | 0.0503 | 2.82x |
| `await_channel_mux` | `bytecode` | ok (5) | verified (5) | 0a32fa2e9481ecb635562079d993288d911326d9f36aeea0d9d3058d1a494693 | 0.2280 | 0.1104 | 2.07x | 0.0901 | 2.53x |
| `mutex_ledger` | `bytecode` | ok (5) | verified (5) | 58f2e2fda882a7c1e5032a2f34c4d9d05f40ced51199c0be0672ecc4d4cf14e4 | 0.3900 | 0.0309 | 12.62x | 0.0490 | 7.96x |
| `mutex_await_journal` | `bytecode` | ok (5) | verified (5) | e6f87830a6a1bb1bf3889a6b77eae053bfd3630055a06dd8fd500201586bf61e | 0.2140 | 0.0193 | 11.09x | 0.0415 | 5.16x |
| `mutex_work_queue` | `bytecode` | ok (5) | verified (5) | 57d3c0d15899da95d375a749cfe34dcc6942eb82a45427f197b9244b85ff8e58 | 0.3920 | 0.0247 | 15.87x | 0.0446 | 8.79x |
| `regex_suffix_audit` | `bytecode` | ok (5) | verified (5) | b5d5ccfabbfd4dc5952406cb1c42d62b807f75828661c4c3774b251abe38380f | 3.6940 | 0.0173 | 213.53x | 0.0406 | 90.99x |
| `regex_set_audit` | `bytecode` | ok (5) | verified (5) | 3d8f861a312416f95b95d59be62614f0ffc7918e86fb984fe6035ca7b7b28da2 | 4.3380 | 0.0201 | 215.82x | 0.0455 | 95.34x |
| `regex_stream_audit` | `bytecode` | ok (5) | verified (5) | dd7801f0b104d8bd47aaef64d685bc65a06263851f12c8df8cf75260d09e717b | 3.6500 | 0.0181 | 201.66x | 0.0431 | 84.69x |
| `log_routing_redaction` | `bytecode` | ok (5) | verified (5) | 0d9585b01f83904fdf11d47b2902678c1718c8442ed1d84410d61d5d90f60bf4 | 3.2400 | 0.0172 | 188.37x | 0.0441 | 73.47x |
| `config_validation_extraction` | `bytecode` | ok (5) | verified (5) | c1aa99b9a13bb6e0c7731cb2aea77e300cd3cecc695df7fd4af90036939341d1 | 1.4260 | 0.0180 | 79.22x | 0.0397 | 35.92x |
| `unicode_scalar_pipeline` | `bytecode` | ok (5) | verified (5) | c9efadb7f22969600334daa4a4eed2edde38c8e86d2c81d354d6f3979c854eb9 | 3.8060 | 0.2169 | 17.55x | 0.3095 | 12.30x |
| `array_slice_window` | `bytecode` | ok (5) | verified (5) | 155f89122475c7b282637dbf2ecba6d19771d396e801b581cb1d1b0cef64103e | 0.7220 | 0.0273 | 26.45x | 0.0571 | 12.64x |
| `dependency_plan` | `bytecode` | ok (5) | verified (5) | 96dc74508d9b7a476bafdef453b11e11f2f70279c58ccaa5dcb6d85c529c4a38 | 0.4880 | 0.0163 | 29.94x | 0.0464 | 10.52x |
| `discrete_event_simulation` | `bytecode` | ok (5) | verified (5) | 6aebca9b31a78441438d2321290a7b66dc831ddbc7671d783e4a725aed6e7405 | 4.8160 | 0.1668 | 28.87x | 0.1987 | 24.24x |
| `inventory_reconciliation` | `bytecode` | ok (5) | verified (5) | 37dc8fb8d62ba404bd385852de356d7ccbd468da2b3d20b4f0a535263d6ffcf3 | 2.6080 | 0.0703 | 37.10x | 0.0922 | 28.29x |
| `option_result_config` | `bytecode` | ok (5) | verified (5) | 28e46b27a6dceeaa15968e9db7a6728f4a2b35f87a89ff7bf561db18cad53112 | 0.8660 | 0.0180 | 48.11x | 0.0450 | 19.24x |
| `concurrent_text_index` | `bytecode` | ok (5) | verified (5) | 3bdc437d713ad4ddcd2c37e7367ca95879766c927643a80803b3d0eba3c249d8 | 0.6640 | 0.0620 | 10.71x | 0.0760 | 8.74x |
| `validated_job_pipeline` | `bytecode` | ok (5) | verified (5) | ee5a3553094de6253bd71daaafd30e1db3eb9a17d11d3411b18ca652feafc40a | 0.3800 | 0.0212 | 17.92x | 0.0437 | 8.70x |
| `dependency_wave_validation` | `bytecode` | ok (5) | verified (5) | de00786abc00ecdc5be17fb12025be79aa7405a31b73c6c08ab7dbad9b555dc6 | 0.5080 | 0.0294 | 17.28x | 0.0456 | 11.14x |
| `concurrent_event_routing` | `bytecode` | ok (5) | verified (5) | 672e4542ce0d231428dd910348225e7c8b058824d7b8ceffbfb616d77a939d39 | 3.1060 | 0.0307 | 101.17x | 0.0502 | 61.87x |
| `concurrent_document_pipeline` | `bytecode` | ok (5) | verified (5) | 60b369f137cf022522072c4abfd911091aa3c77597528906f58b62610f438120 | 0.2920 | 0.0186 | 15.70x | 0.0415 | 7.04x |
| `concurrent_stencil_reduction` | `bytecode` | ok (5) | verified (5) | 42870ec44f0b8a860e066ec155ce13e2916bbff632d74a5c87704f7f81fa4a3b | 1.8900 | 0.0852 | 22.18x | 0.0938 | 20.15x |
| `concurrent_signal_dispatch` | `bytecode` | ok (5) | verified (5) | cb24d4b4ebe05455c69d9232b5bee08e27e1f864776c80996a0253ece9d69d94 | 1.4880 | 0.0617 | 24.12x | 0.0777 | 19.15x |
| `concurrent_transform_chain` | `bytecode` | ok (5) | verified (5) | 4695dbb758688b107a6c7917406311bad54f32f2f42310b2e6c2f58702468f57 | 2.7880 | 0.1217 | 22.91x | 0.1271 | 21.94x |
| `concurrent_policy_callbacks` | `bytecode` | ok (5) | verified (5) | 7f1eeebf4548e851a416d06dddf41316bb9ebd4baa5f0e9e6b5265405883f210 | 0.4380 | 0.0505 | 8.67x | 0.0489 | 8.96x |
| `concurrent_graph_visitors` | `bytecode` | ok (5) | verified (5) | 399e7fd8eae623db1fb6fe83ba5d08b46a747fca2d7e51ec6536aab65b50c9ee | 1.2100 | 0.0670 | 18.06x | 0.0575 | 21.04x |
| `concurrent_audio_voices` | `bytecode` | ok (5) | verified (5) | 6ec28390bc9c749cf18e4a6fbd4bc03154345e1acf0a2f6601baab16884a6e28 | 1.4480 | 0.1298 | 11.16x | 0.1186 | 12.21x |
| `concurrent_packet_codecs` | `bytecode` | ok (5) | verified (5) | cf10b00cfd2619f5162ee99687f8e059e9333c4597169846846468fa20c230a5 | 0.7820 | 0.0888 | 8.81x | 0.0887 | 8.82x |
| `concurrent_scene_tiles` | `bytecode` | ok (5) | verified (5) | 2c60d0d812049ff61485905f50f92e678610e9708c24849927292dd7566a15fe | 0.6640 | 0.0744 | 8.92x | 0.0725 | 9.16x |
| `concurrent_tree_folds` | `bytecode` | ok (5) | verified (5) | ea4c3694c769a63e64e13afa98ee33a5a2edcd8d1ec0cd821c01bb257b2166d7 | 0.4760 | 0.0680 | 7.00x | 0.0663 | 7.18x |
| `concurrent_state_machines` | `bytecode` | ok (5) | verified (5) | 96296c1ea028df4cae0d4dde3e2f8a91533b7bb4daf1f19a611ea9b0ec2b0103 | 0.3540 | 0.0624 | 5.67x | 0.0564 | 6.28x |
| `concurrent_stateful_pipeline` | `bytecode` | ok (5) | verified (5) | b76b6e24e86beed9a7fc734ccfdf62266d67dea722d758656456824ecee96b67 | 0.4640 | 0.0656 | 7.07x | 0.0520 | 8.92x |
| `manifest_normalization` | `bytecode` | ok (5) | verified (5) | 2d6d55d5a76f3e45c6eb4fc3c0b892c2c5d8e02f3e38fa916d4f1c9a1579e9cb | 1.5580 | 0.0171 | 91.11x | 0.0500 | 31.16x |
| `policy_record_dispatch` | `bytecode` | ok (5) | verified (5) | f15c66e53e4c89650ae12aff6c2f466f2cf0c7adb6ca3fe5be0127bfba217c05 | 7.7540 | 0.0214 | 362.34x | 0.0447 | 173.47x |
| `sensor_calibration` | `bytecode` | ok (5) | verified (5) | e96cf1e366228f34478289660b4478b345bc069ac6e6633900d9805f0340edbb | 2.7100 | 0.0270 | 100.37x | 0.0679 | 39.91x |
| `transaction_ledger_audit` | `bytecode` | ok (5) | verified (5) | aa5a4fe7f85ce13998797ef506647a93f16e0ee747613683268fd801d609c812 | 4.8060 | 0.0326 | 147.42x | 0.0843 | 57.01x |
| `generic_slot_buffer` | `bytecode` | ok (5) | verified (5) | 149cd95dcb57f9309c82ccd148336280f98baa95ea3d91ba34be7989fdab06fe | 2.3180 | 0.2015 | 11.50x | 0.1080 | 21.46x |
| `versioned_telemetry_pipeline` | `bytecode` | ok (5) | verified (5) | cd6312c6a89d2107854648f463d6bd7de9dc25b74d32fb5cd5ab65354df2418e | 3.1660 | 0.1902 | 16.65x | 0.1153 | 27.46x |
