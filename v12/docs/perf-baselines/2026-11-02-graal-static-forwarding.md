# 2026-11-02 — Interface static and qualified callback inputs

The selected compiler fixes the five preserved input-inference programs and the
private caller-proof regression. Full v12 conformance and universal warmed
<=1.02 native Go performance remain unmet.

Compiler: `e6348bdf6fdc1b67b5c7425e9be2efc97daf18983db399efc7ef1aa436e23019`. Raw frame: `/var/tmp/able-graal-static-forwarding1`.
The adjacent source manifest binds the compiler, reference CLI, selected inputs,
publication closure, compatibility, tests and complete retained artifact index.

| Workload | Able / native Go runtime | All cohort and interval gates |
| --- | ---: | :---: |
| member_forwarding | 0.079629 | yes |
| forwarded_overloads | 0.080218 | yes |
| overload_callbacks | 0.889573 | yes |
| callback_forwarding | 0.096047 | yes |
| wrapped_await | 0.990787 | no |
| dynamic_retired_unions | 0.512344 | yes |
| dynamic_retired_nominals | 0.529101 | yes |
| dynamic_helper_results | 0.080072 | yes |
| fiber_worker_batches | 0.853742 | yes |
| callable_forwarding | 0.281204 | yes |
| static_forwarding | 0.077690 | yes |
| wrapped_await (1000 samples) | 0.953523 | yes |

Every row retains five alternating paired cohorts and 100 measured samples per
cohort (1000 in the predeclared precision follow-up), CPU 0, -Xbatch and one active JVM processor. JVM warmup is 50000 excluded
calls, 100000 for the worker; Go warmup is 100. A 200ms excluded carrier hold
precedes the final 10000 JVM warmups. Every warmup and sample is checksummed.
Recursive JIT queue/nmethod/trap/invalidation/compilation-span checks use the
unchanged timestamp harness with a 2ms clock margin. Every measured phase must
retain a Graal-compiled Program body. Normal host background activity is allowed.
No cohort is removed and old windows keep their original compiler identities.

The new runtime-defined program forwards a stored callback through a constrained
static. Its selected target adds 3; the callback adds a nominal captured offset
of 4 during a bounded i64 reduction. The independent oracle is n(n-1)/2+7n.
Go uses ordinary build/relay functions and the same closure. A compile-time
selected static needs no artificial runtime dictionary argument or interface
call in the reference. Neither implementation uses noinline. Native builds clear
Go overlay flags and retain their actual source hashes. Count controls cover
zero, small, intermediate and maximum inputs. Smoke timing remains unqualified.

Callback inputs now infer through checked concrete/constrained interface statics,
named implementation functions and explicit closed/generic interface calls.
Receiver conventions, declared-static priority, private caller proofs, native
results, namespace privacy and stored callback contracts retain checked behavior.
Available obligations are captured before body probing enters the declaration
scope. The shared Go checker retains every real constrained-static argument.
Parser, AST and scheduler/runtime classes are unchanged; tasks use virtual threads.

The new runtime-defined static-forwarding workload averages 0.077690x native
Go after 50000 excluded JVM warmups. 11 of eleven measured workloads have a qualifying window
meeting every cohort and upper interval gate. The worker uses 100000 excluded JVM warmups;
other rows use 50000, native Go 100. All five paired cohorts remain recorded.
60 of 60 selected JVM measured phases are JIT-clean. Normal background
activity remains permitted. All 118 checksum workloads pass; 107 have no
current-compiler timing window. Earlier results keep their original scope.

All 1194 selected JVM roots pass or skip across four complete batches:
2433 passing leaves, 6 skips, maximum leaf 30.69s. Both full strict Go fixture
suites pass (463.881s / 442.132s; 3279 / 3279 pass events).
Parser/typechecker and scoped vet pass. Seven built regression controls, 72
independent count controls and fifteen repeated original JVM executions pass.
All 303 preceding benchmark inputs remain unchanged; three are added. Closed
compiler and reference CLI rebuilds are identical.

Compatibility is 466/488, preserving all 487 preceding fixture sources, oracles
and reviewed statuses. Twelve normative reviews are partial, 215 unverified,
none certified complete. Both Go runtimes execute all five original forms with
checking disabled. The selected checker fixes constrained statics; it still
rejects the two explicit-interface probes. The shared fixture uses checking in
both Go modes. Test-authoring errors, the pre-correction private-proof failure
and the early count-control reader failure remain retained. Three historical
root spec-fingerprint failures remain. The spec and 543 external runtime/stdlib
inputs are unchanged. Full v12 and universal warmed <=1.02 native Go remain unmet.

The initial wrapped-await window averages 0.990787x but misses a cohort and
interval gate (1.121993x cohort; upper interval 1.089539x). Every initial cohort
remains retained. A predeclared five-cohort precision follow-up uses 1000
samples per cohort and averages 0.953523x; qualifying: True.
This is a precision check, not a claimed code optimization. Its full raw
records are retained alongside the initial miss.

A separate diagnostic await profile checks 100000 calls after all timing ends.
Its 171 sample-phase CPU observations concentrate in channel commit and locking;
inclusive counts overlap and profiling timings are not qualified. Preserve
linearization and await protocol effects when investigating this cost.

The shared static fixture passes three JVM executions and both complete strict
Go fixture suites. All five original programs pass three independent JVM runs.
Both Go runtimes execute every original with checking disabled; initial strict
checker errors and the two remaining qualified-interface arity errors stay raw.
Those forms are defined by v12 sections 10.3.2 and 10.3.3; no language extension
or expected-result rewrite is used to hide the checker difference.

The focused tests include concrete/interface-view/generic qualified calls,
closed statics, named implementations, private proofs, alias collisions, native
results, namespace shadows, static priority and complete stored signatures.
Initial test drafts and the failed count-control orchestration are retained
separately. Scoped review certifies no complete normative section. Parser and
AST are unchanged; current parser/typechecker tests pass. The preceding full
46-case grammar result retains its source identity. Runtime class controls and
native disassembly check JIT-visible native i64 bodies and callback carriers.

See [the implementation note](../../design/graalvm-static-forwarding.md) and
[PLAN](../../../PLAN.md) for remaining work.
