# December 2026 Graal integration history

## December 10–18 through mq5

- Done 2026-12-10: `min % -1` is 0 on every backend (`//` and `/%` still
  raise); diagnostics print types in source spelling; an annotated `Array T`
  without `able.collections.array` gets "no member" like an array literal.
- Done 2026-12-10 (stdlib b5d9dca): sorted collections on one B+tree
  (TreeMap/TreeSet/PersistentSortedMap/PersistentSortedSet, O(log n),
  navigation and range iterators; the old persistent set lost values), math,
  time (Duration/Instant/SystemTime/DateTime), JSON writing, hashing and
  encoding, RE2 regex escapes with linear find_all/replace/split, xoshiro
  Random, channel `for` loops, string/char/number formatting and parsing.
  Cost docs per operation; docs/collections.md holds the sorted table.
- Done 2026-12-10 (able b7fdb82c, stdlib 2acd203): JVM language gaps
  (stack-overflow handling, A1-A4/A13-A15), five JVM/checker fixes, able.net
  (TCP/UDP/HTTP; HTTP faster than Go), files/IO/processes (fs returns
  `IOError | T`). Gate: Graal 674/0 after the f32-literal fix, JVM stdlib 93/93.
- Done 2026-12-10 (able fd546d1d, stdlib c406a38): concurrency utilities
  (atomics, RwLock, Semaphore, WaitGroup, Barrier, Once, timers, task groups)
  on one blocking-wait design in the Go runtime; Go placeholder boundaries per
  §7.6.3 (fixture 07_06_placeholder_call_boundaries). Gate: Graal 678/0/9 skip,
  Go fixtures and parity 691, typechecker 913, JVM stdlib 97/97.
- Done 2026-12-10 (able 2c851eca, stdlib 64e2863): `able test <dir>` loads
  every stdlib test file (a smoke test wiped the registry; 291 of the tests ran
  and the run still exited 0) and fails when a file drops earlier tests;
  generic interface returns upcast in the callee's package (§10.3.4);
  tree-walker type-expression leak. Stdlib 479 ok per Go mode.
- Done 2026-12-10 (able e5eb713a, stdlib 21968ee): JVM host paths: line
  reading ~4x Go (was 14x), directory walk 1.6x, buffered write 1.35x, trim
  2.6x, TCP echo 0.49x Go throughput; interpolation via StringConcatFactory.
- Done 2026-12-16 (able 4408a8ff, stdlib 573bb41): JVM sync/regex/random
  perf, collections API with per-operation costs (docs/collections.md),
  persistent CHAMP map/Vector/queue, iterator-chain fix (10^7 chain ~30 ms,
  was 29-49 s), parser/checker/Go fixes, JVM gaps waves 3-4, Program split
  into part classes past the constant pool. Gate mp9: Graal 735/0, JVM stdlib
  103/103, stdlib 543 per Go mode. Warmed suite unchanged; startup +15 ms
  (larger jars from stdlib growth): drop unused stdlib code per program.
- Done 2026-12-17 (able gate-q1 63d39a14, spec e028edfa): owner decisions of
  2026-12-16 (spawn-block `!` fails the task, fatal stack overflow, left
  shifts discard bits, literal adoption via a single operator impl,
  same-type range bounds, task failure message, as_interface own package);
  Graal prunes unreachable kernel/stdlib code (jars -45%, startup -17%);
  polymorphic recursion, HashMap.remove O(1) on the JVM. Gate mq1: Graal
  749/0, JVM stdlib 103/103. Spec text also covers kernel scope and extern
  array ownership, whose implementations are pending (branches kernel, extarr).
- Done 2026-12-17 (able extarr 051b0291, stdlib b265c64): extern arrays are
  borrowed in and transferred out (§16.2) on all backends; TCP echo 0.46x ->
  0.66x Go, file read about 1.8x faster; unsafe host bodies now copy. Gate
  mq2: Graal 750/0, JVM stdlib 103/103.
