# Channel constructors retain outcome contexts

Date: 2026-11-04
Status: covered constructor contexts implemented; full v12 and warmed 1.02x open

Canonical `Channel.new` now takes its element contract from a unique channel
alternative in the expected type. This covers nullable/result types, transparent
aliases, explicit unions, function arguments and returns, fields, globals and
runtime-defined packages. An unannotated local returned under a known function
contract also retains that evidence.

```able
import able.kernel.{Channel}
type Pipe = ?Channel i32
fn create() -> Pipe { Channel.new(1) }
```

The preceding selected compiler rejects this constructor without a later send
from which to infer the element. The checker and both Go runtimes accept the
isolated nullable source. The new shared fixture checks argument, return,
global, field and result contexts, printing 7,9,11,13,17.

## Translation and boundaries

The existing kernel constructor boundary projects unique channel evidence through
outcome/union layouts. It preserves invariant element contracts and dictionary
evidence. Multiple channel element alternatives remain ambiguous; open non-Error
interface alternatives do not supply unique evidence. Aliases use their ordinary
resolved layouts. Ordinary user structs named Channel keep nominal translation.
No new non-primitive type-name lowering, carrier, AST, kernel declaration or
scheduler rule is introduced.

Finite nested generic unions can share a carrier class while their alternatives
differ. The traversal guards cycles by each value's alternative storage rather
than the shared class. This avoids rejecting `Maybe(Maybe(Channel i32))` and
keeps actual cyclic/ambiguous contexts rejected. Constructor type queries and
emission use the same projection. Speculative overload hints are not cached as
selected constructor evidence; an argument's capacity expression runs once.

Future is a handle boundary, not an outcome. `Future(Channel i32)` does not infer
a constructor context, while `Channel(Future i32)` retains the pending payload
until the original task completes. Existing virtual-thread scheduling and
parking behavior remain in place. This change does not establish shared-task
handoff performance.

Fifteen positive cases cover these contexts, including import aliases, returned
locals, nested blocks/unions, overload isolation and pending Future payloads.
Five negative sources preserve ambiguity, capacity/payload type checking,
channel invariance and absence of implicit Future lifting. A dynamic package
case checks actual `!void` completion and returns 41. The shared fixture is
exercised by both strict Go runtime harnesses.

An initial negative test incorrectly expected a typed declaration's checked
conversion failure to reject compilation. That path returns an Error. The final
negative uses an ordinary function argument to verify channel invariance; the
initial failed expectation remains in the diagnostic record. Do not broaden
assignment-conversion policy when testing constructor inference.

## Validation findings

The new fixture exposes a separate native Go AOT gap: result-context static
constructor specialization leaves `Channel.new` returning an unspecialized
`*Channel` when the caller needs `Channel i32 | Error`. Its strict fallback
refusal is retained; the fixture is not skipped. Private diagnostic copies
identify `compileResolvedMethodCall`, independently of the JVM implementation.
The Go AOT production sources remain unchanged. A future correction must use
shared nominal generic/result inference, with ambiguity and user-type controls.

The original Graal full run and a separate rerun hit the retained-eval test's
30-second deadline. Current/preceding compilers emit identical jar entries and
both finish with the complete expected output in about 35 seconds. Thread dumps
show dynamic compiler subprocess waits. Only this test receives a 50-second
execution budget; the shared default remains 30 seconds. Original outcomes and
diagnostics remain recorded. This is a test-budget correction, not a runtime
speed improvement or a warmup exemption.

Final validation, measurement, cleanup and handoff details are recorded in
[the validation record](../docs/graal-channel-constructor-contexts-2026-11-04.json)
and [the measurement record](../docs/perf-baselines/2026-11-04-graal-channel-constructor-contexts.md).

## Final checkpoint and next work

Compiler `78aebddfe52aa53847790768c037149e0b2c40041c2a3d8f521bfb6996f44c11`.

Full JVM coverage is 1307 roots / 3022 terminal passes and two skips after
the focused test-budget correction; the original full run retains its one
deadline failure. Final focus passes five roots, with a 42.16s maximum
terminal case. Both strict Go modes pass 3252 terminal cases each, three skips;
maxima 47.45/49.67s. Frontend/driver/dynamic-package
coverage passes 835, including 473 checker cases, one skip. Scoped vet passes.
All recorded terminal cases remain below one minute; ancestor prefixes are
excluded from terminal counts.

Corpus 487/506 preserves all 505 preceding sources/oracles/statuses. Nine compile
errors and ten diagnostic cases remain. The 227-section normative review stays
open. All 130 checksum rows pass, preserving 344 prior inputs and adding three.
All 5588 live/frozen inputs match; 11 changed/new inputs include two test-only
budget changes. Cold and final-source rebuilt binaries match the measured compiler.
Java runtime/scheduler/profile, Go runtime/checker/AOT, parser, AST, spec, canonical
and archived stdlib, and frozen v10/v11 sources remain unchanged.

The wrapper stops before Go tests on three historical bytecode-evidence spec
fingerprint failures; fingerprints were not rebased. Both strict Go suites run
separately. The new native Go AOT fixture still fails its strict fallback gate
on result-context generic constructor inference. No fixture skip or nominal
special case hides that failure. The full native audit and its four historical
failures were not rerun.

6/9 fresh timing windows qualify. Unqualified: index_assignments, dynamic_result_propagation, dynamic_field_writes.
The private channel mean is 0.037348x native Go;
this does not establish shared-task handoff speed or a compiler optimization gain.

Complete fully open spawned targets and remaining generic/placeholder/callback
contexts, dynamic generic exports, late slots, operator/union/declaration inference,
legacy Array.get/String/Future member collisions, repeated-eval reuse and all
227 normative reviews. Correct the exposed native AOT result-context constructor
gap through general nominal machinery. Profile indexed/propagation transport and
obtain a JIT-clean field-write window and qualify shared-task, concurrent, IO
and host applications. Preserve assignment
results/conversions, actual void versus nil, Error payload/identity, caller-prepared
spawn and Future handle/value/cancellation distinctions. General void-union
coercion, inferred/top-level propagation, nil/void implementing Error and qualified
dynamic package headers remain explicit design questions.

Removed only this checkpoint's inactive private rebuildable files:
2.41GiB apparent,
2.47GiB allocated. Cleanup retains hashed
inventories, compiler/source snapshots, testmains, diagnostics and measurements.
Large duplicate stdout is gzip-archived losslessly; primary.json payloads remain
uncompressed. Also removed 0.48GiB of this
run's passed short-check build artifacts, preserving their source inputs and
hashed cleanup inventory. Earlier checkpoints stay sealed. Resume with fresh scratch.
