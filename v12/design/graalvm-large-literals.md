# Large string literals and complete source lines

This change removes the fixed source-line scanner limit and the per-constant
JVM modified-UTF-8 limit for Able string literals (§2, §6.1.5). Full v12 and the
universal warmed 1.02 native-Go target remain open. No language or AST change
is needed; these were implementation resource limits.

## Source acquisition

The shared Go loader now reads complete lines with bufio.Reader.ReadString.
It preserves package parsing, comments, private packages, CRLF and a nonempty
last line at EOF. Header discovery no longer rejects an otherwise valid source
file because a comment or body line exceeds bufio.Scanner's token limit.
The change serves both Go execution modes and the Graal compiler's file loader.

## JVM representation

A string whose modified-UTF-8 encoding exceeds 65,535 bytes uses a generated
holder class with a public static final String field. Class initialization
constructs the complete immutable value once. Each literal occurrence loads
that field; repeated evaluation does not concatenate or allocate the literal.
Java class initialization provides the ordinary publication/initialization
ordering, including concurrent readers. Small literals retain their LDC path.

Chunk boundaries preserve Unicode scalars and the original content. NUL costs
two modified-UTF-8 bytes; a supplementary scalar costs six, through its two
UTF-16 surrogate units. UTF-8 byte length is not used as the classfile bound.
The holder name derives from the complete content hash, and exact-content
lookup shares repeated literals within a compilation. Distinct content remains
distinct even if a hash collides. Compilation resets the registry. Holders
are included before computing imported nominal dependency metadata, so linked
classes retain their literal dependencies. There is no new runtime ABI or
per-type/container lowering rule.

The assembler now reports methods whose code, local or stack counts exceed
JVM bounds. It reports a compiler error instead of emitting that oversized
method. This does not solve general method splitting, constant-pool capacity,
name limits or all resource diagnostics; those remain selected work.

## Validation and measurement

Boundary ASCII, embedded NUL, BMP, supplementary and mixed/combining values
cover chunking and executable content. Independent Go SHA-256 values are
compared with Java MessageDigest over the generated strings, under JVM
verification. Separate tests cover repeated literal sharing, registry reset,
source comments/body/EOF/CRLF and oversized-method diagnostics. Static and
runtime-defined source use the same lowering. A shared fixture exercises both
Go modes and the JVM; a redefinition control changes a large returned literal
without retaining the prior value.

The new dynamic benchmark alternates two 90,000-byte immutable strings, checks
equality and accumulates three or five over one million iterations. Its native
Go implementation performs the same selection/equality/reduction. The expected
checksum comes from independent even/odd counts. Warmup includes class
initialization and runtime compilation; timed evaluation uses cached values.
This measures repeated literal access, not all string operations or startup.

The dated record supplies final suite, corpus, checksum and phase-reviewed
measurement results. Retain failed harness drafts and the original limits.
An import-bearing test must use compileFile through runImplementationEntry;
compileSource deliberately does not resolve imports. Reference programs need
isolated directories, and Go dynamic stdlib imports still require an outer
preload in these probes. The no-preload failures remain recorded as the prior
source-backed import gap, not large-literal conformance.

A separate, unranked inspection of the actual warmed ArgumentProfile body
finds vectorized parity/reduction using AVX-512 operations. The native Go step
retains a runtime.memequal call. Cached immutable values permit the JVM to
simplify equality in this fixed-count workload; this explains the unusually
small ratio without establishing generic string throughput. After warmup,
1,024 independently checked varied counts (including zero, odd counts and the
maximum) still return the expected values. Assembly, commands and those
controls are retained separately from the primary timing.

Next work includes remaining JVM resource boundaries, captured/control-flow
storage, general callable/generic/nominal contexts, namespace publication and
the normative audit. Every earlier performance miss retains its own scope.
