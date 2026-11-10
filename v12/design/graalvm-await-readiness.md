# Await readiness and channel storage costs

Date: 2026-10-27
Status: optimization work in progress; full v12 and universal 1.02 remain unmet.

The immutable correctness baseline is compiler
`/var/tmp/ablegraal-v12-await-current`, SHA
`333dea38ede2189e010520925193f81f49238752da1bf87af5c78615cb8eb8fb`.
Its source manifest is
`v12/docs/perf-baselines/2026-10-26-graal-await-protocol-source-manifest.json`,
SHA `d6ae4dea2daf6cc2818138ae8a025d89e2259d0bfb21082c59e901393b322151`.
The captured source, matching rebuild and snapshot replay were audited:
3,405 sources, 7,656 dependencies, 11 artifacts and 145 evidence files.
Preserve that checkpoint and all earlier inputs/artifacts.

Current production changes remove nested acquisition of the same channel lock,
use an atomic cursor only when multiple arms are ready, and publish buffered
queue counts for non-consuming readiness probes. Commits still lock and recheck
availability. Counts are published with release semantics and read with acquire
semantics; probes do not inspect payloads. The ordinary channel lock publishes
and protects payload access.

Buffered channels now queue payloads directly. A private sentinel distinguishes
queued nil from an empty/closed channel. Received transport wrappers are created
at receive time and remain local to that operation, so the JIT can eliminate
them. Payload identity, capacity, FIFO order, close/drain and cancellation remain
covered. A separate sampling profile no longer observes queued Received
allocations; it is not an exact allocation counter.

Added runtime checks cover published readiness across threads, transition from
hot nonblocking use to blocking, four producers/four consumers with exact-once
delivery, nil payloads and identity. Existing rendezvous, duplicate/shared arms,
crossed selections, cancellation and dynamic-loader checks remain.

Measured candidates and evidence are retained under `/var/tmp/able-graal-await-*`:

- `ablegraal-v12-await-locks` (`fa79b376...`) removes repeated locking and cursor
  updates. Its paired 200/100/five-cohort await mean was 2.138318x Go versus
  3.950748x the baseline, about 46% less time.
- `ablegraal-v12-await-published` (`52747452...`) adds buffered published probes.
  A short series took 1.024673x Go and still missed 1.02. Later short series
  varied enough to prevent a reliable near-threshold conclusion.
- Lazy condition creation regressed its paired short mean (1.114399x Go versus
  1.033504x preceding). Its source and binary are retained; the change is reverted.
- A custom non-reentrant AQS guard showed no reliable gain (1.094701x versus
  1.084931x). Its source and binary are retained; standard ReentrantLock is restored.
- `ablegraal-v12-await-payload` (`92204937...`) adds local receive transport.
  The first short point passed at 0.976981x, but a longer matched window did
  not confirm it. With 1,000 excluded warmups, 5,000 samples and five cohorts,
  native Go averaged 179,805 ns, the original baseline 609,387 ns, published
  probes 196,454 ns and payload storage 195,495 ns per 10,000 steps. The latter
  is 1.087262x Go, still a miss. All samples and GC costs remain included.
  Full JVM short/vet and a matching rebuild pass for this candidate.
- A flag skipping condition notifications before the first blocking wait
  showed no gain in its long window: 1.050536x Go versus 1.047307x preceding.
  Retain the experiment without treating either window as an acceptance pass.

The source directories `able-graal-await-{locks,published,lazy,kernellock,payload}-source`
contain changed-file overlays with hashes tied to the immutable baseline.
The longer timing series addresses short-window variability; earlier points
remain separate evidence. A short passing point never establishes completion.

API audit: all the timing points above used an inherited file-compilation
shortcut for Channel/Await-only imports. Their JARs contain no canonical
Awaitable interfaces or source/native adapters. The same shortcut applied to
the dynamically compiled child. These are prototype-lane measurements, not
canonical API performance. File compilation now loads ordinary stdlib imports;
only the explicit Channel/Mutex kernel capability boundary retains its provided
import shortcut. A standalone test using only `import able.concurrency.{Await}`
constructs a first-class arm, calls its protocol method and awaits it. The corrected canonical route initially exposed another compiler failure: each
package overwrote the JVM identity of the shared builtin iterator-result union
with its own sentinel type. Keeping that storage layout immutable fixes ordinary
canonical Channel iteration. A regression imports Channel/Await normally and
iterates a closed channel. Full JVM short (74.613 seconds), vet and focused
checks pass for compiler `2dad93fd...` (`ablegraal-v12-await-canonical-layout`).
Its complete compiler source and matching overlay rebuild are retained in
`/var/tmp/able-graal-await-canonical-layout-source`.

