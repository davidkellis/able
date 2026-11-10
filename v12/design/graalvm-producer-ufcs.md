# Producer-private UFCS on GraalVM

Status: integrated scoped increment, 2026-11-07. Full v12 conformance and the
application-wide warmed elapsed-time limit of 1.02x equivalent handwritten
native Go remain open. The new narrow UFCS workload qualifies independently;
it does not refresh the older application scorecard.

## Implemented behavior

Imported interface defaults can now call their original explicitly typed,
nongeneric primitive helpers using receiver syntax, bind those helpers and
create prefix partials. The compiler uses its existing lexical callable pool
and producer-owned native function-value linkage; it no longer rejects this
already restored binding merely because receiver syntax was used. No producer
body or initializer is copied or replayed. Consumer bindings cannot replace
the original private helper.

Receiver evaluation precedes callee capture and left-to-right argument
evaluation. A helper replacement during argument evaluation affects the next
lookup, rather than the callable already selected for this call. Bound and
partial values retain their selected targets across later replacement. A
legally returned private function value remains callable in the consumer;
direct access to the private package name remains blocked. Safe nil receivers
skip arguments. General spawned helpers retain independent virtual-thread
tasks, verified by a single-carrier unbuffered-channel control.

The Go reference implementations needed two shared corrections. The method
pool no longer rejects a private function obtained from a visible lexical
binding: imports enforce name visibility, and explicitly passed function values
are capabilities. Inherent and namespace privacy checks retain their own
rules. Bytecode preparation now captures applicable lexical free-function
targets before argument effects, matching the tree-walker and Graal. Type
definitions and namespaces keep qualified lookup rather than entering instance
UFCS preparation. A full fixture replay exposed that distinction; focused
interface/struct controls protect it.

These changes follow existing call preparation, scope and visibility contracts
(§§7.4, 9.4, 12.2.2, 13.5). They do not add AST nodes, change method priorities,
introduce named-container lowering, or select a broader propagation/void policy.

## Validation

Scoped vet and builds pass. All **101 selected JVM roots** pass, with 101
subtest passes, no skips and maximum root time 18.39s. All **57 selected Go
unit roots under each mode argument** pass (114 root executions, 94 subtest
passes, no skips; maximum root time 0.70s). Ten actual-checkout JVM smoke
roots also pass, including source-checking modes and all new UFCS roots.

All **536 strict shared execution/parity fixtures pass in both Go modes**,
verified by exact per-harness fixture-name census in 24 fresh batches
(2,144 fixture pass events). The fresh single-run JVM compatibility audit is
**517/536**, with nine compile cases and ten default-diagnostic cases
separate. Every preceding 531 fixture source, oracle and status is preserved;
all five added fixtures since that comprehensive checkpoint pass. Ten exact
strict diagnostic checks also pass. The parent corpus used two executions
per fixture; this current compatibility audit used one, and is not a full
normative spec review. Some remaining compile cases exercise invalid
interface overloads/bare returns or Go-only host bodies; do not weaken the
v12 rules to make those accepted.

The repository wrapper retains exactly the same three inherited
`BytecodeNativeHotTierBudgetTests` failures and spec fingerprint pairs.
Existing checked evidence was not rewritten to make that wrapper pass.

The new fixtures are 13_52 (original helpers, captures, lexical shadows and
private function capabilities), 13_53 (callee/receiver/argument order), and 13_54
(independent tasks with the goroutine fixture executor). Exact fixture-name
censuses guard against empty discovery. An initial isolated full Go fixture
attempt lacked canonical stdlib package manifests; its unknown-package failures
are retained as setup failures. Accepted complete fixture runs use the actual
checkout and unchanged canonical stdlib. Source-view Go builds disable VCS
stamping because their repository marker is solely for fixture discovery.

Earlier compiler2 timing and regression data are unselected after the full
Go fixture harness caught the qualified-call regression. Their source and raw
records remain preserved. A separate test draft assumed eager private dynimport
rejection; the final control also invokes the attempted import, covering the
Graal runtime's deferred lookup while preserving returned/raised distinctions.

The tree-walker has a separately reproduced, pre-existing struct-qualified
collision: with a same-named generic free function, `Factory.label()` can call
the free function instead of the static method. The sealed parent reference
prints `free` in tree-walker mode and `static` in bytecode mode. This increment
keeps bytecode's static behavior correct; it does not resolve that older
tree-walker issue. Both modes pass the complete shared fixture census.

## Performance

The workload defines a producer and consumer at runtime. An imported default
calls a private helper through UFCS on each loop iteration and updates a nominal
counter. The direct handwritten Go reference uses the same arithmetic and a
concrete counter method, compiled by native `go build`. It is not Able-to-Go
output. Every one-million-iteration call checks 500000500000000000.

Selected compiler3 SHA-256:
`b616797d0ed6f0ec8efccbeaac7bb2f1f9f9c044d61216c7b77e980dce4d453a`.
Five cohorts use 40,000 excluded JVM warmups, 100 excluded native-Go warmups
and 1,000 measured calls per implementation/cohort. Mean elapsed times are
449,185 ns for Graal and 629,147 ns for Go: **0.713958712x native Go**.
The paired descriptive 95% interval is **0.629640304–0.799719406**; the maximum
cohort ratio is 0.835266082. All five timed JIT windows are clean and have an
active compiled guest workload. All 200,500 warmup and 10,000 measured checksums
pass. Every cohort and the upper interval meet 1.02.

Normal background host activity is allowed and all cohorts are retained.
Process launch, definition and recorded initial warmup are separate from timed
execution. This result proves one narrow row on the identified compiler, not
full language or application acceptance. Earlier rendezvous/pipe misses remain
work; this increment changes no channel, IO, array or host ABI implementation.

## Evidence and remaining work

Workspace: `/var/tmp/able-graal-producer-ufcs-f8tvzzya`.
Source4 binds **5,989 inputs**, including the unchanged canonical stdlib
package manifests; 15 repository paths changed or were added. Selected
source/compiler identities, all raw tests, JIT XML and sample streams are
retained in the validation artifact. Frozen predecessors and canonical
stdlib are unchanged. All accepted build/test/timing jobs use the original
shared runner with 3 GiB maximum memory, zero swap and an 8 GiB host reserve.
No OOM occurred; observed peak is **1.160 GiB**. Owned rebuildable
Go-cache cleanup reclaimed **0.843 GiB allocated**. Generated artifacts
and raw evidence remain retained; further work must use a fresh workspace.

Complete helper signatures beyond the fixed primitive subset, including
aliases, unions, nominal arguments/results, inferred/generic/overloaded helpers,
and their UFCS contexts. Complete unloaded sources, static dependency graphs,
mixed retained generations, type/binding-kind changes and foreign owner graphs.
Finish normative coverage review and qualify representative concurrent/IO
applications against native Go. Compatibility counts do not establish complete
spec coverage, and some legacy fixtures require behavior or host targets outside
the current normative JVM contract.

General coercion into unions containing void, inferred/top-level propagation,
and user Error implementations for nil/void remain explicit design questions.
Existing successful void completions, indexed assigned-value results,
returned-versus-raised failures, eval results and Future/host boundaries retain
their contracts. Canonical stdlib and frozen/archived workspaces are unchanged.
