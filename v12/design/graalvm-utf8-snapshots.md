# Primitive UTF-8 snapshots and validated compact decoding

Primitive String construction from bytes followed by conversion back to bytes
was the largest preceding performance miss. The JVM decoded into UTF-16, built
a String and encoded it again even when that String never escaped. v12 §§4.2
and 6.12.1 require immutable UTF-8 text and independent byte snapshots. The
optimization must retain initialization effects, strict errors, copy timing,
alias isolation and ordinary behavior for observable Strings.

## Local snapshot proof

A function-body declaration is eligible when its String value has exactly one
encoder use in a later body-level assignment or return. A complete AST walk
rejects captures, deferred/control-flow uses, repeated conversion, rebinding,
aliases, visible String reads and unknown syntax. Identifier occurrence counts
also reject shared-node ambiguities. The encoder must resolve to the canonical
kernel primitive, including imported aliases; a similarly named user function
does not qualify.

The constructor is either the primitive UTF-8 decoder or a resolved source
function whose entire body constructs the canonical primitive String from its
Array u8 parameter and that parameter's length. This is a primitive language
boundary, not a nominal-container or factory-name rule. Other String-named
structs remain ordinary nominal types. Effectful/more complex factories use
the normal path.

The argument evaluates once into typed storage. Normally the ordinary
constructor still executes and its unobservable String is discarded, preserving
validation and logical diagnostic frames. A private byte snapshot copies only
the logical source prefix at that declaration. The sole encoder takes ownership
of this fresh snapshot. Later mutation/resizing of the source cannot affect it;
the result has the same logical size/capacity as an ordinary encoding. Repeated
or deferred encodings still create separate normal results.

## Proven valid literals

The constructor itself can disappear only with two additional facts:

- The source is a fresh, uncaptured Array u8 literal in the immediately preceding
  declaration. Primitive interval reasoning proves every resulting byte belongs
  to a valid UTF-8 sequence, including overlong, surrogate and maximum-scalar
  exclusions. Positive Euclidean remainder, masks, small constants, checked
  addition/subtraction and representation-preserving casts supply bounds.
- The constructor has no observable body operation. Array length lookup uses
  the constructor's defining namespace and its complete formal receiver type,
  including captured evidence. A source callable prevents this proof.

Original byte initializers, calls, arithmetic and conversions still execute
once. Their failures retain their original locations; this pass removes only
decoding/encoding that has already been proven unnecessary. Compile-time
interval calculations use arbitrary precision and decline non-representable
bounds. Unproven byte domains retain the ordinary strict decoder.

An initial proof queried length in the caller's function scope. A regression
test exposed the lost callback: optimized output was 0 calls while the ordinary
path made 1. That candidate is rejected despite its successful speed test.
The corrected proof uses the constructor's functions/types/aliases/substitution
and formal receiver. The test compares both paths and still requires exactly
one callback. Do not weaken it or treat the rejected timing as final evidence.

## Decoder

The runtime keeps its ASCII path. A small direct path decodes valid two-byte
UTF-8 sequences representable in Latin-1 into compact byte storage. It copies
the ASCII prefix and constructs an independent String. Other Unicode and
malformed sequences use the unchanged general decoder, preserving exact error
offsets. A preceding prevalidated-JDK-constructor experiment was slower and is
rejected; its source, binary and raw timing are retained.

## Verification

Final compiler `/var/tmp/ablegraal-v12-compact-utf8-final` has SHA
`fe33bd57da077f66b6f26c65693ae9271e7bbe736f8be54566f714c8f53a0b93`.
Its independent rebuild matches. JVM short passes in 95.052 s. Both full strict
Go interpreter packages pass in 109.474 s / 109.089 s; focused checks and vet
pass. The Go interpreter production sources, parser/AST, spec and canonical
stdlib are unchanged.