- Done 2026-12-18 (able gate-q5 fbd0b8ce): JVM console output is buffered
  with ordered flushes (before stderr writes, stdin reads, child spawns and
  at every exit): 10^6 printed strings 0.86 s -> 10 ms (Go 7.7), ints
  0.82 s -> 22 ms (Go 22); output always UTF-8. Fixture manifests gain
  `output` (stdout and stderr merged in write order). Gate mq5 all green
  (JVM stdlib 108/108). A/B: startup +6 ms (pidigits10 1.038), being fixed.
- Done 2026-12-18 (able gate-q4, stdlib 91bb14f): Error and the standard
  errors live in the kernel and are in scope everywhere; return types are
  inferred across recursive cycles (typechecker and JVM); one shortest
  round-trip float Display rule on all backends (JVM to_string 16% faster);
  regex is leftmost-first everywhere (sets and scanners too) with Unicode
  classes, \p{..}, inline flags and lazy repeats. Gate mq4: Graal 774/0/0,
  stdlib 600 per Go mode, JVM stdlib 107/108 (compile timeout, ccspeed).
  Pinned A/B neutral (nbody 1.008 over 21 runs).
- Done 2026-12-18 (able gate-q3 332c9db8, stdlib b88d8fc): String position
  methods name their unit (_bytes/_chars/_graphemes); iterator chains push
  through each_remaining (array chain 47.7 -> 12.5 ms, Go 8.2); merge sort;
  file read 3.5x faster (at Go's speed), line reading 1.78x and buffered
  write 1.11x Go; JVM placeholder smallest-call rule, lambda recursion
  guard; Go interpreter fixes (base defaults, lazy error messages,
  HashMap remove O(1)); `ablegraal test` dropped-test check. Gate mq3:
  Graal 763/0, stdlib 564 per Go mode, JVM stdlib 103/104 (the other one
  passes but its compile takes ~280 s; see branch ccspeed).

## December 18 — mq6

Pair Able 17ad6ead with able-stdlib 6e5bb57. The kernel supplies the
iteration protocol and the Iterable implementations for Array, Range and
HashMap (§6.12.0). The stdlib re-exports the same declarations so existing
imports keep their identity. Development frontends honor ABLE_STDLIB_ROOT
and report fallback to the pinned release. Test with the matching checkout
to avoid combining two definitions of the protocol.

The original mq6 run passed 780 JVM fixtures, 108 JVM stdlib files and
600 stdlib tests per Go mode. Two independent Go batches hit memory limits.
An isolated rerun also had environment failures, including a missing Go
executable. The full run_all_tests.sh run passed all eight batches in each
mode and parity. Keep the stack-memory mitigation in harnessmem for mq7.

Follow-up 2ec382d8 adds an unbounded generator with two consecutive map
calls. The second call changes the element type. Taking four items checks
lazy consumption and comparing their strings checks both callbacks.
The filtered wrapper passed both Go modes, the parity test passed, and
the JVM fixture sweep passed the updated case. Module environment tests
also passed.

### Benchmark comparison

On asusrog, 21 interleaved runs per side on CPUs 12–15 compared the mq6
jars with the preceding build. Median wall-time ratios were 0.998 for fib,
0.992 for binarytrees, 1.016 for sudoku, 1.003 for word_frequency, 1.004 for
k_nucleotide, 0.992 for pidigits and 0.995 for pidigits10. All seven 95%
intervals included 1. These process timings include startup and cannot
establish the warmed native Go target.

For nbody (25 million steps), the initial ratio was 1.065 [0.932, 1.072].
A 21-pair repeat with the bounded runner's JVM defaults measured 1.019
[1.0002, 1.029]. Treat this separately because the runner limits active
processors and heap. The disassembled advance, energy and main instructions
matched after normalizing constant pool indices, generated symbol hashes
and whitespace.

With JAVA_TOOL_OPTIONS unset as in the original run, another 21 pairs
measured 2.211 s before and 2.206 s after, ratio 0.998 [0.966, 1.035].
The original slowdown did not reproduce under those JVM options. Retain
nbody in the next comparison because this interval still permits a small
regression.

## December 18 — mq7 JVM integration

Able gate-q7 pairs with able-stdlib 6e5bb57. Commit 83170cd2 combined
ccspeed2, jvmgaps7, perf4b and the existing harnessmem test change.
The JVM compiler reuses receiver inference, skips completed implementation
passes and emits struct classes in a stable order. Recursive methods and
local functions now infer return types, shorthand methods bind self, and
prebuilt arrays retain aliasing through polymorphic recursion. Console
output formats floats directly into the byte buffer.

Follow-ups through 65d9c587 cover unresolved type names and union lookup.
An unresolved annotation such as `x: Duration := 1` now suggests checking
imports. Factory inference identifies this failure by its Go error type.
Interface lookup previously scanned all primitive carriers and sorted
matching union targets every time. It now indexes only union carriers in
class order and checks their methods at lookup time. New specializations
therefore remain visible, and each compilation starts with an empty index.

### JVM checks

- 790/790 shared exec fixtures passed with zero skips. The targeted
  interface, dictionary and dynamic value group passed all 76 root tests.
  The focused union tests also passed, including late method registration,
  ordering and compilation reset.
- The console formatter matched the reference on 26,912 f32/f64 cases.
  Six representative fixtures passed with both compiler memo verification
  modes enabled before the union index change.
- Eight canonical stdlib files ran 76 registered tests covering floats,
  formatting, arrays, lazy sequences, maps and iteration. All passed.
  Some other smoke files define main and register no framework tests.
  A successful `able test` exit alone provides no coverage for those files.
  With ABLEGRAAL set to the absolute compiler path and ABLE_STDLIB_ROOT
  pointing at the checkout, run the standalone programs from
  v12/interpreters/go under the bounded runner with
  `ABLE_GRAAL_STDLIB_SMOKE=1 go test -count=1 ./pkg/graal -run '^TestGraalStdlibSmokePrograms$'`.
  All 25 standalone programs passed. Each compiles in isolation with `-with-tests` and runs under
  `java -Xverify:all`.

### Compiler profile

On the local host, CPU profiles of `ablegraal test` on the isolated
iteration_more file showed 0.69 s before and 0.03 s after in
implementationLayoutsWithCarrier. Total sampled CPU was 19.60 s before
and 18.80 s after. Both runs passed the same 16 cases with identical
output. These are single profiles. The larger remaining cost is
adaptOpenInterface (5.27 s inclusive after the change). Profile repeated
interface implementation selection and preserve captured dictionaries
and late materialization when testing further changes.

### Application comparison

On asusrog, the mq6 and mq7 jars ran in randomized order for 21 pairs per
workload on CPUs 12–15, using the same 3 GiB cgroup limit and GraalVM CE.
Every invocation matched stdout. All seven mq7 jars built at 83170cd2
were byte-identical when rebuilt after the diagnostics and union index
changes. Ratios below compare median process wall times, including JVM
startup. The warmed native Go comparison remains open.

| Workload | mq7 / mq6 | Bootstrap 95% interval |
| --- | ---: | ---: |
| fib | 1.031 | 0.969–1.045 |
| binarytrees | 1.014 | 0.991–1.030 |
| sudoku | 1.047 | 1.004–1.065 |
| nbody | 0.939 | 0.929–1.059 |
| word_frequency | 1.003 | 0.988–1.029 |
| k_nucleotide | 0.998 | 0.975–1.024 |
| pidigits | 0.993 | 0.972–1.013 |
| pidigits10 | 0.981 | 0.964–0.990 |

The sudoku solver, validation, board search, parsing, formatting and main
methods had identical disassemblies after normalizing constant-pool
indices, generated symbol hashes and whitespace.
A second 21-pair run measured 9.135 s for mq6 and 9.221 s for mq7,
ratio 1.009 [0.952, 1.042]. The first run's 4.7% slowdown did not
reproduce at that magnitude. Keep sudoku under observation. Both point
estimates favor mq6, and the repeat still permits a small regression.

### Completed mq7 verification

Gate-q7 at 62218483 with able-stdlib 6e5bb57 passed all 1,838 JVM
unit tests in 23 fresh processes. The passing test names exactly matched
the test binary's inventory after excluding the two opt-in suites. Those
suites passed separately (790 exec fixtures and 25 standalone programs).
The other 83 canonical stdlib files ran 600 registered tests on the JVM,
all passing. Check the actual test count per file. Framework discovery
alone misses the 25 standalone programs.

### JVM interface lookup after mq7

The profile of iteration_more attributed much of the cost of open
interface adaptation to checking dictionaries for unrelated interfaces.
Commit 08390586 checks the interface and its bases first. It skips the
inheritance walk for a class without bases. The visibility, captured
evidence and specificity rules are unchanged.

A receiver search used to probe all implementations again for each
requested interface. In 63f8e5ce the final stable pass records whether
any otherwise matching implementation still needed arguments from an
expected interface. If none did, that receiver search also covers
specific interface requests until new evidence appears. A search for one
specific interface cannot establish coverage of other interfaces.
For example, `impl<T> Echo T for Relay` needs the caller's T. A Relay
can supply both Echo i32 and Echo String. The new tests exercise both
views, reuse the first view and check invalidation after new evidence.

On asusrog, each comparison used three interleaved profiles per build
of `ablegraal test` on the isolated canonical iteration_more file. All
sixteen cases produced identical output in every run. Times below are
median sampled CPU seconds in the compiler process. JVM execution and
steady-state application speed are separate measurements.

| Comparison | Compiler CPU | Within adaptOpenInterface |
| --- | ---: | ---: |
| mq7 baseline | 21.05 | 6.13 |
| Check interface before visibility | 19.73 | 5.29 |
| Same build, second comparison | 19.63 | 5.25 |
| Also reuse complete receiver searches | 15.61 | 1.58 |

The first change passed 790 JVM fixtures. Both changes together passed
281 focused JVM unit tests. The receiver coverage tests also passed
with ABLE_GRAAL_IMPL_MEMO set to verify and off. In verification mode
the compiler repeats a search it would otherwise skip and checks for
new evidence or an error.

The combined build passed 790/790 JVM fixtures, 600 registered tests in
83 canonical stdlib files and all 25 standalone programs. All 83 test
outputs matched the baseline byte for byte. The seven application jars
(fib, binarytrees, nbody, sudoku, word_frequency, k_nucleotide, pidigits)
also matched byte for byte. The measured gain concerns compiler work.
The complete unit inventory above was run on mq7 before the optimization.

## December 19 — JVM HashMap cursors

Pair graal-hash-cursors with able-stdlib 4f98386. The maintainer chose
the perf3 public cursor API and iteration behavior provisionally. See
§6.12.0 and fixtures 14_73 and 14_74. An iterator records the next
insertion sequence at creation. It visits earlier entries in insertion
order, skips deletions, sees updates at the time of each visit and
ignores additions including reinserts. Slot numbers are hints across
mutations. Save the last sequence before yielding to user code so
compaction can move entries without losing the cursor position.

The kernel already owns HashMap's Iterable implementation as of mq6.
Its entry iterator lives there. The stdlib implements keys and values
with the same five public methods, and HashSet delegates to keys.
The JVM storage uses the perf3 flat index for word keys. The internal
index uses a reversible representation for these keys, while the
kernel's primitive Hash encoding and custom dictionaries stay intact.

This integration excludes the package-name checks in 2807ec99.
Iteration uses the ordinary Iterator protocol, including close and
early exits. The earlier 2.7 ms result for a million entries depended
on the special loop lowering. Profile allocations in the general
iterator path before attempting to reproduce that result.

Focused GraalVM checks passed on the paired branches. These covered
15 hash unit tests (including runtime-defined code and invalid slots),
46 executable fixtures, 17 registered stdlib tests and the two standalone
hash smoke programs. Use the bounded runner with `env -u JAVA_TOOL_OPTIONS`
for tests that compare JVM stderr or combined output exactly. The JVM
prints that variable's value on startup when set.

Both collection benchmarks matched native Go checksums at 50,000 keys.
A local diagnostic run of `hash_map_iter` with one million entries used
GraalVM CE, a 384 MiB heap and two active processors. The first entry
loop took 58.94 ms. Medians across rounds 5–9 were 13.73 ms for entries,
11.64 ms for keys, 2.10 ms for `each` and 11.59 ms for set members.
These are in-process timings from one launch, excluding compilation
and startup. Run paired trials on asusrog for performance acceptance.