Canonical long-window retiming (1,000 excluded warmups, 5,000 samples, five
cohorts) takes 1.064085x Go in the first window. A second matched window takes
1.031226x. Both miss 1.02. Static and runtime-defined JARs now contain the
canonical adapters; the benchmark retains raw dynamic children in its work
directory. A native-carrier unwrapping experiment takes 1.050646x in that
second window and shows no reliable gain. Its source/binary and all samples
are retained; the optimization is reverted. These windows cannot be compared
as a causal speedup against prototype-lane figures.

The corpus checker now follows the Go harness for omitted output streams; an
explicit empty array remains an assertion of no output. Contract tests and
three executions of the ensure-error fixture pass. Its new corpus pass is a
harness correction, not a runtime capability. Complete conformance comparisons
are retained separately from runtime changes. Legacy raw-source prototype tests remain separate.

The current storage candidate adds shared reference/integer channel buffers.
Only <=64-bit integer/char primitive carriers select a long ring; nominal,
interface, optional/result and other payloads retain shared reference storage.
Unbuffered channels allocate no unused buffer. Tests cover wrapped growth at
16/32/37 slots, non-power-of-two capacities, signed/unsigned widths, Unicode,
reference identity, nils and close/drain. Ordinary send/try_send now apply the
same argument coercion rules as function calls and await_send, including
optional/interface payloads. No user container names receive special lowering.

An independent semantic probe found that direct patterns over nested optional
channel results miss their logical leaves. Both Go interpreters produce
`true,true,9`; the JVM produces `false,false,9`. The recursive `or` operator
handles those results correctly. The isolated reproducer and failed loader
attempts are retained separately; general outcome/union pattern normalization
remains open in `spec/TODO_v12.md`.

A subsequent candidate removes only the second array clone at the compiler
boundary: source lowering already constructs a fresh private arm snapshot before
calling any protocol method. General public Java callers keep the defensive
clone. A readiness method mutating the original Able collection must not replace
the selected snapshot; focused coverage checks that behavior. This candidate is
retained as compiler `/var/tmp/ablegraal-v12-await-owned`, SHA
`22ebf2fd1576f495a45bf3566f5e8a2bca4ae520d3f1bc62025d1e63246ae4cf`.
Full JVM short (74.182 seconds), vet, matching rebuild and fresh conformance
pass their applicable checks. Selected conformance is 262/371, canonical
298/371 and corrected canonical 299/371 in one execution each. Every prior
input/pass is retained for this candidate. Only the ensure-error harness
correction adds a stable match; the extra corrected-root future match remains
scheduling-dependent. The intermediate canonical-layout run reproduced that
known future mismatch, so its raw corrected-root pass set differs from the
single-run baseline. All raw comparisons remain, including that difference.

The owned snapshot takes 1.002014x Go in its first long window (182,571 ns
versus 182,204 ns per 10,000 steps), and 0.980299x in confirmation (175,372 ns
versus 178,896 ns). Both use 1,000 excluded warmups, 5,000 samples and five
cohorts. Cohort means vary; keep both complete windows and every GC cost.
Static and raw dynamic JARs use canonical adapters in every cohort. These
are acceptance points for this workload, not a universal or aggregate score.

Fresh spawn means (200 excluded warmups, 100 samples, five cohorts) are
0.001395x Go for roundtrip, 0.034177x for yield, and 1.753368x for handoff.
The last remains a miss. Paired handoff means are 8.299 ms for the preceding
compiler and 7.080 ms for this candidate versus 4.038 ms Go; do not infer a
stable gain from one variable window. All 76 preceding benchmark source/harness
files remain unchanged. No new aggregate 43-workload score is established.
A separate JFR diagnostic still samples predominantly AQS lock state/CAS paths.
Sampled allocation weights are not exact per-step allocation totals. All checks
finish before timing; the profile is separate from primary timing.

The complete checkpoint is
`v12/docs/perf-baselines/2026-10-27-graal-await-readiness-source-manifest.json`,
SHA `9f4915018cbe3f4160d91e24895af3d1c50e40aea53a023ee14eb0ad93312270`.
Its snapshot `/var/tmp/able-graal-await-readiness-source` was replayed and
post-audited: 3,409 sources, 9,562 dependencies, 30 artifacts and 256 evidence
files. All 145 preceding evidence files remain unchanged. There are 39,000
warmup and 154,500 timed checksum checks across the two long await windows and
fresh spawn comparison. Every checksum matches.

Next: fix general nested-outcome patterns and remaining canonical compile/ABI
coverage. Channel handoff still
requires a general scheduling/locking improvement. No Go interpreter, AST,
grammar, normative spec or canonical stdlib change is needed for these storage
optimizations. The earlier native Go AOT Array Awaitable failure and root-wrapper
historical-ledger failure remain open.
