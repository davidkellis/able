# Semantic Bytecode Live Immutable Heap Borrow Retained

Date: 2026-08-18

Decision: retain the general executor-private immutable heap-borrow rule. Ten
interleaved warm-cache baseline/candidate pairs improve all six production-
selected applications, with 57 of 60 candidate pair wins and a 1.89%
geometric mean wall-time improvement. The change preserves zero ordinary
crossings, verifier output, selection, cleanup, diagnostics, and the public
`Heap.Resolve` snapshot boundary.

## Retained ownership rule

`Heap.resolveImmutableLayout` is an unexported executor-internal operation. It
first applies the existing generation and initialization checks, verifies that
the requested layout is manifest-immutable, and exposes the object only when
its actual layout is exactly the expected layout. A mismatch returns only the
actual layout ID so the caller retains its existing domain-specific error.

The borrowed object may be read synchronously but may not be exposed or
mutated. If a borrow spans semantic collection, its identity must remain
rooted. `Heap.Resolve` remains unchanged and continues to deep-copy external
and mutable reads.

The audited live sites are:

- pinned immutable program-argument Strings;
- immutable Error member reads;
- immutable Function records used by callable invocation;
- immutable InterfaceValue records; and
- immutable Function records used by non-builtin interface invocation.

Mutable BindingCell, Environment, Iterator, and IteratorState reads still use
copied snapshots. No Array, container, user-nominal, application, benchmark,
member-name, or compiler special case was added.

## Correctness and diagnostic gate

The first broad semantic-runtime attempt caught one diagnostic drift: a
corrupted program-argument String backed by an Array reported the helper's
mutable-layout rejection instead of the established `want String` diagnostic.
No performance measurement had started. The helper contract was narrowed to
accept one expected immutable layout, with a mismatch returning no object and
only its actual layout ID. The existing caller diagnostic then remained exact.

Focused guards repeated three times cover:

- copied-snapshot mutation isolation;
- exact borrowed/copied value parity;
- immutable eligibility and mutable rejection;
- wrong-layout non-exposure;
- uninitialized and released identities;
- rooted InterfaceValue/Function survival across collection; and
- seven copied allocations versus zero borrowed allocations per modeled read
  pair.

The final complete semantic-runtime and CLI suites pass before application
measurement.

## Ten-pair six-application timing gate

The exact fixed binaries were:

- baseline SHA-256
  `97ead465048ad6ddbd61ac0a3acd76ea55b54c9c0162986a2d050c58a6e3c388`;
- candidate SHA-256
  `984c68b8195fd4d431bb9394e6a8e99e563bfcc6f5ff8ca95630cd2497f1354b`.

Runs were serialized on logical CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second process timeout, isolated warm semantic-image
caches, production selection tracing, source-root-only resolution, and the
canonical external Ruby verifier. Variant order alternated within each pair.
One warm-up per binary/application preceded ten measured pairs. All 120
measured executions were cache hits, selected before evaluation, passed their
verifiers, and produced the expected stable application hash.

| Application | Baseline mean | Candidate mean | Change | Candidate wins | Baseline RSS | Candidate RSS | RSS change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 1.565064s | 1.554982s | -0.64% | 9/10 | 153,308 KiB | 154,033 KiB | +0.47% |
| Packet codecs | 1.229403s | 1.211597s | -1.45% | 10/10 | 121,913 KiB | 118,908 KiB | -2.46% |
| Scene tiles | 0.515259s | 0.510345s | -0.95% | 10/10 | 117,427 KiB | 115,969 KiB | -1.24% |
| State machines | 0.231247s | 0.220322s | -4.72% | 10/10 | 110,638 KiB | 103,766 KiB | -6.21% |
| Stateful pipeline | 0.652308s | 0.639485s | -1.97% | 9/10 | 188,434 KiB | 188,046 KiB | -0.21% |
| Tree folds | 0.305304s | 0.300525s | -1.57% | 9/10 | 115,880 KiB | 116,091 KiB | +0.18% |

Lower is better. The geometric ratio of application means is 0.981071, a
1.8929% improvement. Peak RSS improves 1.6053% geometrically. The two positive
RSS rows are below 0.5%; neither has a timing regression.

