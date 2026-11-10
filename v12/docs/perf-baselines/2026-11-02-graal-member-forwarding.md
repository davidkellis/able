# Member callback inference and complete higher-order parameter lists

Callback inputs now infer through checked receiver/UFCS, inherent, concrete
static, lexical and interface calls. Plain function fields supply their contracts;
other field kinds preserve priority without contributing shadowed methods.
Owner/method binders, private proofs, native results, nullable arguments and
monomorphic captured closures retain checked behavior. The shared Go parser now
preserves every parameter in fn-prefixed higher-order annotations; grammar and
canonical AST structures are unchanged. General tasks remain virtual threads.

The new runtime-defined member-forwarding workload averages
0.079331x native Go runtime after 50000 excluded JVM warmups.
8 of nine initial windows meet every cohort and upper interval gate.
The complete worker repeat, with 100000 excluded JVM warmups, qualifies at
0.903035x. 9 measured workloads have a qualifying window;
the original worker JIT overlap and the unselected candidate's timeout remain
retained. 49 of 50 selected JVM measured phases are JIT-clean. Normal background
activity remains permitted. All 116 checksum workloads pass; 107 have no
current-compiler timing window. Earlier results keep their original scope.

All 1181 selected JVM roots pass or skip across four complete batches:
2376 passing leaves, 6 skips, maximum leaf 26.73s.
Both full strict Go fixture suites pass (468.615s / 448.414s;
3275 / 3275 pass events). The field correction changes no
reference-component input: 979 package inputs match their passing runs. Parser,
typechecker, all 46 grammar cases and scoped vet pass. Eight built regression
controls, 48 independent count controls and fifteen repeated original JVM
executions pass. All 297 preceding benchmark inputs remain unchanged; three
are added. Closed rebuilds are identical.

Compatibility is 464/486, preserving all 485 preceding fixture sources, oracles
and reviewed statuses. Nine normative reviews are partial, 218 unverified,
none certified complete. An additional Apply-field probe caught a regression
after the initial suite passed; the selected correction restores the parent's
341 result and the full JVM suite is rerun. Both Go modes agree on the new shared
fixture; the original singleton/constructor difference remains recorded.
Wrapped/Apply field input inference, nested/unknown receiver contexts, arbitrary
local flow, retired executable/proof graphs and broad host/concurrency coverage
remain open. Three historical root spec-fingerprint failures remain. The spec and
543 external runtime/stdlib inputs are unchanged. Full v12 and universal warmed
<=1.02 native Go runtime remain unmet.

| Window | JVM / native Go | Paired descriptive 95% interval | JIT review | Gates |
|---|---:|---:|---|---|
| member_forwarding | 0.079331 | 0.077189–0.081478 | normal_host | met |
| forwarded_overloads | 0.081320 | 0.075359–0.087306 | normal_host | met |
| overload_callbacks | 0.910857 | 0.878763–0.943712 | normal_host | met |
| callback_forwarding | 0.093348 | 0.086181–0.100713 | normal_host | met |
| wrapped_await | 0.965674 | 0.927518–1.002997 | normal_host | met |
| dynamic_retired_unions | 0.485024 | 0.448560–0.523529 | normal_host | met |
| dynamic_retired_nominals | 0.563079 | 0.530206–0.597621 | normal_host | met |
| dynamic_helper_results | 0.079777 | 0.078863–0.080694 | normal_host | met |
| fiber_worker_batches | 1.444905 | -0.075117–2.962378 | unqualified | miss |
| fiber_worker_batches (100000 warmups) | 0.903035 | 0.874084–0.932046 | normal_host | met |

Selected compiler SHA-256: 4b17c2b57f9be03e07ace413e3ac1a305fc00117a40bcc8c49d3f55dd305645b.

