# Declaration identity and shared foreign nominal representations

This checkpoint continues the foreign-interface bridge work. It fixes entry
versus imported declaration identities, enables matching nominal arguments and
results, and executes separately published dictionaries. Full v12 conformance
and the warmed 1.02 native-Go performance goal remain incomplete.

## Identity

JVM class names identify storage inside an artifact. They are insufficient as
Able declaration identities: the entry module and an imported copy can have
different generated prefixes, and unrelated declarations can share a spelling.
Foreign identities now encode each declaration's source provenance, name and
fully bound logical arguments with framed SHA-256 inputs. Named unions retain
their declaration provenance; function shapes and anonymous unions use their
logical component identities. This does not establish identity between arbitrary
independently relocated package installations or dynamic declaration generations.

Object-safe slots carry their logical signatures separately from their JVM
descriptors. A `Self` result also records its logical interface identity, allowing
the consumer to find the producer's matching slot when the physical return class
differs. It then uses the existing captured-view rewrapping rule. Integer widths,
signedness, nominal arguments and independent declarations remain significant.

## Shared representation

Version 4 of `META-INF/able-jvm-interface-proofs` adds `C` records containing a
generated class's logical identity and complete class-image digest. The dynamic
loader delegates a nominal class to the parent only when both archives agree on
that identity and image, and their entire generated dependency closure is safe
to share. It inspects class references and descriptors, including abstract-method
descriptors that have no `CONSTANT_Class` entry. A class depending on an artifact's
`Program` implementation cannot be shared this way. An erased shape associated
with several logical identities is not sufficient evidence for sharing.

The runtime ABI inventory includes the complete compiled Java runtime helper
set. Kernel sharing still requires its ABI checks. Nominal reuse has its separate
declaration, image and closure checks; it does not make all user classes global.

Matching arguments and results therefore use the same JVM object and storage.
This also permits matching nominal leaves inside optional and error results.
The cold slot linker checks both exact method types and nested nominal classes;
sharing an outer outcome helper alone is insufficient. A record with a different
private Error role remains rejected. Distinct representations, including values
whose classes are unavailable in the parent or whose generated names differ,
still need general conversion. No named container receives a special rule.

## Kernel arrays across dynamic packages

On 2026-12-01, a call from one dynamic package to another reproduced
`ClassCastException` for `Array i64`. Both artifacts emitted the same kernel
class, but neither could reuse it from an application that had no such array.
The typed argument decoder could verify the Able type before finding that the
JVM classes belonged to separate loaders.

The compiler records the images of Array classes whose element types have
kernel-owned identities. The loader checks the class digest and reuses it
only when every generated dependency resolves to a shared runtime class or
a verified kernel array. If the application already supplies the same array
class, the dynamic artifact uses that class. Otherwise, a weakly cached
loader owns the generated class and its verified dependencies, independent of
either package's loader. A nominal dependency proof checks the actual Class
identity when it encounters a shared array. Compatible calls pass the same
mutable array object in both directions, including after redefinition.

### Anonymous unions

On 2026-12-04 a review reproduced the same `ClassCastException` for
`Array (i64 | String)` passed from a consumer to a producer defined after it.
The inventory excluded union elements, so each loader defined its own
`Array_Ui_i64_or_String`. The exception escaped `rescue case e: Error`.

An anonymous union (an inline union or an inferred carrier) has no declaration
identity: its class name and tag order follow from its members. When every
member is kernel-owned (primitives, `String`, `nil`, `void`, host handles,
and Arrays, options, results and anonymous unions of those), the carrier is
kernel-owned too. The inventory, still named `META-INF/able-jvm-kernel-arrays`,
now lists such carriers beside the Array classes. The JVM applies the same
image and dependency checks to both, so an Array of a union shares only after
the union carrier is verified. Every member Array named in a carrier's factory
descriptors is also emitted, because sharing needs its image. Union values,
which the typed boundary already re-wrapped, now use the same shared carrier.
Named unions keep their declaration provenance and the nominal proof rules,
even when their members are kernel-owned.

### Coverage and open work

The shared fixture `13_60_dynamic_kernel_arrays` checks both directions,
nested arrays, `Array ?i64`, `Array !i64`, union-element arrays, a union value
argument, a fresh array returned from the producer, a wrong-element-type call,
and a consumer defined before its producer. Its main program also passes an
`Array i64` to the producer and sees the mutation. That array class therefore
comes from the application loader, and the dynamic artifacts reuse it.
`TestKernelInventoryIncludesAnonymousKernelUnions` checks the inventory
excludes named unions and members that are user declarations.

