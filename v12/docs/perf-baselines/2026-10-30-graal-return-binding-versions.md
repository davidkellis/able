# Return binding versions — 2026-10-30

The compiler preserves local type versions at inferred early returns. Full JVM
short passes (502.597s), scoped vet passes, a fresh 440-fixture comparison retains
407 passes with unchanged inputs/statuses, and all 73 checksum smokes pass with
179 unchanged benchmark inputs. Exact and recursive comparisons verify the
corrected cases in all three runtimes. Captured/conditional storage remains open.

Go reference checks are retained by an unchanged artifact and 3,693 matching
inputs. They were not rerun in full. The repository wrapper passes the repaired
historical census and opcode inventory, then fails a later historical spec hash.
No timing window was attempted. Full v12 and universal warmed 1.02 remain unmet.

See the [design and continuation](../../design/graalvm-return-binding-versions.md),
[source manifest](2026-10-30-graal-return-binding-versions-source-manifest.json),
and [evidence index](2026-10-30-graal-return-binding-versions-evidence-index.json).