Every window retains five alternating paired cohorts on CPU 0 and 100 measured
calls per implementation/cohort. Native Go receives 100 excluded warmups. The
first nine windows use 50000 excluded JVM calls and a 200ms carrier hold after
40000, followed by the final 10000 workload warmups. The worker repeat uses
100000 calls, with its hold after 90000. The first worker cohort records VM
ConcurrentHashMap, VirtualThread and ForkJoinPool compilation during sampling;
its 3.631526x ratio and every original sample remain unqualified. All five worker
cohorts were repeated, with no selected or discarded cohorts. All 2765000
selected window payload calls are independently checksummed. JIT queue, nmethod,
trap, invalidation and compilation-span review retains the 2ms clock margin;
all 50 phases contain Graal/JVMCI Program methods.

JVM options remain -Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m. Normal
background activity is permitted by the maintainer and is informational. The
selected benchmark-process limit is 180 seconds after an unselected worker
process exceeded the old 60-second limit. This changes no timed work, samples,
inputs or warmup counts. Its exact position within warmup/sampling cannot be
recovered from unretained partial stdout. The failed process, command, startup
JIT log and artifacts remain retained. Future timeouts preserve partial stdout.
Individual passing test leaves remain below one minute; conformance limits stay
50 seconds. Timings wait for this checkpoint's own checks and checksum runs.

The new program is installed only at runtime. A receiver adds 3 to each i64
argument; a stored closure captures another record and adds 4. Both implementations
reduce the same one-million-call loop. Native Go uses ordinary generic helpers
and closures without inlining barriers. The independent oracle is
n*(n-1)/2+7*n, checked at 0, 1, 2, 17, 1024 and 1000000. Worker controls retain
their separate 25000-step formula and counts 0, 1, 2, 7, 17 and 64. All 116 short
checksum timings are unranked. Five runtime JARs retain native step(long) and
callback call(long) signatures; six Java runtime class images match the parent.
No Java scheduler, channel, IO, await or GC implementation is changed.

The initial candidate passed its full suite, but a separate Apply-valued field
probe exposed a priority regression: the parent executes 341 while that candidate
rejects the unannotated callback. The selected field barrier restores 341 and
passes both static/runtime regression tests plus the complete JVM rerun. Eight
built mutants remove field priority, inherent/static declarations, lexical lookup,
closed/generic interface slots, owner obligations, full function parameter-list
mapping or the non-function field barrier. Every selected positive source runs
its independent output before the mutant is tested. An early control assertion
was too narrow: the field mutant correctly produced an Add diagnostic. Its first
record is retained and the final harness recognizes that valid detection.

The old parser maps a higher-order fn annotation to one input where the grammar
has two. The parser tests check empty, pair, nested and nullable/result lists.
The unchanged grammar passes 46 corpus cases. Both Go reference builds are
identical after the mapping correction. The final Graal-only field correction
changes no fixture/parser/typechecker dependency, verified against 979 inputs.
Both full Go fixture modes, parser and typechecker results therefore keep their
exact passing source scope. The new static fixture's seven independent lines
agree across all three runtimes and execute three additional JVM runs.

Five retained parent-failing member programs execute 229, 233, 239, 241 and 251
in their own source scope, three times each under full JVM verification. The
original corpus sources, expectations and reviewed statuses are unchanged.
Nine compile errors, three historical output mismatches and ten unverified
diagnostics remain. Compatibility counts are not a language-completion percentage.
A new scoped partial review covers callback contexts in §9.4; no section is fully
certified. The unchanged root wrapper retains three historical spec-fingerprint
failures. The exact singleton/constructor and compact-comparison probes are kept
with their limitations instead of becoming new language rejection rules.

Parent-worker JFR diagnostics retain 1041 sample-phase CPU observations and
estimated allocation samples. Native worker, polling, channel and virtual-thread
scheduling stacks identify remaining concurrency costs; these diagnostic timings
are not performance qualifications. Source, raw records, failed probes, mutation
controls, generated artifacts and every qualified/unqualified window are bound
by the adjacent manifest and independent audit.

Design: v12/design/graalvm-member-forwarding.md. Raw checkpoint:
/var/tmp/able-graal-member-forwarding1. Full v12 and universal warmed native Go
parity remain unproven; the 107 other workload windows do not inherit these scores.
