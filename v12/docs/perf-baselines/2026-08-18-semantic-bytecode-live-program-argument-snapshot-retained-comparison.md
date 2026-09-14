# External Benchmark Comparison

- Generated: `2026-08-18T07:03:01.141270Z`
- External results: `/home/david/sync/projects/benchmarks/results.json`
- Fresh Python/Ruby reference rows: `/var/tmp/able-v12-program-args-20260818/interpreter-refs.json`
- Fresh Go reference rows: `/var/tmp/able-v12-program-args-20260818/go-refs.json`
- Suite: `custom`
- Able benchmarks: `concurrent_audio_voices, concurrent_packet_codecs, concurrent_scene_tiles, concurrent_state_machines, concurrent_stateful_pipeline, concurrent_tree_folds`
- Able modes: `semantic-bytecode`
- `semantic-bytecode` requires traced pre-start semantic selection on every successful sample; legacy fallback is a failed sample.
- Reference languages: `go, python, ruby`
- CPU pool: `0-15` (each row records its resolved catalog budget)

| Benchmark | Mode | Able Status | Validation | Stdout SHA-256 | Able Real (s) | go Real (s) | Able/go | python Real (s) | Able/python | ruby Real (s) | Able/ruby |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `concurrent_audio_voices` | `semantic-bytecode` | ok (5) | verified (5) | 6ec28390bc9c749cf18e4a6fbd4bc03154345e1acf0a2f6601baab16884a6e28 | 1.6120 | n/a | n/a | 0.1085 | 14.86x | 0.0994 | 16.22x |
| `concurrent_packet_codecs` | `semantic-bytecode` | ok (5) | verified (5) | cf10b00cfd2619f5162ee99687f8e059e9333c4597169846846468fa20c230a5 | 1.2560 | n/a | n/a | 0.0723 | 17.37x | 0.0707 | 17.77x |
| `concurrent_scene_tiles` | `semantic-bytecode` | ok (5) | verified (5) | 2c60d0d812049ff61485905f50f92e678610e9708c24849927292dd7566a15fe | 0.5780 | n/a | n/a | 0.0611 | 9.46x | 0.0588 | 9.83x |
| `concurrent_state_machines` | `semantic-bytecode` | ok (5) | verified (5) | 96296c1ea028df4cae0d4dde3e2f8a91533b7bb4daf1f19a611ea9b0ec2b0103 | 0.3060 | n/a | n/a | 0.0525 | 5.83x | 0.0476 | 6.43x |
| `concurrent_stateful_pipeline` | `semantic-bytecode` | ok (5) | verified (5) | b76b6e24e86beed9a7fc734ccfdf62266d67dea722d758656456824ecee96b67 | 0.7060 | n/a | n/a | 0.0605 | 11.67x | 0.0471 | 14.99x |
| `concurrent_tree_folds` | `semantic-bytecode` | ok (5) | verified (5) | ea4c3694c769a63e64e13afa98ee33a5a2edcd8d1ec0cd821c01bb257b2166d7 | 0.3780 | n/a | n/a | 0.0562 | 6.73x | 0.0548 | 6.90x |
