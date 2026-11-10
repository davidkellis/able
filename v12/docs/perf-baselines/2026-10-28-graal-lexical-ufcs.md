# Lexical UFCS checkpoint

Started 2026-10-28; final verification completed 2026-10-29.

Compatibility is 372/412 with the current frozen canonical library and 359/412
with the older library; all 411 preceding fixture inputs, expected outputs and
passes are preserved. No fresh timing window is accepted. No continuous idle
admission on the shared host; no measurement started. The last accepted
preceding score remains 50/57; current 59-workload performance is unverified.
Full v12 and universal warmed execution within 1.02 times native Go remain
unmet.

The selected compiler is `/var/tmp/ablegraal-v12-lexical-ufcs-selected3` (SHA-256 `232e612a3374edb9b81a938a50e71608881646d8a0e9634c18f9b4ae1e1c8948`).
The checked Go reference is `/var/tmp/able-graal-lexical-ufcs-go-ref3` (SHA-256 `71d86c921728a531d24e1abe4f33dab0598ce40a95e08b84e51f8d1295edfeaf`).
Both reproduce byte for byte from frozen overlays. The immutable parent is
`2026-10-28-graal-local-named-functions-quiet-retry-source-manifest.json` with SHA-256 `fd1e08c9d1e988eb00c96e7a4774beffa656988891d674f727ab2724a1636856`.

Local named functions, first-class aliases, callable parameters, generic receiver
inference, explicit arguments, captures, implicit receiver syntax and typed bound
and partial calls now use lexical UFCS lookup. Keep callable loads before argument
evaluation. Stable inherent re-exports count their original declaration once;
distinct equal-signature callables retain ambiguity. See the
[implementation and remaining scope](../../design/graalvm-lexical-ufcs.md).

Full JVM short suite, both full strict Go interpreter packages, full checker and
vet pass. Five source fixtures pass checked tree-walker/bytecode CLIs, compilation
and verified JVM execution. All 1,093 Unicode cases pass. The historical root
wrapper still fails its performance-ledger assertion (expected current, observed
invalidated); retain the failing output rather than report the wrapper green.

The first full JVM run found an existing implicit-read unit-test collision. Keep
the original source and reference results: tree-walker ambiguity, preceding
bytecode success. Rename the unrelated alias only in that positive unit test,
retain its expected output, and add an explicit ambiguity test. No shared fixture
source or expected output was changed. The first canonical run found duplicate
inherent re-exports. The first full Go run found overly broad frame fallback and
lost UFCS receiver specificity. Keep those failed runs and all three candidates.
Final complete checks supersede them.

The cancellation fixture 12_04 is still nondeterministic: twenty independent JVM
runs under each library produce two distinct outputs. Retain those records and
aggregate failures into the final matrices. A preliminary single-run pass is not
a scheduler fix. The separate inferred local recursive-return probe still prints
15 in both checked Go modes and fails JVM lowering; retain that negative probe.

No fresh timing window is accepted. No continuous idle admission on the shared
host; no measurement started. The last accepted preceding score remains 50/57;
current 59-workload performance is unverified.

An isolated stateless named-function sharing experiment remains unselected. Its
focused tests pass, but concurrent diagnostic timing still misses the target.
Keep its source overlay, binary and raw controls separately; do not count the
short diagnostic as acceptance. Profile general finite callable selection and
branch/call simplification next. Preserve all 59 comparisons and 130 controls.

Continue local recursive return inference and overload declarations, runtime
identity for mutable callable aliases, dynamic/nominal ABI, erased evidence,
contextual/eval and host/async gaps. Public String iterator size and the complete
227-heading normative review remain open. All unsupported and unverified cases
remain failures for mission completion.
