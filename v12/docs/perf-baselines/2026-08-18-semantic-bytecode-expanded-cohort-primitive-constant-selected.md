# Semantic Bytecode Expanded Cohort Selects Prepared Primitive Constants

Date: 2026-08-18

Decision: retain no production or test code and select repeated primitive
constant decoding under `OpLoadConstant` as the next production-neutral
feasibility target.

The exact profiled executable SHA-256 is
`9821ba56b74c5da516b6c1922a0d4593259dbd4d72559e78ff91371d38d019a6`,
matching the retained primitive-result-aux binary. This tranche changed no
executor, heap, semantic ABI, compiler, stdlib, legacy interpreter, language,
dependency, primitive carrier, nominal lowering, benchmark rule, or WASM path.

## Cohort qualification

Ten existing external applications were probed through explicit
`semantic-bytecode` mode. Each used its canonical source, arguments, and
external Ruby verifier.

Six unlike applications selected before evaluation and verified:

- `fixed_width_128`: signed and unsigned 128-bit primitive arithmetic;
- `distance_field`: dense floating-point work and the `hypot` host effect;
- `array_slice_window`: static Array slicing and integer aggregation;
- `future_await_race`: Future scheduling, awaiting, and cancellation;
- `future_pipeline`: sustained Future/channel scheduling; and
- `mutex_ledger`: mutex-protected shared nominal state.

`rational_series`, `option_result_config`, `regex_stream_audit`, and
`unicode_scalar_pipeline` completed and verified only after pre-start
semantic rejection selected fresh legacy bytecode instances. They are excluded
from all semantic profile and reach claims.

The complete qualification table hashes to
`3d444868c376e84ad60a07bc89f16b27e43a091bea65bf6f4cbe8b22a0363995`.

## Measurement protocol

The six new applications retained their isolated qualification caches. The
six current applications received separate isolated warmups. Five fresh
profiled processes per application then captured CPU and alloc-space profiles
simultaneously.

All 60 measured processes were serialized on CPU 15 with `GOMAXPROCS=1`,
`GOMEMLIMIT=2GiB`, a 120-second timeout, source-root-only resolution, the
goroutine executor, selection tracing, and disk-backed `/var/tmp`. Every
process hit its cache, selected semantic bytecode before evaluation, produced
one stable application hash, and passed its external verifier. Active
workstation CPU load was not an admission gate.

The 60-run table hashes to
`ce766f3cc3380ee6f508c01689972e542957e63a451fde61afc197b92426d79b`.
The per-application owner summary hashes to
`0141dcb53d8fdae3cbd6c443b5da45490852aea4f152ab03f58e1e5036f06edf`.

## Expanded profile corpus

| Cohort | Application | CPU total | Mean wall | Mean RSS | Allocation total |
| --- | --- | ---: | ---: | ---: | ---: |
| Expanded | Array slice window | 3.04 s | 0.652 s | 92,529 KiB | 137.79 MiB |
| Expanded | Distance field | 5.82 s | 1.212 s | 78,754 KiB | 149.49 MiB |
| Expanded | Fixed width 128 | 90.41 s | 18.170 s | 167,235 KiB | 6,287.18 MiB |
| Expanded | Future await race | 0.21 s | 0.084 s | 69,653 KiB | 93.53 MiB |
| Expanded | Future pipeline | 4.18 s | 0.892 s | 171,962 KiB | 10,520.13 MiB |
| Expanded | Mutex ledger | 1.01 s | 0.250 s | 114,630 KiB | 256.60 MiB |
| Current | Audio voices | 6.71 s | 1.394 s | 144,598 KiB | 762.49 MiB |
| Current | Packet codecs | 5.29 s | 1.114 s | 116,863 KiB | 371.58 MiB |
| Current | Scene tiles | 2.02 s | 0.456 s | 118,983 KiB | 293.69 MiB |
| Current | State machines | 0.78 s | 0.204 s | 102,151 KiB | 152.04 MiB |
| Current | Stateful pipeline | 2.63 s | 0.586 s | 201,094 KiB | 5,385.56 MiB |
| Current | Tree folds | 1.09 s | 0.262 s | 108,886 KiB | 247.16 MiB |
| Aggregate | 12 applications | 123.19 s | — | — | 24,657.25 MiB |

The fixed-width program intentionally contributes a much longer sustained
sample. Candidate selection therefore uses exact per-application reach, not
aggregate weight alone.

## Selected exact owner

Every executed `OpLoadConstant` currently reads the stable
`semanticabi.ConstantRecord` and decodes its tag and byte representation
again. Integer loads rebuild a `uint128` magnitude byte by byte, decode the
integer aux, and then pack an immediate or allocate a wide value. Other
immediate primitive tags similarly repeat validation and packing.

The exact `Executor.loadConstant` owner is sampled in five of six expanded
applications and ten of twelve total applications:

