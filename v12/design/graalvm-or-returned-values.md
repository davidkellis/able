# Or handles returned failure values only

The maintainer selected returned-value-only or handling on 2026-10-29.
Section 11.2.3 now explicitly distinguishes returned nil/Error from raised
exceptions, which continue to rescue. This matches the selected JVM compiler's
existing behavior. The isolated preceding probe returns 1 on both Go modes
and 2 on both preceding/current JVM binaries.

Remove the Go tree-walker's raise-to-handler branch and the bytecode VM's
raise-to-value conversion. Keep ordinary return/break/continue propagation,
conditional error bindings and ensure cleanup. The Go AOT compiler must also
forward captured control through the surrounding control pipeline instead of
turning it into a failure value. Its private capture label uses ordinary goto
even inside a lambda's loop-break capture context.

The new shared exec case covers returned errors/nil, raised left operands and
handlers, nested or, ensure and recovered errors returned as values. The old
AST or_else_handler source/module remain unchanged; its previous handled-result
oracle is replaced by the now-required unhandled boom error. The original
manifest/source/module are retained before migration. The Future cause fixture
now handles Future.value() directly instead of propagating its returned Error
before or. Its source/serialized AST change together and its original cause
oracle remains unchanged. No parser or AST node mapping changed.

Interpreter focused tests, the new checked shared fixture in both modes, twenty
checked safe-field CLI probes, and the unchanged JVM compiler pass. A no-fallback AOT regression fails on the
preceding compiler with the old handler counts and passes on the corrected
compiler. The broader relevant AOT subset passes. The full new shared fixture
still exposes a pre-existing AOT nominal rescue join error (NilValue assigned
to *Problem); the identical build failure reproduces with the preceding source.
Keep that older-backend gap separate from corrected or semantics. The first
isolated AOT test accidentally emitted a library; its corrected main executable
and failed setup log are retained.

Both full strict interpreter suites pass after that fixture correction
(180.871s/180.700s package time). Preserve the initial failed full-suite logs.
Checker/vet and all 1,093 Unicode cases pass. The no-fallback AOT case and broader
relevant AOT subset pass (4.307s); its full shared fixture limitation remains
explicit. Frozen/reproduced and ordinary workspace builds match compiler
fe18e096ee3b13a1a0a5165a349554fa7d87e5312ab12e3e6d0fa269a0750b87 and
reference 57e24e26e49bf9cf35bdc4f7eae7acde8aaa0305ae72965c8aaa2a73e985a78b.
The clarified spec hashes to
6c9e40e3fabd3f5e6fdc568039c8e8c7dada99f7551792645c6765f6451dbe41.

The JVM production sources and all 143 benchmark inputs remain unchanged from
the safe-field checkpoint. Its full JVM short result (624.553s wall) and 63-row
compilation/checksum smokes remain bound to that identical binary/input set.
Native Go benchmark controls do not use the changed Able Go runtimes. Reuse
those smokes, not timing results. The new JVM shared fixture passes twice.
Composite compatibility is 389/424, reusing all 423 exact-compiler source/oracle
records and adding the new passing case. The prior composite retains its two
same-deadline compile-timeout retries. All 227 spec headings remain unreviewed
by the harness; eleven compile failures, ten unverified diagnostics, three
output mismatches and eleven unverified setup cases remain.

The current compiler's 63-workload timing attempt remains an idle-admission
failure with no timing started. Historical 56/60 belongs to its older compiler,
and the two field diagnostics are unranked. The root wrapper retains its dated
performance-ledger failure. Full v12 and the universal warmed 1.02 limit remain
unmet. Evidence: `../docs/perf-baselines/2026-10-29-graal-or-returned-values.md`
and its `-source-manifest.json` companion. Continue general safe method lowering,
wrapped field/method runtime selection, dynamic union/arity/nominal interchange
and the normative spec review.
