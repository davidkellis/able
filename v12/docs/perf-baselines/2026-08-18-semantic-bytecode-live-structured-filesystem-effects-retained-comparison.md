# External Benchmark Comparison

- Generated: `2026-08-18T18:56:54.232028Z`
- External results: `/home/david/sync/projects/benchmarks/results.json`
- Fresh Python/Ruby reference rows: `/var/tmp/able-semantic-fs.DmfLQo/refs.json`
- Suite: `custom`
- Able benchmarks: `channel_rollup, concurrent_document_pipeline, concurrent_stencil_reduction, concurrent_signal_dispatch, concurrent_transform_chain, concurrent_policy_callbacks, sensor_calibration`
- Able modes: `bytecode, semantic-bytecode`
- `semantic-bytecode` requires traced pre-start semantic selection on every successful sample; legacy fallback is a failed sample.
- Reference languages: `python, ruby`
- CPU pool: `2` (each row records its resolved catalog budget)

| Benchmark | Mode | Able Status | Validation | Stdout SHA-256 | Able Real (s) | python Real (s) | Able/python | ruby Real (s) | Able/ruby |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `channel_rollup` | `bytecode` | ok (5) | verified (5) | a6a1f91069e8c95a38fba1a3cb7fb3f582434245605091f200ee90cdb190e604 | 0.4580 | 0.0358 | 12.79x | 0.0458 | 10.00x |
| `channel_rollup` | `semantic-bytecode` | ok (5) | verified (5) | a6a1f91069e8c95a38fba1a3cb7fb3f582434245605091f200ee90cdb190e604 | 14.4400 | 0.0358 | 403.35x | 0.0458 | 315.28x |
| `concurrent_document_pipeline` | `bytecode` | ok (5) | verified (5) | 60b369f137cf022522072c4abfd911091aa3c77597528906f58b62610f438120 | 0.2220 | 0.0183 | 12.13x | 0.0387 | 5.74x |
| `concurrent_document_pipeline` | `semantic-bytecode` | ok (5) | verified (5) | 60b369f137cf022522072c4abfd911091aa3c77597528906f58b62610f438120 | 15.6360 | 0.0183 | 854.43x | 0.0387 | 404.03x |
| `concurrent_stencil_reduction` | `bytecode` | ok (5) | verified (5) | 42870ec44f0b8a860e066ec155ce13e2916bbff632d74a5c87704f7f81fa4a3b | 1.4200 | 0.0697 | 20.37x | 0.0870 | 16.32x |
| `concurrent_stencil_reduction` | `semantic-bytecode` | ok (5) | verified (5) | 42870ec44f0b8a860e066ec155ce13e2916bbff632d74a5c87704f7f81fa4a3b | 0.8480 | 0.0697 | 12.17x | 0.0870 | 9.75x |
| `concurrent_signal_dispatch` | `bytecode` | ok (5) | verified (5) | cb24d4b4ebe05455c69d9232b5bee08e27e1f864776c80996a0253ece9d69d94 | 1.2260 | 0.0567 | 21.62x | 0.0720 | 17.03x |
| `concurrent_signal_dispatch` | `semantic-bytecode` | ok (5) | verified (5) | cb24d4b4ebe05455c69d9232b5bee08e27e1f864776c80996a0253ece9d69d94 | 0.7420 | 0.0567 | 13.09x | 0.0720 | 10.31x |
| `concurrent_transform_chain` | `bytecode` | ok (5) | verified (5) | 4695dbb758688b107a6c7917406311bad54f32f2f42310b2e6c2f58702468f57 | 2.1500 | 0.1103 | 19.49x | 0.1098 | 19.58x |
| `concurrent_transform_chain` | `semantic-bytecode` | ok (5) | verified (5) | 4695dbb758688b107a6c7917406311bad54f32f2f42310b2e6c2f58702468f57 | 1.3640 | 0.1103 | 12.37x | 0.1098 | 12.42x |
| `concurrent_policy_callbacks` | `bytecode` | ok (5) | verified (5) | 7f1eeebf4548e851a416d06dddf41316bb9ebd4baa5f0e9e6b5265405883f210 | 0.3240 | 0.0448 | 7.23x | 0.0429 | 7.55x |
| `concurrent_policy_callbacks` | `semantic-bytecode` | ok (5) | verified (5) | 7f1eeebf4548e851a416d06dddf41316bb9ebd4baa5f0e9e6b5265405883f210 | 0.9040 | 0.0448 | 20.18x | 0.0429 | 21.07x |
| `sensor_calibration` | `bytecode` | ok (5) | verified (5) | e96cf1e366228f34478289660b4478b345bc069ac6e6633900d9805f0340edbb | 2.1480 | 0.0238 | 90.25x | 0.0614 | 34.98x |
| `sensor_calibration` | `semantic-bytecode` | ok (5) | verified (5) | e96cf1e366228f34478289660b4478b345bc069ac6e6633900d9805f0340edbb | 18.2080 | 0.0238 | 765.04x | 0.0614 | 296.55x |
