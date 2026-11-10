# Lexical UFCS artifact reconstruction correction

2026-10-29. This supplements the checkpoint begun on 2026-10-28. Implementation,
selected binaries, fixture results and performance status remain unchanged.

The original trial script reused the intermediate compiler/reference reproduction
output filenames across three candidates. The selected binaries and each frozen
source tree were preserved. The first independent audit correctly rejected the
historical reproduction records when those reused paths contained a later build.
Preserve that failed audit and the original records.

Rebuild every compiler/reference pair to a candidate-specific output path. When
rebuilding an earlier snapshot, hide Go files added after that candidate through
empty overlay replacements; a frozen overlay must not accidentally discover
new files from the current workspace. All six fresh reconstructions match their
original selected hashes exactly.

The immutable implementation manifest remains SHA-256
`17d99aa057a4ebbf6f59b5612ae2e567f84433973400bb8c6388e3e4ba900d68`.
The correction maps each historical reproduction record to its unique verified
artifact. The second independent audit verifies source, snapshot, dependency,
artifact and fixture bindings, including all three trials, all 411 preceding
fixture inputs/oracles/passes and all 130 benchmark source/harness controls.
The frontier inventory additionally includes the frozen kernel source (131
inputs total); the first publication script's count assertion is preserved.

The source-bound leaf proof is
[the reconstruction manifest](../docs/perf-baselines/2026-10-28-graal-lexical-ufcs-reconstruction-source-manifest.json).
Its audit is
[the corrected independent audit](../docs/perf-baselines/2026-10-28-graal-lexical-ufcs-independent-audit2.json).
Use its unique trial overlays and outputs when reconstructing intermediate builds.
The optional future timing input-audit script also distinguishes 130 benchmark
controls from the 131-entry frontier inventory.

Always include the candidate identifier in output paths and freeze the complete
source-file inventory, including absence of files introduced by later candidates.
Keep historical command records separate from authoritative current artifact
locations. Add a correction proof rather than rewrite the earlier evidence.

Full v12 and universal warmed execution within 1.02 times native Go remain unmet.
The current matrices report 372/412 and 359/412. Full JVM, both full strict Go
interpreter suites, checker/vet and 1,093 Unicode cases pass; the historical root
ledger assertion persists. No fresh timing measurement started because quiet
admission failed. The last accepted preceding performance score remains 50/57.

[Implementation and remaining work](graalvm-lexical-ufcs.md).
