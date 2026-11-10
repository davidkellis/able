# Inherent method parameter inference: validation and retained boundaries

Omitted parameter types on inherent functions now specialize through the same
pipeline as ordinary functions. Explicit source type arguments remain separate
from synthesized argument types in direct, static, partial and unbound method
calls. Owner constraints, private declaration scope, Future handles, typed
results and argument effects remain preserved, including runtime-defined code.
Full v12 conformance and universal warmed execution within 1.02x Go remain unmet.

Selected compiler SHA-256: `efcc00db590423a90fd6dc803c3680486737ec030edcb27e301ff4d1469857c9`.
The broad compiler and both closed rebuilds are byte-identical. Final source
closure revision 2 has eleven selected inputs: seven compiler files, one JVM
test, two new fixture files and the coverage index. Eight documents record the
result. Revision 2 changes only index ordering relative to broad revision 1.

Fresh full JVM short passes (620.846s, 1872 pass events). Both fresh full strict
Go interpreter suites pass (296.510s treewalker, 283.852s bytecode; 3208 pass
events each). Scoped vet and both byte-identical closed rebuilds pass. All 81
checksum smokes pass with 195 unchanged inputs, 162 warmup and 810 sample
checksums. Legacy compatibility is 422/455; every preceding 454 fixture source,
oracle and status is unchanged. The added shared fixture produces the same
24 lines across all three runtimes.

The remaining legacy results are 9 compile errors, 3 output mismatches,
10 diagnostic-unverified and 11 setup-unverified cases. Several compile errors
reject invalid v12 source or unsupported host-specific bodies; this compatibility
count is not a normative completeness score. All 227 normative heading reviews
remain unverified. The root runner retains its three historical native-hot-tier
spec-fingerprint failures; no historical evidence has been rewritten.

The 24 verifier-backed exact JVM programs pass. Strict Go output agreement is
11/24 per mode. Raw records distinguish six `Self` construction failures,
four static-factory explicit-arity differences, one static callable-context
checker rejection and two debug-format-only Future differences. The common
fixture avoids these unrelated boundaries and passes all three runtimes.
Three failed initial shared drafts, all passing on JVM, remain retained.
Three targeted counterfactuals fail semantically without build failures.

At identical source paths, all 81 existing benchmark entry JARs have exactly
the same logical entry bytes when compiled by the preceding and selected
compilers. ZIP-level bytes can differ. The first cross-directory comparison
also differs in source-location resources and import-site path constants;
`arithmetic-program.diff` retains that distinction. Entry-payload equality does
not qualify runtime-generated bodies or steady execution. Current short timings
are unranked; all earlier speed qualifications and misses retain their original
compiler/workload identities. No new performance qualification is claimed.

No benchmark source, reference, oracle, warmup or compiler setting is weakened.
No new benchmark is added. No production Java runtime, Go interpreter, parser,
AST, external stdlib or normative text changes. External runtime inputs and the
entire closed source chain are checked at publication. Earlier source/evidence
layers remain immutable and linked through the parent manifest.

## Reproduction

[Design and continuation](../../design/graalvm-method-parameter-inference.md).
[Source manifest](2026-10-31-graal-method-parameter-inference-source-manifest.json) links the prior immutable
interface-pattern checkpoint, selected sources, validation, selection and source
audit. [2026-10-31-graal-method-parameter-inference-evidence/](2026-10-31-graal-method-parameter-inference-evidence/) contains
`selected-source.tar.gz`, `artifacts.tar.xz` and `publication-audit.json`.

The artifact archive retains `/var/tmp/able-graal-method-parameters1/`, compiler
and closed-rebuild images, 81 smoke report/source directories, exact programs,
counterfactual overlays, failed drafts and full suite logs. Standard tar/xz with
ordinary hard links deduplicates identical content and modes. Absolute paths
omit their leading slash. The embedded index records every logical file hash;
publication verifies every file and generated JAR CRC.

Start with `source-closure1.json`, `source-closure2.json`, `overlay2.json`,
`checks1.json`, `validation2.json`, `selection2.json`, `source-audit2.json`,
`coverage-order2.json`, `exact1.json`, `fixture-drafts1.json`, `counters1.json`,
`smokes81-final1.json` and `entry-payloads1.json`. The full strict Go runs use
explicit `-exec-mode=treewalker` and `-exec-mode=bytecode`. Conformance and tests
unset `JAVA_TOOL_OPTIONS`; short benchmark smokes set only their Java tmpdir.
The unchanged spec SHA-256 is
`ac4e735999a6899c92baef153539b0d35ce5125866d34c367247b61745f3574c`.

Full v12 conformance and universal warmed 1.02 remain false.
