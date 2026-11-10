# Retained named-union storage

Replacing a dynamic union declaration changes the namespace binding (§6.10).
It must preserve values already stored in globals and the alternatives declared
for those values (§4.6). A fresh function must see the original payload, tags,
generic arguments and shared locations. Reusing the replacement declaration can
misread an old tag or reject an otherwise valid payload.

The shared nominal archive now includes named unions. Its existing version-3
`N` records have optional union, layout-name and ordered-variant fields. Older
struct records keep their previous meaning; the version-2 envelope is still
readable. Anonymous unions retain their existing inline representation.
Declaration prefixes now cover unions as well as structs, including source
declarations that appear only in function signatures. Each dynamic generation
gets a distinct carrier name. Logical identity still includes the original
declaration and all semantic type arguments.

Only graphs reachable from live globals are archived. Traversal reserves each
identity before descending into arguments, alternatives or fields. Restoring
the graph reserves an old union layout before following recursive references,
then publishes the complete alternative list together. Incremental publication
is incorrect: a recursive struct field can capture a prefix containing only
`nil`, even when the canonical layout eventually contains both `nil` and Node.
The original unannotated recursive program and a direct metadata roundtrip
test expose that failure. Adding type annotations did not resolve it; that
unsuccessful investigation is retained with the raw records.

Restored storage uses the ordinary union/nominal emitters, codecs and complete
dependency/class-image checks. Producer tag order is preserved. Corrupt kind,
origin, arity, duplicate-alternative and forbidden-alternative metadata is
rejected; failed restoration removes its reserved union. Current executable
method templates are not attached to a retired storage declaration. Dedicated
simple and generic probes reject unavailable old methods while existing old
functions continue returning their original result. They do not silently call
a replacement method. Retired executable/proof graphs remain unfinished.

The JVM tests include reversed tags, multiple generic instances, recursive
struct/union graphs, Array and Future aliases, optional/result and callable
payloads, failed initialization, and a source-backed factory with no globals.
The shared exec fixture covers the common tag, nested-alias and recursive
cases, with 17 independently specified output lines. Both Go modes also run
all six original, wider programs. Their generic writes, callback return checks
and failed-definition publication retain existing generation differences.
Those failures are preserved; the common fixture does not claim cross-runtime
agreement for the wider cases.

The new performance workload replaces a union before compiling a function
which matches its original global value and reduces over a shared counter
payload. Native Go uses a closed tagged record and ordinary pointer access,
selecting the alternative before the loop, as Able does. The checksum is
independently calculated as `n*(n-1)/2+7*n`. Compilation, installation and JIT
warmup are outside the steady samples. Six input counts include zero and one
million. No workload or nominal container name selects a lowering rule.

The timestamp harness and recursive JIT review are inherited unchanged.
Normal background activity is allowed by the maintainer. Checksums, paired
cohorts, phase review and retained misses remain required. Short checksum
smokes do not qualify performance. Concurrency remains on virtual threads;
the scheduler, polling budget, blocking-IO and Java declaration classes are
unchanged. Neither this storage extension nor a fast sample establishes full
v12 coverage or universal native Go parity.

Frozen sources, builds, original failed probes and raw validation live under
`/var/tmp/able-graal-retired-unions1`. Final results belong in
`../docs/perf-baselines/2026-11-02-graal-retired-unions.md`.

The initial full census hit two 20-second compilation limits while the full
validation jobs were active. Retain those raw failures and recheck only the
same immutable inputs with an explicit bound below one minute. The reviewed
compatibility report identifies these rechecks separately; it must not turn
failed timing windows into successes or hide a substantive compile diagnostic.