| Scope | Flat CPU | Cumulative CPU | Reach |
| --- | ---: | ---: | ---: |
| Expanded six | 0.24 s | 3.06 s | 5/6 |
| All twelve | 0.28 s | 3.19 s | 10/12 |

The exact `integerConstant` child owns 0.44 flat / 0.70 cumulative seconds
across five expanded applications and 0.50 / 0.79 seconds across nine total
applications. It supplies direct sampled broad reach independent of the
fixed-width-only string path.

Fixed width also attributes 1.91 CPU seconds and 1,448,920,139 allocation bytes
to `loadConstant -> newString`. That is material evidence that heap-backed
constant handling can be expensive, but it appears materially in only one
application. It does not independently authorize a string cache or a
fixed-width special case.

The candidate is therefore prepared primitive constant decoding, not
application-specific string reuse. A feasibility model must first distinguish:

- immediate bool, nil, void, char, float, and at-most-64-bit integer constants
  that can be represented directly as `executionValue`;
- wide integer constants whose decoded `uint128` is stable but whose current
  semantic value is heap-backed;
- string constants whose bytes are stable but whose identity, lifetime, and
  root behavior must remain exact; and
- malformed or unsupported records that must retain current errors.

## Excluded larger owners

Larger repeated samples do not advance:

- `runFrame`, frame store/refresh/argument work, and binding/register
  descendants remain closed frame routes;
- `resolveMember`, `getMember`, `baseTypeName`, and their map/string
  descendants remain closed member/index/type routes;
- `integerBinaryResult` and `binaryResult` contain required arithmetic and
  the previously rejected whole-operation primitive predecode route;
- `integerKind`, immediate packing, wide arithmetic, and heap cell access are
  the current primitive/semantic work itself;
- mutable `cloneFields` samples retain their snapshot contract;
- `NewFields`, heap slots/layouts, objects, arrays, and backing storage are
  required state unless an exact constant-only model proves otherwise;
- `HostRegistry.Update` owns 15,962,907,491 bytes but appears only in the two
  related stateful pipeline programs and fails the three-unlike-program gate;
- legacy small-integer-box initialization owns 1,506,775,080 bytes and remains
  closed interpreter-package ballast; and
- parser, loader, image preparation, profiler setup, Go allocation/GC, cgo,
  map, byte, and string mechanisms are not one independently removable Able
  owner.

Prepared primitive constants are a new narrow metadata/value fact. They do not
reopen the rejected whole-operation opcode plan and require no named nominal or
container rule.

## Verification and scope

- 6/10 qualification probes selected and verified; four verified legacy
  fallbacks were excluded;
- all 60 profiled processes were cache hits, selected before evaluation,
  produced stable output, and verified;
- the four governing expanded applications passed in 20.298 seconds with zero
  ordinary crossings; complete command wall time was 20.90 seconds at 193,260
  KiB peak RSS;
- direct future-pipeline execution completed 10,486,026 instructions with zero
  ordinary crossings, 32,806 host crossings, and zero live host objects;
- direct mutex-ledger execution completed 4,243,578 instructions with zero
  ordinary crossings, 16,395 host crossings, and zero live host objects;
- the current six canonical applications passed their argument-admission and
  zero-crossing digest guard in 6.044 seconds;
- profiled process peak RSS was 221,968 KiB;
- the complete scratch tree peaked at 60 MiB on disk-backed `/var/tmp`;
- the temporary direct-stat checker was removed; and
- no persistent source or test file changed.

The external scoreboard is unchanged because no execution implementation
changed.

## Next recommendation

Build a production-neutral prepared-primitive-constant feasibility model and
exact twelve-application reach inventory before authorizing a live A/B.

Why: stable constant records are repeatedly decoded in five unlike new
applications and ten total applications, making this the largest exact
eligible owner after the required exclusions. Profiles establish broad CPU
reach but do not identify the exact dynamic distribution of immediate, wide,
string, malformed, and fallback constants.

What it entails: temporarily count `OpLoadConstant` executions by
application, code image, constant index, tag, aux, and carrier class; repeat the
inventory for stability and remove the observer. Build a test-owned per-code
constant-table model that predecodes only immediate primitive values, with
unchanged fallback for strings and wide values initially. Prove malformed
record errors, signed/unsigned widths, chars, float bits, nil/void/bool,
aliasing, repeated instances, cache decode, instruction size, rooting, GC, and
zero allocations for immediate loads. Model heap-backed constants separately
and do not advance them without exact value/identity/lifetime parity. Require
material modeled reach in at least three unlike applications before a live
candidate receives repeated verifier-backed A/B measurement.

Why it is important: moving stable primitive bytes out of the execution loop
is a general step toward native typed execution. It can preserve Go-native
primitive carriers and zero ordinary compiler/interpreter crossings without
broadening the ABI, specializing a nominal type, or repeating the rejected
whole-operation predecode.
