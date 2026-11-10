# Source-copy audit and unchanged application controls

Date: 2026-11-08. This is an audit, not a new timing qualification.

The denominator remains a semantically equivalent handwritten standalone Go
program compiled by native Go. It is never Able-to-Go compiler output. Acceptance
requires warmed Able elapsed time / native Go elapsed time <= 1.02 for every
measured representative workload. Initial warmup is separately recorded.

The latest clean pipe baseline remains 3.24199895847x in the earlier host-copy
comparison. Its raw scope is retained in
`/var/tmp/able-graal-host-array-copy-08ded_1u/qualification-pipe2/review2.json`.
That baseline has five clean JIT windows; the earlier aggregate-copy trial did
not, and neither host-copy prototype was shipped. Current work adds formatting
support and does not alter those workload loops or host bridges.

All 1343 class instances for pipe, buffered-channel and rendezvous-channel
controls match the prior W13 applications after normalizing only the UTF-8
compiler-path constant. Five samples per application verify checksums; these
are unranked smokes. The final compiler and records are named in the structured
validation record. Unchanged classes do not refresh an older timing scope.

The next array-copy proof cannot simply call the existing native bulk helper.
A pinned probe appends ten u8 values into an empty Array through canonical
source push_all. Both Go modes and the JVM report capacity 16. Inspection of
emitArrayPushAll in lower_array.go shows max(4, 2*oldCapacity, total), implying
10 for that native helper. This latter result is an inference from its emitter,
not a measured execution of the helper. Capacity is observable.

Prove the actual specialized loop and resolved getter/push effects rather than
recognizing a stdlib method name. Preserve per-push growth boundaries, original
source count, aliasing/self-append, nil skipping, numeric/error prefixes and
scheduler/cancellation progress. Identical primitive storage can eventually use
bounded bulk copies within those boundaries. Reference/nullable storage and
unproved callables require their ordinary paths. Host arrays still require
copy-in/out; no borrowing rule changes here. Fresh prior JFR already confirms
push is inlined. No optimization or new timing claim is shipped in this increment.

Full v12 conformance and the application-wide <=1.02 target remain incomplete.

Validation record: `v12/docs/graal-nominal-formatting-2026-11-08.json`.
