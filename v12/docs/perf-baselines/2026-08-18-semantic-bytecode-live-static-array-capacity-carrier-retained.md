# Live Static-Array Capacity Carrier Retained

Date: 2026-08-18

Decision: retain the general static-Array carrier correction and extend the
exact frozen association from canonical `able.kernel Array.new/0` to canonical
`able.kernel Array.with_capacity/1`.

This is a language-level native static-Array correction. It is not a Queue,
Deque, telemetry, application, benchmark, named-container, user-nominal, or
non-primitive lowering rule. No compiler, semantic ABI format, stdlib, legacy
interpreter/runtime, language, dependency, or WASM change was needed.

## Root cause and correction

Tracing graph visitors proved that capacity `2048` reached
`Queue<T>.with_capacity`, `Deque<T>.with_capacity`, and
`Array<T>.with_capacity` unchanged. The new native Array was then copied
through `SetCells`: its length and elements survived, but the Go slice's spare
capacity became zero. Subsequent native writes grew storage through capacities
1, 2, 4, 8, and 16. `Deque<T>.grow` eventually read logical slot 15 from an
underlying Array whose length was only 15, producing the prior bounds error.

The retained correction is general:

- cell-field copies preserve both Go slice length and spare capacity while
  retaining caller/storage isolation;
- heap allocation, mutation, and public snapshots preserve the same carrier
  invariant;
- executor-owned Array construction transfers its private cell carrier into
  the owned heap path without a second capacity-sized backing-buffer copy; and
- internal heap handle validation borrows the live slot instead of allocating
  a public snapshot solely to inspect its layout.

Regression guards cover public-copy isolation, owned carrier identity,
allocation/mutation/snapshot capacity, and zero-allocation Array handle
construction. The correction applies to the shared static-Array carrier; no
stdlib container or nominal-type behavior is recognized.

## Exact association and breadth

The frozen association continues to require an unflagged imported
`able.kernel` image target, an unselected builtin whole-program placeholder,
exact source/package/owner/name/arity agreement, one unique alias-normalized
static-Array member, and a static-Array result. Only `new/0` and
`with_capacity/1` are eligible. Dynamic, shadowed, ambiguous, malformed,
interface/capability, user-nominal, and every other static member fail closed.

The eight-application inventory now contains:

- 23 observed argument/Array sites;
- 22 exact selected functions;
- one genuinely dynamic `Queue<T>.with_capacity` member;
- zero unresolved sites;
- 18 legacy owner mismatches safely reconciled by exact frozen identity; and
- eight prepared applications.

The canonical inventory is 8,584 bytes at SHA-256
`62343b7c05a8acc82cb964a390f43de07aaddbc6fa790541aff3059f15367422`.
The eight-row preparation inventory is 565 bytes at SHA-256
`1ac20aee90d23e226d710a047818346a10f9f3828f2f34aeacfd03dc67edca62`.

Seven unlike masked-input applications execute to their exact canonical
outputs with zero ordinary crossings: audio voices, graph visitors, packet
codecs, scene tiles, state machines, stateful pipeline, and tree folds. Graph
visitors executes 5,623,786 semantic instructions with ten host crossings and
the 108-byte output SHA-256
`7083e50ab25e7ade4896c4f101be11ba85974bba155503104c808ce6c6c6e1bf`.

The unmasked eight-application refresh also makes graph visitors canonical.
Versioned telemetry now prepares and advances to the independent runtime
boundary `no frozen interface upcast accepts AdaptivePolicy.apply`. Its
eight-row refresh is 2,176 bytes at SHA-256
`201f4d101ac2c5ac534bcf5e847fe620a4305420507e5185d7bae0d90040e767`.
The runtime-member census drops the two now-static Array constructor sites and
contains 55 rows, 16,759 bytes, SHA-256
`23da5d5b85185d4e693b01211e796130eef742e3e1ee1a3b04d96578a1f43284`.

Under the paired filesystem feature declarations, all seven unlike
native-input families still prepare with seven production Array associations
apiece. The 822-byte admission SHA-256 is
`82d3636ccb5ebd8186bdfe51cfdf34a504f0de0c85e50ffab99d223091118656`;
the independent fully live frontier remains 661 bytes at SHA-256
`7483f7132bef3f79f85bc040f4625e96f43afff32600dd36a0b0df30dbd99a45`.
The filesystem adapters remain declared-only, so this correctness tranche
makes no new verifier-backed application performance claim.

## Verification and footprint

- Three repeated focused cohorts passed in 53.579 test seconds and 54.17 wall
  seconds at 203,908 KiB peak RSS.
- The complete semantic-runtime package passed in 117.902 test seconds and
  122.29 wall seconds at 292,964 KiB peak RSS.
- `internal/semanticabi` passed in 0.002 seconds. Whole-program lowering passed
  in 60.658 test seconds and 61.98 wall seconds at 120,652 KiB peak RSS.
- The complete `cmd/able` package passed in 86.306 test seconds and 123.44 wall
  seconds at 753,008 KiB peak RSS.
- The final 50,836,424-byte scratch CLI built in 2.67 seconds at 427,648 KiB
  peak RSS and hashes to
  `d8adddfb6948dd6e3a212be96516e1914035cdc136c7c6f6a0a72ac9397690d9`.
- The semantic-runtime dependency graph contains neither `pkg/interpreter` nor
  `pkg/runtime`. All changed files remain below 1,000 lines.
- All commands used CPU 2, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; no workstation memory-pressure event was observed.

## Next recommendation

Implement the live general structured-filesystem pair
`fs_read_lines_prefix_text_fast/2` and `fs_split_lines_fast/1`.

Why: all seven unlike filesystem-dependent applications now clear the complete
native String/char/static-Array pre-start chain. The filesystem implementation
would no longer be dormant and can be judged through real end-to-end programs.

What it entails: start from the frozen feasibility model and implement
synchronous native file input and line splitting into semantic String, Array,
union, and `IOError` graphs. Preserve path validation, line-ending/final-line
semantics, raw bytes, fresh identities, error mapping, roots, collection, and
closed ownership; retain zero ordinary crossings. Verify all seven canonical
outputs and use repeated fixed-affinity A/B comparisons against legacy
bytecode and equivalent Python/Ruby rows before making a performance claim.

Why it is important: this is the final declared-only boundary in the
seven-family native-input chain. Making it live without boxing or legacy
interpreter ownership unlocks broad semantic-bytecode profiles and the next
shared performance owner.
