# Interface method declaration contract

Generic interfaces now reject duplicate method names at declaration time,
including interfaces that are never instantiated. Free-function and inherent
method overloads remain supported. Sections 7.7 and 10.2.5 explicitly require a
single signature per interface method name; the specification is unchanged.

The earlier preparation note misclassified the legacy Formatter fixture as
valid v12 code. Both extension prototypes remain unselected. Preserve their
sources, unique rebuilds, focused results, candidate 1's 94 full-suite failures,
and candidate 2's full JVM success. None authorizes a language extension. The
[corrected design note](../../design/graalvm-interface-overload-signatures.md)
records the rule, the correction and the declaration-time bug.

The exact unused-generic source compiles with the preceding selected compiler
and is rejected by the new compiler and both checked Go modes. The unchanged
legacy overload fixture is rejected by both selected compilers and both checked
Go modes; only the unselected extension prototype accepts it. The normative
probe report records those different outcomes without changing fixture oracles.

Both runtime compatibility matrices remain 375/415 with the current frozen
library and 362/415 with the older one. Every preceding source, expected output
and pass is preserved. Future cancellation remains a failure after twenty runs
under each library. Full JVM short/focused checks, the Go checker contract test,
vet, 32 checked/verified CLI steps and all 1,093 Unicode cases pass. The full Go
interpreter and checker suites are reused only after verifying identical
reference binaries and all related sources and fixture inputs. The root wrapper
retains its inherited performance-ledger assertion failure.

All entry contents in 59 benchmark JARs and 325 captured runtime-generated JARs
are byte-identical under the new compiler, including classes, resources and
native payloads. Archive entry order can differ; whole archive equality is not
claimed. The declaration check changes no executable content for those timed
programs. The preceding monitored 1,000-warmup comparison remains applicable to
that identical code: 53/59 means meet <=1.02 times native Go, six miss, with all
590,000 excluded warmup and 108,000 sample checksums valid. No new timing window
is claimed. The earlier 200-warmup comparison remains preserved at 49/59.

Remaining misses are floating arithmetic (1.054868x), spawn handoff (1.190605x),
quicksort (1.227861x), mixed dynamic scalars (1.301828x), source-backed dynamic
scalars (1.264954x), and Ratio arithmetic (1.028636x). Full v12 normative coverage
and the universal native Go limit remain unmet. Evaluate remaining fixtures
against their precise rules and selected host before changing implementation.

Rebuild overlays explicitly exclude Go files introduced after their snapshots.
Fresh unique outputs reproduce the preceding compiler and both unselected
prototypes after the new declaration helper was added. Original manifests,
overlays, binaries, initial audit failure/correction and every raw result remain
unchanged. The existing oversized logs are left intact; this record, PLAN and
TODO carry the handoff.
