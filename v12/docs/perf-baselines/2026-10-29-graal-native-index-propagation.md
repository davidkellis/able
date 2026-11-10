# Native indexed propagation checkpoint — 2026-10-29

Explicit native `items[key]!` now returns its bounds Error from compatible
callables. Heap/scalar/affine/packed reads retain unboxed success values,
operand exceptions and ensure cleanup. Bytecode nested expression VMs preserve
the lexical callable return type without mutating cached programs. A shared
fixture covers rescue, match, ensure, or-else and breakpoint boundaries.

The selected compiler is `99119ec63dfa125b860d3d963df17da8b48ea40ac7e40a96efc7b8e35e1c28e4`;
the reference CLI is `39625b9a9c4a1bf94eabfae594a5b7690b2ed54b526f6bd41c929808f7c22319`.
Both have independent matching builds. The source manifest and independent
append-only audit accompany this record.

JVM short, both strict Go interpreter packages, checker/vet, the shared checked
CLI and all 1,093 Unicode cases pass. Current/older-library compatibility is
376/416 and 363/416. All 415 preceding inputs, expected outputs and passes are
preserved. Twenty new cancellation runs per library retain that fixture as a
failure; the raw single canonical pass remains visible.

The broader Go package run is not green. It retains missing AOT iterator
wrappers, semantic-runtime/ledger/stdlib assumptions and two 600-second package
timeouts. All 881 older-backend source files are unchanged; four representative
failure categories reproduce on the freshly closed preceding snapshot. The
root wrapper retains its ledger failure.

All 59 preceding main and 325 captured runtime-generated JARs reproduce
byte-identical entry payloads; ZIP order/whole-file equality is not claimed.
Their verified 53/59 timing result is retained. The new indexed-result workload
measures 0.564168x Go (0.778160 ms Able / 1.379305 ms Go) in a fresh quiet
five-cohort window, with all five cohort ratios below 1.02. It includes both
successes and returned out-of-bounds Errors; Go uses equivalent slice indexing
and a value/error pair. The prior compiler cannot execute the error case.

Every implementation/cohort excludes 1,000 recorded warmup calls and retains
100 timed samples. JVM flags remain `-Xbatch -XX:ActiveProcessorCount=1
-Xms128m -Xmx512m`, pinned to CPU 0. The combined retained/supplemental scope is
54/60 with six misses and zero invalid checksums: 600,000 warmup and 109,000
sample checksums. This is not a fresh combined 60-row timing window. All 131
preceding frontier inputs and controls are retained; three new inputs add the
adapter and matched Able/Go sources.

The six retained misses are float arithmetic 1.054868x, spawn handoff 1.190605x,
recursive quicksort 1.227861x, mixed-scalar dynamic context 1.301828x,
source-backed dynamic context 1.264954x and canonical Ratio 1.028636x.

The input-guard float experiment remains unselected. Its numeric checks passed,
but the retained diagnostic was about 1.83x the preceding compiler. Controller
postprocessing failed on a cold install record without a checksum; independent
correction verified every timing checksum without rerunning. Its quiet audit
was not persisted, so it is not accepted timing evidence.

Full v12 and the universal 1.02 limit remain unmet. Next: inspectable direct
native array reads/writes and compound getter-error short-circuiting; continue
normative review of legacy fixtures and dynamic/nominal/async ABI gaps.
See [design](../../design/graalvm-native-index-propagation.md).
