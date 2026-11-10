# Lexical pipe receiver correction — 2026-10-30

Compiler SHA-256:
`654c77e797870d84fba5a61ab2a6c46976ef462b52a7b64af87ea58c265ba147`.
Reference CLI SHA-256:
`1e1e615e465f343ca0f54efb86138b388d4bcd3dd75d9d74b786afa67aab51c2`.
Both closed-overlay builds match. The specification remains unchanged.

Full JVM short tests pass (545.929s), both full strict Go suites pass
(237.685s/237.029s), and complete checker/parser/AST suites plus scoped vet pass.
Compatibility is 406/439. One preceding source example is corrected, every
preceding expected result is unchanged, and no passing row regresses. Independent
pipe probes pass 24/24; the separate first-parameter rebinding boundary still
fails both Go modes while passing the JVM.

All 73 checksum smokes pass with all 179 existing inputs unchanged, retaining
146 warmup and 730 timed checksums. No complete qualified timing window was
attempted and no previous score transfers. Historical performance closures are
now correctly selected as invalidated; their snapshots and measurements remain
unchanged. The wrapper exposes a separate stale census input digest.

Full v12, full repository acceptance and universal warmed 1.02 remain unmet.

[Design and remaining work](../../design/graalvm-lexical-pipe-receivers.md) ·
[Source manifest](2026-10-30-graal-lexical-pipe-receivers-source-manifest.json)
