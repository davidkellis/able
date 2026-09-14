# Semantic Bytecode Primitive Result Aux Feasibility Authorized

Date: 2026-08-18

Decision: authorize a live A/B for hoisting only primitive integer result-aux
normalization into runtime-private executable instructions. Retain one
production-neutral feasibility test and no executor change in this tranche.
The temporary observer was removed, and the rebuilt executable exactly matches
the retained `ceb4a48d…` binary. This does not reopen the rejected broader
predecoded integer-operation route.

## Immediate question

The retained-binary frontier attributes 0.28 of 19.02 sampled CPU seconds
(1.47%) to
`integerBinary -> auxForType -> integerAuxForName -> baseTypeName`. Executable
instructions already store a stable result-type string, but integer execution
normalizes that same string on every operation. Before changing the executor,
this tranche had to prove the exact live distribution, static instruction
reach, fallback semantics, and local removable cost.

## Exact six-application reach

A temporary observer counted the existing `auxForType` result without
replacing it. Three complete runs executed audio voices, packet codecs, scene
tiles, state machines, stateful pipeline, and tree folds. Every run repeated
the exact frozen distribution and retained zero ordinary crossings. The
observer and its test were then removed.

One six-application run performs 5,675,556 result-aux recoveries. Recognized
primitive result names account for 1,650,192 calls; dynamic result names use
the operand-derived fallback for 4,025,364 calls. Both groups can avoid string
normalization: a true known bit selects the stored primitive aux, while a false
known bit preserves the existing masked operand fallback.

| Application | Calls | Known primitive | Operand fallback |
| --- | ---: | ---: | ---: |
| Audio voices | 2,152,956 | 587,865 | 1,565,091 |
| Packet codecs | 1,020,002 | 340,031 | 679,971 |
| Scene tiles | 819,382 | 395,230 | 424,152 |
| State machines | 484,365 | 24,613 | 459,752 |
| Stateful pipeline | 540,676 | 81,920 | 458,756 |
| Tree folds | 658,175 | 220,533 | 437,642 |

The exact 23-row distribution hashes to
`e2d2999b1323a5868cb6df2cab5de170c49a195105dd1c9d4276583b2598f36a`.
Its canonical JSON representation is also pinned by the retained test at
`253301d1ed7c8a96602afe40e0014bce9b664ce7eeac1061b38e8d470c32b1df`.

A separate static walk covers 271 unique executable code images and 733
unary/binary instruction occurrences. After excluding comparisons and static
operator dispatch, 651 instruction sites can use the narrow normalization
fact, with material reach in all six applications:

| Application | Normalization-capable sites |
| --- | ---: |
| Audio voices | 109 |
| Packet codecs | 124 |
| Scene tiles | 99 |
| State machines | 107 |
| Stateful pipeline | 86 |
| Tree folds | 126 |

The 80-row aggregate instruction inventory encodes to 11,759 bytes and hashes
to `ebccb3b91e13f22eb8e3523508a2525ea91e228d0881f0d6b4ae1477b1637c96`.
The six-row summary hashes to
`ceb06d2b85a9e17579ceb75cb7688734f11b5fb588f78be3f13011448447ef22`.

## Retained feasibility model

The 433-line test-owned model stores `{aux uint32, known bool}` and resolves an
operation exactly as the current `auxForType` path does. It proves parity for:

- signed and unsigned 8/16/32/64/128-bit names;
- `isize`, `usize`, and `ArrayHandle` aliases;
- qualified, whitespace-padded, and generic primitive spellings;
- empty, dynamic, boolean, nominal, and generic-container names;
- every current primitive fallback plus indirect aux bits and maximum `uint32`;
- unary and binary instruction inventories, comparison exclusions, and static
  dispatch exclusions; and
- unchanged explicit cast-target decoding and wide-integer coverage.

Both the current lookup and the model allocate zero objects. The candidate is
therefore a CPU-only metadata hoist, not an allocation, carrier, boxing, or ABI
change.

## Repeated direct measurement

Five pinned, serialized cohorts produced 30 real-distribution samples. Each
sample alternates the current normalizer and the predecoded model over the
exact observed call counts and uses the median of seven internal repetitions.

| Application | Current mean | Model mean | Direct speedup |
| --- | ---: | ---: | ---: |
| Audio voices | 10.230800 ns/query | 0.378600 ns/query | 27.022715x |
| Packet codecs | 10.127200 ns/query | 0.374600 ns/query | 27.034704x |
| Scene tiles | 9.796200 ns/query | 0.376000 ns/query | 26.053723x |
| State machines | 10.669200 ns/query | 0.367200 ns/query | 29.055556x |
| Stateful pipeline | 10.493000 ns/query | 0.369200 ns/query | 28.420910x |
| Tree folds | 10.126800 ns/query | 0.373400 ns/query | 27.120514x |

The unweighted 30-sample mean falls from 10.240533 to 0.373167 ns/query, a
27.442251x direct speedup. The raw table hashes to
`c210ff84a70e815ceb22053f5d1b04be033607ca3d223d97c622e50daa065237`.
This is a local feasibility result, not an end-to-end application claim. With
the profiled owner at 1.47% of merged CPU, the live effect is expected to be
small and must be resolved by a larger interleaved A/B.

## Verification and scope

- focused lifecycle, parity, inventory, allocation, and measurement tests pass
  three times in 11.87 seconds with 275,252 KiB peak RSS;
- the temporary observer repeats all six distributions three times in 20.61
  seconds with 271,992 KiB peak RSS and is absent from retained source;
- the complete semantic-runtime package passes in 95.35 seconds with 241,896
  KiB peak RSS; each new test remains far below one minute;
- the first full-package attempt reached Go's package-wide 60-second alarm
  while its active existing subtest had run only five seconds; the complete
  rerun used a 180-second package allowance;
- the post-removal CLI rebuild hashes exactly to
  `ceb4a48d00f5b94ea81abbe82beac32efc78b53563fc225194dcc3c94b2795a2`;
- all work used fixed CPU affinity, `GOMAXPROCS=2` or 1,
  `GOMEMLIMIT=2GiB`, and disk-backed `/var/tmp`; and
- no semantic ABI, compiler, stdlib, legacy interpreter, language, dependency,
  primitive carrier, nominal, benchmark-specific, or WASM rule changed.

The external scoreboard is unchanged because production execution is
unchanged.

## Next recommendation

Implement only the runtime-private primitive result aux plus known bit and run
a live six-application A/B before deciding whether to retain it.

Why: all six unlike programs materially execute the normalization, the exact
known and fallback distributions repeat, and the model removes nearly all
local normalization cost with exact semantic parity. A production result is
still uncertain because the owner is only 1.47% of sampled CPU.

What it entails: compute the aux/known pair once while constructing unary and
eligible binary executable instructions; pass it only to the existing integer
result-kind selection; and preserve operand fallback when known is false.
Leave comparisons, explicit casts, operator dispatch, operand carriers,
arithmetic, wide-integer behavior, and interpreter boundaries unchanged.
Promote the model cases to live guards, then run at least 20 interleaved
warm-cache baseline/candidate pairs for every application with stable output,
independent verification, semantic selection, zero-crossing proof, and
equivalent reference runs. Capture repeated CPU/allocation profiles and remove
the candidate unless broad end-to-end evidence is positive.

Why it is important: this is the narrowest general route from string metadata
work toward native typed bytecode execution. It reduces repeated runtime
normalization without boxing Able primitives, crossing into the interpreter,
special-casing a nominal type, or reviving the broader operation-predecode
experiment that already failed the unlike-program retention gate.
