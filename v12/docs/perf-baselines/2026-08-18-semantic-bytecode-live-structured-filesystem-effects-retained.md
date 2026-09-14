# Live Structured Filesystem Effects Retained

Date: 2026-08-18

Decision: retain the general synchronous semantic filesystem boundary for
`fs_read_lines_prefix_text_fast/2` and `fs_split_lines_fast/1`.

All seven unlike native-input applications now select semantic bytecode before
evaluation, execute to canonical verifier output, and never enter the legacy
interpreter/runtime owner. The boundary is retained as an architectural and
correctness closure, not as a broad speed claim: three applications beat
legacy bytecode, while four expose large sustained semantic-runtime costs that
the next profile tranche must explain.

No compiler, semantic ABI format, canonical stdlib, legacy interpreter,
language, dependency, non-primitive nominal, named-container, benchmark, or
WASM change was made.

## General host and ownership rule

The host boundary accepts only a copied path string and signed 32-bit count,
then returns copied bytes or a Go error. It retains no file, Able value,
semantic cell, object ID, or heap pointer. The semantic executor alone builds
the result graph:

- successful prefix reads become a semantic String and the success member of
  the declared `IOError | String` result;
- split results become fresh mutable native semantic Arrays whose elements are
  fresh semantic Strings;
- failures become canonical `able.io.IOError` graphs with the declared kind,
  message, and path fields; and
- graph construction is collection-atomic and leaves no host object behind.

The implementation matches the canonical stdlib behavior: the file is opened
before a nonpositive count is handled; LF, CRLF, and bare CR delimiters are
normalized; the final unterminated line is retained; every selected line gets
one LF; invalid UTF-8 bytes are preserved; the scanner accepts large tokens;
empty split input yields an empty Array; and exactly one trailing split empty
is removed. Host errors map through the canonical NotFound,
PermissionDenied, AlreadyExists, InvalidInput, TimedOut, BrokenPipe, Closed,
and Other variants.

This is a structured host effect at the language/runtime boundary. It adds no
special treatment for an application, stdlib container, or non-primitive
nominal type.

## General correctness blockers exposed by live input

Full application execution revealed four independent runtime rules that the
prior prepared-only frontier could not exercise:

1. Starting an inner match cleared registers bound by an outer match. Pattern
   state now clears only uncommitted match metadata; committed registers obey
   normal semantic-register lifetime. A nested-match guard proves the outer
   binding remains usable after the inner match.
2. Cached struct-definition objects were absent from the collector root set.
   They are now included in the consolidated executor root, so later nominal
   construction cannot reuse a stale definition ID.
3. A nominal graph could allocate intermediate heap fields or a definition and
   collect them before the final struct owned the graph. Struct construction
   now defers collection across that ownership transfer.
4. Late member dispatch recognized the native Array carrier but omitted the
   primitive String carrier. It now resolves a semantic String through the
   canonical `String` owner; a direct late `String.len_bytes` guard covers the
   rule.

These corrections are name-independent except for the primitive language type
`String`. None recognizes a benchmark, record, container, or user nominal.

## Seven-application execution gate

Every row used the canonical source, input, executor policy, and external Ruby
verifier. Each semantic sample traced selection before program evaluation.
Because selection is whole-instance and the semanticruntime dependency graph
contains neither `pkg/interpreter` nor `pkg/runtime`, ordinary execution has
no fallback boundary to cross.

| Application | Output SHA-256 | Selection | Verification |
| --- | --- | --- | --- |
| Channel rollup | `a6a1f910…` | semantic | 5/5 |
| Document pipeline | `60b369f1…` | semantic | 5/5 |
| Stencil reduction | `42870ec4…` | semantic | 5/5 |
| Signal dispatch | `cb24d4b4…` | semantic | 5/5 |
| Transform chain | `4695dbb7…` | semantic | 5/5 |
| Policy callbacks | `7f1eeebf…` | semantic | 5/5 |
| Sensor calibration | `e96cf1e3…` | semantic | 5/5 |

Focused guards additionally prove zero ordinary crossings, explicit host
crossings, raw-byte behavior, fresh identities, error graphs, roots,
collection, and complete cleanup.

## Repeated A/B result

The measurement used five independent processes per Able mode and five fresh
processes per Python/Ruby row: 35 semantic, 35 legacy-bytecode, and 70 external
reference samples. All 140 processes verified. Runs were serialized on CPU 2
with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, a 180-second guard, canonical executor
policies, and disk-backed `/var/tmp`. Each semantic application had one
isolated image-cache miss followed by four hits. Busy workstation CPU was not
an admission gate.