The raw 132-row timing file includes 12 warm-ups and 120 measured executions.
It hashes to
`3d2a6cbab8f4839240f0bd84530b6802049a287f1dc4bae9a111d138cfd4b15d`.

## Allocation confirmation

Three additional allocation-profile processes per binary/application ran
under the same warm-cache selection and verifier contract. Profile
serialization was kept out of the governing timing cohort. All 36 executions
verified.

| Application | Baseline sampled bytes | Candidate sampled bytes | Total change | Baseline `cloneFields` | Candidate `cloneFields` | Owner change |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Audio voices | 736,973,755 | 626,429,922 | -15.00% | 374,400,784 | 274,768,576 | -26.61% |
| Packet codecs | 337,026,637 | 311,989,674 | -7.43% | 60,828,720 | 44,047,424 | -27.59% |
| Scene tiles | 275,541,908 | 279,150,132 | +1.31% | 71,839,200 | 64,496,760 | -10.22% |
| State machines | 131,947,900 | 114,916,334 | -12.91% | below floor | below floor | below floor |
| Stateful pipeline | 3,566,327,352 | 3,482,555,166 | -2.35% | 91,768,264 | 61,876,720 | -32.57% |
| Tree folds | 154,376,573 | 164,361,683 | +6.47% | below floor | below floor | below floor |

Sampled total allocation improves 5.2883% geometrically. The two short-row
total increases are dominated by variable legacy-interpreter initialization,
parser, and byte-buffer samples. In every application where the intended
`cloneFields` owner clears the sample floor, it falls by 10.22%-32.57%.

The exact live-helper microbenchmark also repeats the mechanistic result:
copied read pairs average 481.98 ns, 664 bytes, and seven allocations; borrowed
pairs average 36.946 ns, zero bytes, and zero allocations. That is a 13.05x
local speedup after including expected-layout validation.

The raw allocation-run manifest hashes to
`127844322ab9b722561597f4941eff5e3997065feb9db422473cba686ecc210e`.

## Verification and scope

- focused ownership and restored-diagnostic guards: three passes in 1.103
  seconds;
- complete semantic runtime: 74.269 test seconds, 74.78 wall seconds,
  199,844 KiB peak RSS;
- complete `cmd/able`: 50.924 test seconds, 52.57 wall seconds, 742,180 KiB
  peak RSS;
- five-pair live-helper microbenchmark: 15.168 seconds;
- all 168 warmup/timing/allocation application executions selected and verified;
- every changed source file remains below 1,000 lines and every individual
  test remains below one minute; and
- large work used disk-backed `/var/tmp`, no more than two Go build/test
  workers, one measured application worker, and a 2 GiB Go memory limit.

No semantic ABI/image format, compiler, compiled carrier, canonical stdlib,
legacy interpreter/runtime, language, dependency, public heap API,
non-primitive nominal rule, benchmark-specific rule, or WASM path changed.

Raw evidence:

- `2026-08-18-semantic-bytecode-live-immutable-heap-borrow-retained-raw-timing.tsv`;
- `2026-08-18-semantic-bytecode-live-immutable-heap-borrow-retained-raw-allocation.tsv`; and
- `2026-08-18-semantic-bytecode-live-immutable-heap-borrow-retained.json`.

## Next recommendation

Refresh repeated warm CPU and allocation profiles across all six applications
using the retained binary, then select only the next largest exact general
owner that repeats broadly.

Why: immutable read copying is now closed and measurably faster, but semantic
bytecode remains multiple times slower than Python/Ruby. Profiles taken before
this retention overstate `Heap.Resolve` and `cloneFields`, so they are no
longer authoritative for choosing the next optimization.

What it entails: collect at least five selected, verifier-backed CPU and
allocation profiles per application; merge only like binaries; compare exact
post-retention invocation ancestry; exclude the newly closed immutable-borrow
route, the rejected integer plan, broad execution-context ABI changes,
one-family owners, named containers, and interpreter ballast; and build a
production-neutral model before any next live change.

Why it is important: the performance mission advances safely only when each
tranche targets the current shared runtime owner. A fresh profile prevents us
from optimizing a cost this change already removed or from substituting a
benchmark-specific shortcut for general semantic execution.
