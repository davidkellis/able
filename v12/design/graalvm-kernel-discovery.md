# Kernel discovery with explicit module paths

An unrelated `ABLE_PATH` or `ABLE_MODULE_PATHS` entry could hide `able.kernel`
from both the Go CLI and the Graal compiler. `CollectKernelPaths` returned all
environment roots as if they were kernels, then skipped its normal fallback.
This caused four kernel-dependent performance pilots to fail after the runner
was configured with its other package roots. The runner's explicit kernel root
remains a reproducible controlled-input setting; normal CLI use now works too.

The shared module environment now accepts a manifest declaring `kernel`, using
its actual source directory, or discovers a bundled kernel relative to an
environment root. Ordinary packages no longer satisfy kernel discovery, so
working-directory, executable and embedded fallback can proceed. Existing
entry-root priority and the legacy kernel directory names are retained.

Regression tests first reproduce the failure for both environment variables.
They then load actual kernel imports, including explicit providers selected
from either package root or src. Stronger loading checks exposed a distinction
between legacy directory names and package manifest names: `ablekernel` and
`able_kernel` are supported directory names, while the canonical manifest name
is `kernel`. Ordinary packages with those other manifest names must not suppress
fallback. Manifest matching is also case-sensitive, as in the loader: ordinary packages
named `Kernel` or `KERNEL` must leave fallback available. The initial broader
candidates and failed tests remain recorded. A standalone capitalized-package
probe fails with the preceding compiler and passes after this correction.

Compiler `/var/tmp/ablegraal-v12-kernel-manifest-case-current` has SHA
`67297a4948841373de82ddc17479e29e29b7bb0a48c85acda2579a3e2b8a41aa`.
Its independent rebuild matches. Focused checks, vet, JVM short (95.795 s),
strict Go tree-walker (114.863 s) and strict Go bytecode (114.068 s) pass.
The standalone probe imports a user package and kernel floating-bit helper
without supplying a kernel root, and passes all three execution modes.
Canonical conformance remains 302/373; all 373 prior inputs/pass sets are
preserved, with 46 compile failures and no compiler panic.

For every one of the 44 measured workloads, both its parent entry and an actual
retained runtime source are compiled again using the corrected compiler and
ordinary module roots without an explicit kernel root. All 88 complete JAR
entry sets, including class files and metadata, are byte-identical to the
measured array compiler's artifacts. ZIP archive packing/order may differ; the
initial whole-container hash assertion and that difference are retained.
There is no new speed measurement after this discovery-only correction. The
unchanged execution artifacts retain the preceding evidence: 26/44 meet 1.02,
18 miss, and all checksum records match. This does not establish full v12 or a
universal performance result.

The native Go compiler still emits a separate legacy discovery helper for its
generated programs. Audit that helper independently when extending native
dynamic imports. The current shared correction covers Go CLI execution and
Graal compilation; it does not claim that generated-runtime audit is complete.

Source/evidence checkpoint:
`../docs/perf-baselines/2026-10-27-graal-kernel-manifest-case-source-manifest.json`.
The preceding discovery checkpoint is
`../docs/perf-baselines/2026-10-27-graal-kernel-discovery-source-manifest.json`
(SHA 7a83e56dc7b8fbd331687b33cef512d7809ce7dcd115455373b83dfa7cf844bf).
The preceding float/math/array checkpoint is
`../docs/perf-baselines/2026-10-27-graal-float-math-frontier-source-manifest.json`
(SHA 06ee30f7bd9e816867d03c53cd583da9d6be85e639d8abe8cdad00b873a129fb).