| Application | Legacy bytecode | Semantic bytecode | Semantic/legacy | Python | Ruby |
| --- | ---: | ---: | ---: | ---: | ---: |
| Channel rollup | 0.458 s | 14.440 s | 31.528x | 0.0358 s | 0.0458 s |
| Document pipeline | 0.222 s | 15.636 s | 70.432x | 0.0183 s | 0.0387 s |
| Stencil reduction | 1.420 s | 0.848 s | 0.597x | 0.0697 s | 0.0870 s |
| Signal dispatch | 1.226 s | 0.742 s | 0.605x | 0.0567 s | 0.0720 s |
| Transform chain | 2.150 s | 1.364 s | 0.634x | 0.1103 s | 0.1098 s |
| Policy callbacks | 0.324 s | 0.904 s | 2.790x | 0.0448 s | 0.0429 s |
| Sensor calibration | 2.148 s | 18.208 s | 8.477x | 0.0238 s | 0.0614 s |

Semantic execution improves the three numeric/control-heavy rows by
36.56%-40.28%. The four String/record-heavy rows regress by 2.790x-70.432x;
the seven-row geometric mean is 3.8279x legacy. Semantic remains 12.17x-854.43x
Python and 9.75x-404.03x Ruby, far outside the required 1.052632x ceiling.

The split invalidates any claim that the filesystem adapter itself closes a
performance target. It does establish the missing live input boundary and
makes honest cross-family profiling possible. Removing it would restore
pre-start rejection or a legacy ownership crossing rather than improve the
semantic executor.

The checked-in external scoreboard remains unchanged because semantic
bytecode is still opt-in; this dated comparison is the authoritative evidence
for the semantic tranche.

Raw sample and verifier evidence is retained in:

- `2026-08-18-semantic-bytecode-live-structured-filesystem-effects-retained-comparison.{json,md}`; and
- `2026-08-18-semantic-bytecode-live-structured-filesystem-effects-retained-interpreter-refs.{json,md}`.

Their JSON/Markdown hashes are `c37d375d…` / `6a8ff424…` and `9dfa27a8…` /
`d8954251…`, respectively.

## Verification and footprint

- Three focused repetitions passed in 9.820 test seconds and 10.41 wall
  seconds at 194,924 KiB peak RSS.
- The complete semanticruntime package passed in 217.719 test seconds and
  218.30 wall seconds at 753,260 KiB peak RSS.
- Semantic ABI passed in 0.002 seconds; full program lowering passed in 57.602
  test seconds. Their serial command took 58.02 seconds at 116,948 KiB peak
  RSS.
- Full `cmd/able` passed in 81.143 test seconds and 83.53 wall seconds at
  753,504 KiB peak RSS.
- The final 50,863,776-byte CLI hashes to
  `41a1bbea3b184cb22220e4ebfeee0980011f996cbf79a39092d725bcb5c3117c`.
- The semanticruntime dependency graph contains neither legacy
  `pkg/interpreter` nor `pkg/runtime`. All changed files remain below 1,000
  lines; the largest is 868 lines.
- The scratch tree peaked below 1.5 GiB on disk-backed `/var/tmp`; available
  memory remained about 47 GiB and no memory-pressure event occurred.

## Next recommendation

Refresh warm-cache CPU and allocation profiles across all seven live
filesystem applications, with the four regressions as mandatory witnesses,
and advance only the largest exact general owner repeated in at least three
unlike programs.

Why: the live cohort now splits sharply. Three applications already beat
legacy bytecode, while String/record-heavy applications are 2.790x-70.432x
slower. Timing alone cannot distinguish required semantic work from one shared
removable owner.

What it entails: collect repeated cache-hit CPU and alloc-space profiles under
the same verifier, affinity, memory, and selection guards; intersect complete
call ancestry across channel rollup, document pipeline, policy callbacks, and
sensor calibration, then confirm any candidate in at least one of the three
winning families. Exclude closed frame/register/call/index/GC experiments,
legacy ballast, broad execution-context changes, and every named-container or
non-primitive nominal rule. Build a production-neutral feasibility model
before any live optimization.

Why it is important: real input and zero legacy crossings are now solved. The
remaining mission is to make the native semantic path competitive without
reintroducing boxing or a second owner, and shared profiles are the evidence
needed to choose that work safely.
