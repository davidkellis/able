# Semantic bytecode Euclidean callback sequence correction retained

Date: 2026-08-18

Decision: retain a general signed Euclidean division/remainder correction in
the semantic executor. It makes `concurrent_audio_voices` and
`concurrent_scene_tiles` byte-for-byte canonical while preserving the
already-canonical `concurrent_state_machines` control and zero ordinary
interpreter crossings.

## Bisection result

The captured-callable boundary remained correct. A deterministic nine-row
sequence inventory hashed callback inputs, captures, returned scalars, and the
immediate consumer result until truncating Go arithmetic first differed from
Able's Euclidean rule. The 2,280-byte JSON encoding repeats at SHA-256
`492a5f800229cdeadfeccc6a7f565f3724ef3d00943b0b8fcda270e1b926481f`.

Audio's envelope callback continues to return the correct value. The first
later divergence is the oscillator consumer's signed amplitude division:

| Lane | Invocation | Input `(index, phase, lane)` | Envelope captures | Returned level | Dividend | Truncated amplitude | Euclidean amplitude |
| ---: | ---: | --- | --- | ---: | ---: | ---: | ---: |
| 0 | 23 | `23,22412,0` | `521,4096,640,3` | 78 | -85,800 | -76 | -77 |
| 1 | 0 | `0,4093,1` | `733,5120,576,5` | 64 | -41,408 | -53 | -54 |
| 2 | 26 | `26,41781,2` | `911,6144,704,7` | 71 | -113,600 | -91 | -92 |
| 3 | 14 | `14,25930,3` | `1103,7168,512,11` | 64 | -9,472 | 14 | 13 |

Scene's octagon lanes 0 and 2 have identical full 3,072-invocation sequence
hashes under both rules. Box lanes 1 and 3 first differ when the field halves
a negative odd interior distance before invoking the shader:

| Lane | Invocation | Point | Shader captures | Interior | Truncated distance | Euclidean distance | Canonical shader result |
| ---: | ---: | --- | --- | ---: | ---: | ---: | ---: |
| 1 | 717 | `207,33` | `17,11,19,5` | -3 | -9 | -10 | 64 |
| 3 | 299 | `297,164` | `29,17,29,11` | -1 | -10 | -11 | 167 |

The state-machine control's four complete 2,048-step callback/consumer
sequences remain identical at rolling hash `6187734668430867446`. Its relevant
operands stay non-negative, so the corrected signed rule does not alter its
state transitions.

This is one name-independent primitive rule across both failing applications:
semantic execution used Go's truncation-toward-zero `/` and `%`, but Able v12
requires a Euclidean pair with a non-negative remainder. No application,
callable, nominal type, container, or benchmark name participates in the live
implementation.

## Live correction

For direct signed integer carriers of at most 64 bits, `//` and `%` now derive
their result from one Euclidean quotient/remainder helper. Unsigned arithmetic,
wide carriers, comparisons, bit operations, division-by-zero behavior, carrier
masking, and every non-integer path are unchanged. The correction adds no box,
heap object, image field, opcode, callback, ABI surface, legacy interpreter
crossing, or dependency.

The retained regression guards cover all four sign combinations and both
operators. The previously retained predecoded-integer feasibility model was
updated to model the now-canonical current behavior rather than freezing the
superseded truncating behavior.

## Application result

Three repeated focused runs produced exact canonical/equivalent-Go output:

| Application | Before | After | Ordinary crossings |
| --- | --- | --- | ---: |
| `concurrent_audio_voices` | frozen verifier mismatch | exact canonical output | 0 |
| `concurrent_scene_tiles` | frozen verifier mismatch | exact canonical output | 0 |
| `concurrent_state_machines` | exact canonical output | unchanged exact output | 0 |

Five fresh executions of each equivalent Go application passed the canonical
Ruby verifier with stable stdout hashes:

- audio: `6ec28390bc9c749cf18e4a6fbd4bc03154345e1acf0a2f6601baab16884a6e28`;
- scene: `2c60d0d812049ff61485905f50f92e678610e9708c24849927292dd7566a15fe`;
- state machines: `96296c1ea028df4cae0d4dde3e2f8a91533b7bb4daf1f19a611ea9b0ec2b0103`.

The preserved pre-correction CLI is
`bb97701d97cdbbb16291bee38e4a9fc9be9a2f1c58697d993c5f99509e1ded9b`;
the corrected CLI is
`afe573e18662828c7f37b8d607b75f1549b108d652b8d9203e8140de0602e051`.

## Performance boundary

The isolated signed-operation benchmark remains allocation-free. Five
fixed-affinity samples averaged 0.585880 ns/op for Go truncation and 0.952140
ns/op for the complete Euclidean pair. The 0.366260 ns local correctness cost
is measurable in this deliberately stripped microbenchmark; it is not an
application-performance result.

No semantic application timing is claimed. Production selection for these
three sources still stops at the already-recorded `__able_os_args/0` boundary,
and the CLI then runs fresh legacy bytecode. Timing that process would measure
the wrong runtime. The retained masked-program guard directly executes the
semantic executor, proves exact output and zero crossings, and is intentionally
not mislabeled as an end-to-end performance A/B. A valid repeated application
comparison becomes possible only after the selection boundary is safely
closed.

## Verification

- the sequence inventory and primitive sign guards passed;
- captured-callable fixed-scalar and canonical tree-walker/bytecode guards
  passed;
- the seven-application masked execution guard passed three times in 5.979,
  6.073, and 6.221 seconds;
- the full `internal/semanticruntime` package passed in 53.096 seconds;
- `go test ./cmd/able` passed in 52.074 seconds;
- focused canonical interpreter Euclidean division/bytecode guards passed;
- every changed source file remains below 1,000 lines and every test remains
  below one minute; and
- no compiler, stdlib, language text, dependency, nominal rule, benchmark
  source, legacy interpreter/runtime, or WASM code changed.

## Next recommendation

Next refresh the production-neutral admission matrix for the eight argument-
snapshot applications, starting with the five now-canonical masked programs,
and prove a general pre-start rejection for any remaining graph/packet runtime
failure before reconsidering the argument snapshot.

Why: the Euclidean correction invalidates the prior admission count—audio and
scene now join state machines, stateful pipeline, and tree folds as exact
zero-crossing semantic executions—but production still cannot select them
because `os.args()` is unsupported.

What it entails: rerun the frozen eight-application preparation/execution
census; distinguish programs safe to start from graph visitors, packet codecs,
and telemetry; inventory whether existing static image facts can reject every
known post-start failure without names or speculative execution; and only then
re-evaluate direct executor-owned program arguments. Repeat all admission and
output checks three times before any live selection change.

Why it matters: safely closing this pre-start boundary would turn five broad,
correct, interpreter-free semantic executions into production-selected CLI
applications. That is required before honest verifier-backed Python/Ruby
performance measurements can resume.
