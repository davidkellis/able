# Compound assignments return the final storage result

Date: 2026-11-04
Status: implemented; full v12 and universal warmed 1.02x remain open

The lexical compound-assignment expansion previously ended with a read of the
computed temporary after performing the write. In dynamic source, a checked
write could return a conversion Error without storing, then lose that Error
because the block returned the temporary instead. For example:

```able
x: u8 := 7_u8
(x += 1_i64) or { err => print("mismatch") }
print(x)
```

The preceding compiler printed only 7. The corrected compiler prints mismatch
and 7: adding produces an i64, whose implicit narrowing into u8 is rejected.
The write's returned Error reaches the handler and storage remains unchanged.

## Implementation and contracts

The expansion now ends with the ordinary assignment itself. It therefore returns
the value after storage conversion or the write's Error, as required by §§5.3
and 6.3.2. It continues to stage RHS, receiver and key expressions once, preserving
RHS-before-address order. The binary operator and checked storage machinery are
shared with ordinary expressions and assignments. No type-name or workload
special case was added, and the canonical AST is unchanged.

The loop/reduction recognizer and the bounded indexed-loop step proof now recognize
the shorter expansion. Getter-failure routing, indexed setter failures and the
existing typed/native array proofs retain their contracts. This adjustment does
not authorize new loop shapes or relax their numeric, ownership or effect checks.

Nine focused cases cover captured locals, parameters, globals, fields, nominal
operator results, numeric result types, operand-stack prefixes, raised RHS
exceptions and arithmetic overflow. An incompatible nominal operator result is
returned as a storage mismatch in dynamic code; the existing static rejection
control remains. Arithmetic overflow and raised source exceptions still reach
rescue. A returned storage mismatch reaches or. No wider union-with-void or
propagation decision is made.

The shared 05_03_compound_storage_results fixture verifies nine output lines,
including unchanged storage, the assigned i64 type and single RHS/receiver effects.
Both Go modes already implement the tested contract and pass without runtime
changes. The new JVM fixture test exercises the same source.

## Validation and measurement scope

The selected compiler is
fd4fc3b1d4fec176eeb022aa5b9e575a4f406c7fd646c62a9228833a638c76aa.
A frozen rebuild with trimpath and VCS stamping disabled matches byte-for-byte.
The source closure contains 5573 inputs; all live and frozen hashes match.
The seven source changes are the resolver, two loop-recognition helpers, the
focused JVM test, two shared fixture files and the fixture coverage index.
No Go runtime, checker, parser, AST, spec, canonical/archived stdlib or frozen
v10/v11 source changed.

All 1295 JVM roots are covered: 2961 terminal passes and two skips, maximum
28.21s. The initial private JDK wrapper omitted javac/javap siblings. The full run
continued and all 12 affected roots pass on replay after fixing tool setup,
without source changes. The combined result explicitly replaces those roots;
the original failed logs remain. Both full strict Go modes pass 3246 terminal
tests with three skips each, maxima 46.23s and 47.86s. Frontend/driver/dynamic-package
suites pass 835 terminal tests, including 473 checker tests, with one skip.
Fifty affected native compiler tests and scoped vet pass. Terminal counts exclude
all ancestors of nested tests; each selected terminal test is below a minute.

All 128 short checksum workloads pass, with every preceding 341 benchmark input
unchanged. Their timings remain unranked. The selected corpus and timeout replays
are recorded separately from the initial 30-second window. Original sources and
oracles remain; the corpus is not a complete review of 227 numbered spec sections.

The historical repository-wrapper fingerprint failures and four known failures
from the prior full native-compiler audit were not rerun or rebased. The affected
native compiler checks pass. An initial extra-suite command used a nonexistent
pkg/dynpackage path; the corrected internal/dynpackage suite passes. Initial
setup/test failures and qualification preparation outputs remain in the raw record.
Preflight javac, javap and jfr beside a custom java wrapper, and confirm package
paths with go list before starting another broad validation run.

The fresh propagation comparison averages 0.606132x native Go, but a 1.030212x
cohort misses the target. Indexed writes average 1.552830x; all five cohorts miss.
Their paired comparisons with the preceding compiler have intervals crossing 1,
so neither establishes a compiler speed change. Normal host activity is allowed;
all windows, cohorts, excluded warmups and matching payloads remain.

A separate JFR diagnostic uses one million loop iterations, 2000 excluded warmups
and 1000 samples; all 3000 checksums match. It averages about 972us per call.
Of 98 execution samples during the sample phase, 92 have the generated argument-
specialized step body as their first guest frame. There are no allocation samples
in that phase; recorded Throwable statistics plateau at 71 in this recording.
Sampling does not prove zero allocation; virtual ThreadMXBean counters remain
unsupported. This changed-input, instrumented recording is not native qualification.

The compiler-owned template for the sampled specialized step body retains an
encoded late-bound forward call, a FieldValue accumulator and DynamicBinary
arithmetic, followed by checked projection at return. Task polling remains
guarded. ArgumentCode copies that template and prefixes the guarded constant
argument; the runtime-generated class was not dumped. The retained template
bytecode identifies the relevant paths, but does not show which checks survive
Graal inlining and escape analysis. Do not infer allocation costs from its
object-shaped bytecode or force a primitive local by narrowing dynamic semantics.

## Remaining work

Profile the generated indexed transport and propagation loop bodies with matched
native callers, then optimize their actual checks and dispatch costs. Preserve
every miss and qualify remaining representative applications on each selected
compiler. General tasks continue to use virtual threads; concurrent/IO/host
applications still need broader performance coverage.

Complete remaining operator/union/context inference, direct reference fallbacks,
dynamic declarations and generic exports, contextual spawn/Apply inference,
repeated-eval ownership/reuse and normative review. A retained nominal-union
operator draft remains rejected and needs separate review. General coercion into
unions containing void, inferred/top-level propagation, nil/void implementing
Error and qualified dynamic package headers remain explicit language questions.

Validation: ../docs/graal-compound-storage-results-2026-11-04.json.
Measurements: ../docs/perf-baselines/2026-11-04-graal-compound-storage-results.md.
Raw evidence: /var/tmp/able-graal-or-flow-p0vu5ylf.

After checkpoint jobs stopped, removed 2.40 GiB apparent
(2.47 GiB allocated) of private Go/cold/extern caches and scratch.
The hashed inventory remains. Source snapshots, compilers, testmains, failure
outputs, runtime classes, profiles and every timing window are retained. Use
fresh scratch/caches and leave this evidence sealed.
