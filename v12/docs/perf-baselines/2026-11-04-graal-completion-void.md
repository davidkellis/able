# Graal completion correction and immediate native joins

The approved completion API correction is implemented. This checkpoint does
not establish full v12 conformance or universal warmed native Go performance.
See [semantic design](../../design/completion-api-void.md) and
[validation record](../graal-completion-void-2026-11-04.json).

Compiler SHA-256:
`09b983fd3dbfed2dda74ce1ca5f3d63009f7e6edd45c4048ac6a8efc8d0e023b`.
Cold and final rebuilds match. Raw evidence is retained in
`/var/tmp/able-graal-immediate-join-r1jf3bs3` with frozen source inventories.

The compiler now proves a narrow scheduling equivalence: a fresh local spawn
of a resolved non-suspending native operation, immediately and unconditionally
joined through value(), can run with an eager child task context. This includes
mutating native operations. Caller preparation, shared aliases, errors,
memoization, cancellation, wakers and restoration of the parent task context
have positive and negative controls. Blocking operations and user callbacks
retain virtual-thread scheduling. Selection follows ordinary method resolution.

| Current compiler workload | Able/Go mean | Five cohort ratios | Upper paired 95% interval |
|---|---:|---|---:|
| Unchanged spawn_kernel_calls, eight updates | 0.034444 | 0.040860, 0.036377, 0.026263, 0.036178, 0.034722 | 0.041508 |

All cohorts, mean and upper descriptive interval meet 1.02. Mean times are
350.154 ns Able and 10165.760 ns Go. This is a normal-host observation with
concurrent builds/tests, retained as requested; it is not quiet-host admission.
Every JVM cohort receives 200000 excluded warmups, Go receives 100, and each
has 10000 measured samples. All 1000500 warmup and 100000 sample checksums match.
Whole-phase JVM logs contain no compilation/invalidation events or overlapping
compilation spans during measurement. Raw samples and clock correlation remain
in qualification5; the qualification4 harness-class setup failure is retained.

Intermediate compiler2/3 windows measured 0.048864/0.038877 on the same source;
they retain separate compiler identities and do not qualify the final compiler.
The preceding 13/18 campaign remains historical and is not transferred.

All 122 checksum workloads pass on the current compiler after one explicit
success-return correction in dynamic/index_protocols. The initial campaign
passes 121 and retains the invalid-source installation failure. The original
benchmark setter's bare !void return is rejected; replacing it with return void
passes a fresh checksum replay. Native control, loop and oracle are unchanged.
317 of 318 preceding inputs remain byte-identical. Source hashes, failed control
and replay are recorded separately. The short 1-warmup/5-sample smokes remain
unranked and use their historical row-specific dependency snapshots. Current
canonical API semantics are validated by the independent fixture/CLI campaigns.

Full JVM: 2857 passing leaves, two skips across 1262 roots, plus final focused
replays including the added Future-set cases. Both full strict Go modes pass
3206 leaves each with three skips; final bytecode selection uses its explicit
command-line flag. All 473 checker leaves pass. Scoped vet passes. The native
Go compiler audit has 385 passing leaves and four reproduced preceding failures.
The root wrapper has three historical spec-fingerprint failures. Every final
focused leaf is below one minute.

Corpus: 475/494 after correcting invalid void-function propagation and replaying
sixteen timeouts. The initial 445-pass result and every original oracle remain.
Nine compilation errors, ten unverified diagnostic cases and 227 normative
section reviews remain open. General union-with-void coercion, inferred/top-level
propagation and user Error implementations on nil/void remain unresolved.

This session reclaimed 7.36 GiB apparent (7.46 GiB allocated) from its own
inactive caches and scratch, preserving raw evidence and frozen inputs. Use
fresh scratch and caches for subsequent work.
