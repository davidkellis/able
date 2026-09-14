# Semantic Bytecode Comparable Global Key Feasibility Authorized

Date: 2026-08-18

Decision: authorize a live A/B for one private comparable global-index key and
retain only a production-neutral model test in this tranche. A temporary
observer proved exact broad reach and was removed. The final executable again
hashes exactly to the retained `fd3d7aad…` baseline. No executor behavior,
program image, heap, semantic ABI, compiler, stdlib, legacy runtime, selection,
language, dependency, nominal rule, benchmark rule, or WASM path changed.

## Immediate question

The refreshed retained-binary frontier attributed 71.50 MiB and 1,051,910
sampled allocations to `Executor.loadGlobal`'s
`packageName + "\x00" + name` map operand. Before production could replace that
temporary string with a comparable two-string key, this tranche had to prove
exact application reach, current fallback behavior, and a zero-allocation
model using real lookup distributions.

## Exact live inventory

An opt-in temporary observer counted the original lookup without replacing or
bypassing it. Each application was warmed once, then executed and independently
verified three times with semantic selection tracing. All 18 measured processes
hit their isolated image caches, selected before evaluation, produced their
stable output hashes, and passed verification. Every application's complete
per-key histogram and digest repeated exactly three times.

| Application | Attempts | Indexed hits | `TypeRef` fallbacks | Unique keys | Digest |
| --- | ---: | ---: | ---: | ---: | --- |
| Audio voices | 163,850 | 163,844 | 6 | 10 | `1185f3f9…` |
| Packet codecs | 116,755 | 116,749 | 6 | 10 | `c1c2a73f…` |
| Scene tiles | 49,163 | 49,157 | 6 | 10 | `ebe3a801…` |
| State machines | 32,786 | 32,780 | 6 | 9 | `11bb4542…` |
| Stateful pipeline | 90,120 | 90,114 | 6 | 9 | `59396506…` |
| Tree folds | 49,304 | 49,298 | 6 | 9 | `dd86c142…` |

One six-application cohort executes 501,978 qualified composite lookups:
501,942 indexed hits and 36 imported-alias `TypeRef` fallbacks. No application
uses the unqualified scan or ambiguity path in ordinary execution, but those
paths remain part of the modeled parity gate. The exact census resolves the
profile sampling gap for state machines and proves the relation reaches all six
unlike programs.

The 18 raw rows are retained in
`2026-08-18-semantic-bytecode-global-key-feasibility-authorized-raw-inventory.tsv`
with SHA-256
`ebe339bd8044d68937ea2c12837984d8c769e6759628ff21de3025b2b1ed64ea`.
The complete sorted histograms are retained in the sibling `-inventory.json`
with SHA-256
`22a9238c8ac15371e64b57ae0461f448899d5f787b7df4828912d1e7612ed924`.

## Retained feasibility model

The 326-line test-owned model constructs both the current `map[string]uint32`
index and a candidate `map[{packageName, name string}]uint32` index from the
same frozen program globals. It retains no production import or hook.

The real-distribution gate loads all six current program images and proves both
indexes return the same indexed, scanned, ambiguous, or `TypeRef` outcome for
every observed query and every frozen program-global key. An adversarial gate
separately preserves:

- qualified indexed hits;
- last-declaration behavior while constructing duplicate keys;
- an unset last duplicate falling through to an earlier set global;
- unqualified same-name ambiguity;
- a wrong-package miss falling through to the current name scan; and
- imported-alias and ordinary miss `TypeRef` fallback.

## Repeated direct measurement

Five focused cohorts produced 30 real-distribution samples. Each current
concatenated lookup allocates exactly one object; every comparable-key lookup
allocates zero.

| Application | Current mean | Comparable mean | Speedup |
| --- | ---: | ---: | ---: |
| Audio voices | 44.424 ns/query | 22.321 ns/query | 1.990x |
| Packet codecs | 48.251 ns/query | 23.308 ns/query | 2.070x |
| Scene tiles | 48.504 ns/query | 23.799 ns/query | 2.038x |
| State machines | 51.440 ns/query | 21.357 ns/query | 2.409x |
| Stateful pipeline | 48.276 ns/query | 25.002 ns/query | 1.931x |
| Tree folds | 46.871 ns/query | 21.083 ns/query | 2.223x |

The unweighted 30-sample mean falls from 47.961 to 22.812 ns/query, a 2.102x
direct speedup. The raw cohort hashes to
`708468277e11d9e4ef251205d0bee015aa4edfb9b24399b475d0025be092374c`.
These are local feasibility measurements, not an end-to-end performance claim.

## Verification and scope

- the focused model passed five times in 11.83 seconds with 188,236 KiB peak
  RSS;
- the complete semantic-runtime package passed in 86.72 seconds with 192,948
  KiB peak RSS;
- each focused test completes in roughly 2.4 seconds;
- the observer string and types are absent from the retained source;
- rebuilding after observer removal reproduces final binary
  `fd3d7aad8a4d7610544b6c8473c6f0f4b22d341cef7aabc918d50a120efe87f2`;
- the complete disk-backed `/var/tmp` scratch tree peaked at 351 MiB and is
  removed after retaining this evidence; and
- no scoreboard update is warranted because the default bytecode engine and
  production execution are unchanged.

## Next recommendation

Implement the private comparable global key and subject it to a live
six-application A/B before deciding whether to retain it.

Why: all six unlike applications execute the relation, the modeled key
preserves current hit/fallback behavior, and the direct rule removes one
allocation while more than doubling lookup throughput. Production timing is
still the required retention authority.

What it entails: introduce one unexported `{packageName, name string}` key,
change only `globalByKey` construction and lookup, and promote the duplicate,
unset, ambiguity, miss, and `TypeRef` parity cases to live guards. Run at least
ten interleaved warm-cache baseline/candidate pairs per application with stable
output, external verification, selection, and zero-crossing proof. Capture
repeated allocation profiles and require the exact line-10 concatenation owner
to disappear. Remove the candidate if any broad timing or correctness gate
fails.

Why it is important: this is a general metadata-index correction that keeps
ordinary execution inside one semantic owner while eliminating a temporary Go
representation on more than half a million current lookups per cohort. It
advances Python/Ruby competitiveness without boxing, nominal special cases, or
compiler/interpreter crossings.
