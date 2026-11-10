# Open field writes and completion-value conversion

Checkpoint: 2026-11-04. Full v12 conformance and universal warmed performance
remain unestablished. This follows
[dynamic package routing](graalvm-dynamic-package-routing.md).

## Native mutation across an open boundary

An unannotated dynamic global initialized by a retained function could be read
but not mutated through a field. The scan required a statically known struct,
even though its value retained the original nominal object. Field targets now
use the same explicit semantic boundary as open field reads. Static field
access keeps its existing typed path.

Every nominal class generates a checked `$assignField` method. It resolves the
field name or positional index, applies the field's conversion, performs a
native store, and encodes the converted assigned value. Generic/private nominal
layouts use their producer's type and dictionary context. There is no reflection,
interpreter callback, container-name special case or guessed receiver type.

The caller evaluates the raw RHS before the receiver, once each. Unsuffixed
integer constants retain contextual adoption; stored and explicitly suffixed
integers retain their widths and cannot acquire implicit narrowing. A Future
RHS is kept raw until the actual field contract can distinguish storing a handle
from observing its value. Compound writes reuse the resolver's captured address
and RHS. A non-returning RHS terminates before receiver evaluation and does not
create a spurious rescue result.

Initial setter generation broke reuse of unchanged nominal classes because
their checked projection helpers were absent from the dependency proof graph.
The compiler now inventories the projection classes it actually generates.
Sharing still requires matching logical nominal identity, identical class
images, and the complete verified dependency graph. References to `Program`
still reject reuse. No class-loader prefix is trusted in place of those checks.
Packing the setter result stays inside its nominal owner.

Regression tests exercise conversions and failure-before-store, float rounding,
false/nil/Error values, returned assignment values, positional and generic
fields, private retained helpers, callable fields, evaluation order, and Future
value/handle distinctions. Hot readers/writers also encounter replacement nominal
layouts while an old alias remains live. Dynamic code can mutate an object
created by statically compiled code.

## Preserve Error in an open completion value

A new `!void` field test exposed a second issue in the pre-existing conversion
path. An open Error could be implicitly discarded to void before packing a
successful Result. The same issue affected function returns through `!void` and
an alias. The old compiler's shared probe prints `false, false, true` for failure
recognition through shorthand, alias and explicit union returns.

Where that discard conversion was already admitted, conversion into the resolved
two-alternative `Error | void` contract now preserves an actual Error first.
It preserves its native object and payload. Other existing conversion paths
and non-Error acceptance remain unchanged. The explicit union's checked
projection remains checked. This does not settle general coercion into unions
containing void, nor inferred/top-level propagation or user Error implementations
for nil/void. Propagation, truthiness and the `or`/`rescue` distinction are unchanged.

The shared fixture verifies failure in all three spellings, then redefines the
producer to return actual void and verifies success in each. Both Go fixture
harnesses run it in tree-walker and explicit bytecode modes. A separate field
test retains an Error in `!void`, mutates its original alias, reads the updated
payload through the field, then replaces the field with actual void.

## Performance and validation scope

The new workload initializes an unannotated global from a private retained
producer in one compilation and mutates its nominal field in another. Its native
Go oracle resets and increments an aliased struct field over the same iteration
count. Expected output is independently computed from that count. Compilation,
installation and warmup are excluded from the warmed comparison and retained.
The two preceding performance misses selected for remeasurement are unchanged
result propagation and wrapped await. Every window, JIT event and miss remains
visible; only measurements on the final compiler can qualify that compiler.

Final counts, identities, source closure and measurements are recorded in the
[checkpoint JSON](../docs/graal-open-field-writes-2026-11-04.json) and
[dated measurement record](../docs/perf-baselines/2026-11-04-graal-open-field-writes.md).
Raw workspace: `/var/tmp/able-graal-retained-values-vp6s1cio`.
Earlier sealed workspaces remain untouched. Use fresh caches for subsequent work.

## Remaining work

Direct `.status()` on an open Future-valued field still observes the task and
can block. The retained failing draft demonstrates it; explicitly projecting to
`Future T` before `.status()` works and proves the setter preserves the handle.
Complete native method selection for open Future receivers without eager
observation or guessing their result types.

Checked projection failures currently raise, including incompatible dynamic field
writes. Reconcile this existing failure channel with §5.3's returned assignment
mismatch wording while preserving exceptions raised by the RHS, a receiver, or
implicit Future observation. These preservation tests do not establish the full
assignment-failure contract.

Qualified dynamic package headers remain undecided under §6.10 versus §13.2.
Generic exports, repeated-eval compilation reuse, remaining value/receiver flow,
complete diagnostic and normative review, representative application performance,
and broader channel/IO/native-host concurrency remain open. General tasks retain
their virtual-thread implementation; the new counter workload does not qualify
concurrent application performance.
