# Semantic Bytecode Interface Argument Borrow Feasibility Authorized

Date: 2026-08-18

Decision: authorize one live, fail-closed A/B tranche for temporarily borrowing
the existing frame-owned interface-call argument scratch. Retain the test-owned
ownership model, the six-application post-borrow profile summary, and this
record. No production executor, frame, ABI, compiler, stdlib, legacy runtime,
selection, language, dependency, nominal special case, benchmark rule, or WASM
path changed in this feasibility tranche.

## Immediate question

The immutable-heap borrow materially changed the runtime profile, so the old
profile set could not select another optimization. Five new simultaneous CPU
and allocation profiles were collected from each of the six production-
selected applications using the exact retained binary. Every measured process
selected semantic bytecode from a warm cache and passed its external verifier.

`Executor.invokeInterfaceMember` is present in all six CPU profiles at
14.11%-36.07% cumulative CPU. Most of that ancestry is invoked Able code and
is not an optimization target. Its exact bounded local owner is the defensive
copy of the argument slice before receiver slot zero is replaced. Directly
materialized interface calls copy once; the pre-call interface-upcast route
currently copies once before the helper and once inside it.

The question was whether the caller's existing argument scratch can be lent to
the synchronous call while slot zero is temporarily substituted and then
restored. The production-neutral answer is yes. The one-copy model falls from
one allocation and 128 bytes to zero allocation, while the two-copy model falls
from two allocations and 256 bytes to the same zero-allocation path.
Application-scale benefit remains unproven and requires a live repeated A/B.

## Post-retention six-application profiles

The executable SHA-256 was
`984c68b8195fd4d431bb9394e6a8e99e563bfcc6f5ff8ca95630cd2497f1354b`,
exactly matching the retained immutable-borrow candidate. Profiles were
serialized on logical CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a
120-second timeout, one warm-up per application, and five fresh profiled
processes per application. CPU and sampled allocation profiles were captured
together and merged only within an application.

The 30-row run table SHA-256 is
`691ce4c097e6be230a96343a58e141bedf87516c291362b8c4884178440f1608`.
The manifest of the 12 merged profile files hashes to
`e5b27230cffef03b3700a330fe251bd87b21bbdaac6dee77431126d50e0cdc92`.

| Application | Mean profiled wall | CPU total | Interface ancestry | Direct argument-copy allocation | Allocation total |
| --- | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.540 s | 7.44 s | 1.05 s (14.11%) | 15.00 MiB (1.42%) | 1,055.11 MiB |
| Packet codecs | 1.204 s | 5.77 s | 2.07 s (35.88%) | 7.50 MiB (1.46%) | 512.61 MiB |
| Scene tiles | 0.508 s | 2.29 s | 0.46 s (20.09%) | 5.00 MiB (1.12%) | 446.57 MiB |
| State machines | 0.222 s | 0.86 s | 0.26 s (30.23%) | below sample floor | 148.43 MiB |
| Stateful pipeline | 0.634 s | 2.88 s | 0.61 s (21.18%) | 6.50 MiB (0.11%) | 5,684.90 MiB |
| Tree folds | 0.298 s | 1.22 s | 0.44 s (36.07%) | below sample floor | 273.19 MiB |

The two shortest processes did not retain ordinary semantic-runtime allocation
samples after merging; their profiles contain mostly fixed interpreter package
initialization. Their CPU ancestry proves interface-call reach, but no
allocation claim is made for them. The four material allocation rows are
unlike and all attribute direct flat allocation to the exact helper.

Other large owners were excluded:

- remaining `cloneFields` allocation combines mutable snapshots and object
  construction and is no longer one exact immutable-read candidate;
- `resolveMember` is large only in audio, packet, and scene;
- `HostRegistry.Update` remains stateful-pipeline-only;
- program-owner normalization is shared but smaller than the exact interface
  argument-copy allocation;
- the primitive integer plan already failed its live broad A/B; and
- legacy interpreter package initialization is fixed CLI ballast, not selected
  semantic execution.

## Ownership-safe model

`executionFrame.loadArguments` already materializes operands into a dedicated
`frame.arguments` scratch slice rather than lending the register slice.
`callFunction` is synchronous, and `runCode` copies arguments into the callee's
registers before executing it. The callee therefore neither retains nor aliases
the caller's argument scratch across execution or suspension.

The authorized rule is narrow:

1. require a receiver at slot zero;
2. save slot zero, substitute the interface's default or underlying receiver,
   and restore the original on every return path;
3. leave every other argument untouched and do not retain the scratch;
4. allow nested calls to restore in LIFO order; and
5. remove the redundant pre-helper copy on the interface-upcast route without
   changing the frame structure, call ABI, or semantic cells.

The test-owned model covers successful calls, callee errors, nested reuse,
missing receivers, scratch parity, and allocation counts. It deliberately does
not change live code in this tranche.

## Local feasibility ceiling

Five one-second repetitions ran serially on CPU 15 with one Go worker and a
2 GiB Go memory limit:

| Path | Samples (ns/op) | Mean | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: |
| One copied slice | 58.40, 58.73, 57.79, 59.08, 58.59 | 58.518 | 128 | 1 |
| Two copied slices | 118.9, 119.0, 121.1, 120.3, 120.7 | 120.000 | 256 | 2 |
| Borrowed scratch | 8.794, 8.630, 8.636, 8.637, 8.638 | 8.667 | 0 | 0 |

The borrowed model is 6.752x faster than the ordinary one-copy path and
13.846x faster than the two-copy path locally. This is only a local upper
bound. The live six-application A/B decides retention.

## Verification and scope

- all 30 measured profiles were warm-cache semantic selections and passed
  their external verifiers;
- the ownership, nested restoration, error restoration, missing-receiver, and
  allocation tests pass three times in 0.034 seconds;
- copied/double-copied/borrowed allocation counts repeat at 1/2/0;
- the complete semantic-runtime package passes in 75.536 seconds;
- the model file is 224 lines and each individual test is below one minute;
- all large work used disk-backed `/var/tmp` with bounded Go concurrency and
  memory; and
- no application A/B was due because production behavior is unchanged.

## Next recommendation

Implement the private temporary receiver-slot borrow and run a repeated,
verifier-backed baseline/candidate A/B across all six applications.

Why: this is the largest exact eligible local allocation owner that remains
broad after the immutable-heap change. The model establishes the ownership
precondition without changing frame or semantic ABI contracts.

What it entails: remove the defensive copy inside `invokeInterfaceMember` and
the redundant copy in the pre-call upcast branch; substitute and restore only
slot zero; add live direct/default/builtin/upcast/error/nested guards; then run
at least ten interleaved warm-cache pairs per application plus repeated
allocation profiles. Retain only if all six verify and the broad timing and
allocation evidence is non-regressive.

Why it is important: interface dispatch is exercised by every representative
application, and avoidable call-boundary allocation increases both direct work
and GC pressure. This is a bounded step toward Python/Ruby competitiveness
without boxing native carriers or crossing into the legacy interpreter.
