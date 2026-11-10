# Implicit parameter storage — 2026-10-30

The Go references now follow the current explicit first-parameter binding after
reassignment, through aliases, shadowing and captured writes. Both full strict
Go suites pass (158.144s/156.327s); complete checker/parser/AST suites, focused
JVM tests and scoped vet pass. The old/new exact-source CLI comparison retains
the preceding wrong value `3` and the corrected `9`.

The Graal compiler binary is unchanged at `654c77e797870d84...`. Compatibility
extends to 407/440 by checking all 439 preceding input/oracle hashes against that
identical artifact and executing the new fixture. The full matrix was not rerun.
The prior full JVM suite and 73 checksum smokes have the same artifact and
unchanged benchmark inputs; they remain explicitly qualified retained evidence.

No timing window was attempted. Full v12, the repository gate and universal
warmed 1.02 remain unmet. The stale census digest remains open.

[Design and qualification](../../design/graalvm-implicit-parameter-storage.md) ·
[Source manifest](2026-10-30-graal-implicit-parameter-storage-source-manifest.json)