Arrays whose elements are user declarations (for example `Array Point`, with
`Point` imported from the producer) are still not shared. A consumer that
cannot name the element type statically builds an `Array FieldValue`, and the
producer rejects it. The Go interpreters accept such a call. The
`MatchError` message now states that these arrays cannot yet cross dynamic
packages on the JVM. Element-wise conversion or nominal array sharing is
planned separately. Arrays of named unions still depend on the nominal
proof rules; this change does not test them.

The fixture passed on GraalVM Community Edition 25 and in both Go modes.

## Published dictionaries and adaptation

Namespace proof entries retain the current factory owner for each declaration
slot. A visible implementation in another artifact can construct its view around
a payload when the source and consumer share the carrier representation. Imports
remain lazy: an untaken import contributes no visibility, and the first executed
import links its visibility effect once. An unrelated later definition preserves
the existing proof. Named and private proofs keep their existing selection rules;
an already captured view retains its dictionary.

Positive and negative conformance assumptions can both become stale after
publication or import execution. Concrete typed adaptation and erased adaptation
now consult an invalidatable call site before choosing a local dictionary or
returning nil. Its stable target is a boolean guarded by a `SwitchPoint`, avoiding
a namespace scan on the unchanged local path. The supplemental path uses the
normal foreign selector, including ambiguity checks. Typed values are packed into
the common semantic carrier only on that supplemental path.

Factory constructor caches belong to the factory's source class through
`ClassValue`, rather than to a permanent parent payload class. Namespace entries
replace prior owners instead of storing a generation history. A focused lifetime
check publishes 48 owners into the same slots and requires exactly one live
publisher after collection. The existing consumer-plan cache remains bounded at
16 requests and typed method guards at four dictionaries. Broader namespace,
symbol, publication atomicity and declaration-generation lifetime reviews remain
open; these checks are not a reclamation proof for the whole runtime.

## Coverage and validation

The shared strict Go/JVM fixtures are:

- `13_31_dyn_declaration_identity`: entry/import equivalence, bound arguments,
  independent nominal arguments and logical `Self` results.
- `13_32_dyn_shared_nominal_values`: record arguments/results, optional and Error
  outcomes, mutation through returned aliases, typed and erased adaptation, lazy
  import visibility and views preserved across unrelated publication.
- `13_33_dyn_published_proof_ambiguity`: new evidence invalidates a previously
  successful typed or erased adaptation; an old view retains its method.

The original six desired-output probes still pass 18/18 implementation runs.
The seven retained boundary probes improve from 17/21 to 19/21: nominal outcomes
and separately published implementations now pass. First-use generic slots and
unmaterialized blanket implementations still fail on the JVM while both Go
references succeed. Existing boundary guards remain explicit and are not counted
as successful language implementation.

The candidate's exact hashes, complete validation results, corpus delta, checksum
smokes and timing disposition are recorded in
`../docs/perf-baselines/2026-10-30-graal-shared-nominal-abi.md` and its source
manifest. The complete 227-heading normative review remains open. The root test
wrapper still fails its current performance-evidence ledger check.

## Performance and next work

The new `foreign_nominal_arguments` control passes and returns a mutable nominal
record through a foreign interface for one million calls. It uses the same
cumulative increment oracle as the preceding foreign-call workload. Native Go
passes the same pointer through an interface after equivalent channel transport.
All 169 preceding benchmark inputs remain unchanged; the adapter and four new
source files extend the input set to 174. Checksum smokes and qualified warmed
timings have separate dispositions in the dated report. Earlier compiler scores
are not transferred to this candidate.

Continue general conversion between distinct nominal representations, checked
first-use generic specialization and blanket-proof materialization. Keep runtime
declaration identity, namespace lifetime and atomic publication review open.
Measure repeated adaptation and megamorphic calls as well as already adapted
typed calls; the new control adapts once per invocation. Retain all existing
performance misses and unresolved fixtures while expanding the full-spec audit.

Before freezing a future candidate, cover both typed and erased adaptation, both
positive and negative assumptions, and captured views. Verify nominal aliasing
by observable mutations rather than assuming structs support intrinsic equality.
Use the isolated extern-plugin cache for full Go fixtures and the established
short JVM lane; the non-short lane also invokes lengthy Go-compiler parity work.