The strict JDK decoder oracle now checks 91,141 cases, preserving all 89,141
preceding inputs and adding longer Latin-1 sequences and invalid suffixes.
Logical-prefix decoding ignores stale capacity and returned Strings survive
input mutation. A separate Go UTF-8 oracle checks 1,178,881 constant literal
cases: every Unicode scalar, empty/one/two-byte inputs and boundary-prefix
mutations. All agree. Numeric tests retain initializer effects, overflow,
negative Euclidean inputs and unproven surrogate checks.

Bytecode and execution checks verify selected functions use owned byte copies
and omit encoding, while repeated/captured/visible Strings retain the ordinary
path. Tests cover renamed pure factories, misleading effectful factory names,
embedded NUL, source clear/resize, capacity, alias isolation, strict failures and
identical optimized/ordinary constructor diagnostic frames. The source-scope
callback failure, initial broad artifact assertion and test-source correction
remain recorded separately from passing checks.

Canonical conformance is 307/376: 43 compile errors, 10 diagnostic-unverified,
11 setup-unverified and 5 output mismatches. Every one of the preceding 375
fixture inputs and every preceding pass is preserved; no compiler panic occurs.
New shared fixture `06_12_32_utf8_byte_snapshots` passes JVM and both strict Go
modes. The root wrapper verifies 376 seeded fixtures, then retains its existing
performance-ledger mismatch. It is not green.

## Timing

All preceding 46 programs, native controls, counts, adapters and oracle inputs
remain unchanged. Comparisons use 200 excluded warmups, 100 samples and five
alternating cohorts on the same CPU; the await frontier keeps its longer
window. All ordinary execution/GC remains timed. Parent/dynamic JARs, setup,
warmup/sample checksums, native controls, source views and failed experiments
are retained. No checks/builds or broad source copying overlap primary timing.

Intermediate paired String results:

| Experiment | JVM / native Go | Outcome |
| --- | ---: | --- |
| Prevalidated JDK constructor | 2.816671 | Rejected slowdown |
| Direct compact decoder | 1.826192 | Correct, still misses |
| Private byte snapshot, ordinary constructor retained | 1.173259 | Correct, still misses |
| Literal proof before source-scope correction | 0.802735 | Rejected correctness bug |

The final fixed compiler passes 27/44 unchanged frontier rows. Both scalar
variants still miss at 1.458243x and 1.428293x native Go. Combined: 27/46,
nineteen misses; no compilation or checksum fails. Every one of the 100,000
excluded warmup and 95,000 timed checksum records matches.

String takes 0.816825x native Go in the full frontier; all five cohort ratios
pass, ranging from 0.766044 to 0.870529. A separate paired test of the corrected
compiler takes 0.832116x Go and 0.437159x the preceding JVM. Every cohort improves
over that JVM and meets 1.02. Across all five paired experiments, including the
rejected variants, 17,000 warmup and 8,500 timed checksums match. No intermediate
pass substitutes for the corrected compiler's result.

The two additional full-frontier passes are String and await. The String
improvement is supported by the paired comparison. Await's 1.012905x pass is a
new measurement of its existing implementation; do not attribute its scheduling
variation to this String optimization. Nineteen other rows still miss the goal.

## Resume

Full v12 and universal 1.02 remain unmet. Complete dynamic/nominal ABI,
initialization and loader ownership, host/kernel handles, remaining callable
and pattern coverage, diagnostics/setup and the 227-heading normative review.
The §5.2.7/§5.3 audit confirms that proven structure mismatches need runtime
Error results, not compile rejection. General declaration planning must preserve
undefined bindings and atomic commits, including extra positional names; the
existing two fixture rejections are not fixed by this optimization.

Continue measured misses using shared primitive and nominal rules. Extend
snapshot proofs only when complete use/effect/ownership facts remain valid.
Mixed Unicode decoder costs outside the measured corpus remain unranked.

Source/evidence checkpoint:
`../docs/perf-baselines/2026-10-27-graal-compact-utf8-source-manifest.json`.
