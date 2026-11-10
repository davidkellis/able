# Proven integer steps in bounded loops

Date: 2026-10-27
Status: retained with guarded argument specialization; standalone timing is mixed.

Able's checked i64 arithmetic normally emits Math.addExact/subtractExact.
For `while i < n { ...; i = i + 1 }`, the strict guard establishes i < 2^63-1
when n's entire domain fits signed i64. If no intervening operation can change
i, the unit step cannot overflow. The symmetric strict lower bound proves
`i = i - 1` safe. Reversed operand order is equivalent.

The backend recognizes only a direct body assignment with a literal unit
step, a local unboxed i64 counter, and a literal signed-range bound or a
primitive binding whose range fits i64. It rejects other writes (including
destructuring), captures/globals, non-strict guards, larger or opposite steps,
unbounded unsigned/wide domains, arbitrary bound expressions and closure/task
creation in the body. Nested updates do not qualify. Bound mutation is safe:
the already-evaluated guard still proves the counter's range. Ordinary body
calls cannot mutate an unboxed local counter.

Only the proven arithmetic syntax node receives ladd/lsub. Every other
operation retains checked lowering, including the loop accumulator. Compound
assignments currently lower through explicit sequencing blocks and retain
checks. The backend does not select particular functions, nominal structures,
benchmarks, iteration counts or expected results. Scheduler polling, body
effects, guard evaluation and control transfers are unchanged.

Focused runtime tests exercise both signed boundaries, non-strict guards,
larger steps, wide unsigned bounds, captured mutation and intervening writes.
Emitted-bytecode inspection verifies the exact operations and retained checks.
The planning cases cover additional capture/global/narrowing and structural
boundaries. Full JVM short passes in 77.245 seconds; vet and the initial matching
rebuild pass. Some initial test sources lacked comparison whitespace and hit
the existing parser's generic-argument ambiguity; those failed logs remain.
The final negative cases use direct assignments so they exercise the proof's
step/guard restrictions rather than merely its compound fallback.

Compiler under evaluation:
`d567d1e9596f2276aa86474b4ce59e8db10756eb6ced6f2ac5cbe9aa518a2513`.
Its source and earlier test versions are retained separately in /var/tmp.
Conformance and warmed native Go/A-B comparisons must finish before accepting
a speed claim. Full v12 and universal 1.02 remain incomplete.

The standalone compiler passes 265/373 selected and 301/373 canonical; its
corrected root matches one additional known scheduling-sensitive future output
in this single run. All preceding inputs/passes are unchanged. Warmed timing
regresses array 3.871% and improves text-array 7.372%, with every checksum
matching. This is not a universal speedup. The subsequent guarded copied-body
compiler improves all seven sampled rows over the floating-context checkpoint;
see `graalvm-argument-profiles.md` for raw scope and remaining native Go misses.
