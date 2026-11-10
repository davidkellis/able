# Result value contexts — 2026-10-30

The Go checker accepts valid success/Error alternatives in `!T` arguments,
overloads and explicit/tail returns. Both legacy Error-name return fallbacks
are removed; negative returns fail statically before execution. Full JVM short
passes (361.181s), both full strict Go suites pass (131.037s/130.533s), and
checker/parser/AST, focused short AOT Result checks and scoped vet pass.
Fresh compatibility is 409/442 with every preceding input/oracle/status unchanged.
Exact controls pass 24/24; all 73 checksum smokes pass with 179 unchanged inputs.
Compiler/reference rebuilds match their selected source closure. Retained quota
failures precede successful disk-backed Go/Java temporary-directory runs.

No qualified timing window exists. The repository wrapper retains its historical
spec fingerprint failure. Captured storage, other compiler/runtime boundaries,
full specification coverage and warmed native-speed qualification remain open.

See [design and continuation](../../design/graalvm-result-value-contexts.md),
[source manifest](2026-10-30-graal-result-value-contexts-source-manifest.json) and
[evidence index](2026-10-30-graal-result-value-contexts-evidence-index.json).
