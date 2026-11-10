# Union-target interface dictionaries

Date: 2026-10-25
Status: partial v12 implementation; full conformance and native Go gates open.

## Receiver conversion and dictionary selection

Section 10.2.5 makes union targets applicable to their alternatives, with a
strict subset more specific than a superset. The existing JVM registered the
union's implementation but looked only at an alternative's own layout when
checking an upcast. The existing union-target dispatch fixture consequently
produced an unbound interface variable.

Implementation discovery now considers the exact receiver and registered union
targets containing it. Interface selection keeps visibility and named-impl
exclusion, then selects the unique most-specific applicable target. Concrete
targets beat containing unions, strict subsets beat supersets, and incomparable
choices remain ambiguous. Captured dictionaries still take precedence over
consumer lookup. This is a general target rule, independent of nominal names.

The implementation retains its declared union receiver. The shared union
translation packs an alternative into that carrier before calls or interface
construction. A view stores the carrier used by its method slots, while its
payload and type identity project the current concrete alternative. An interface
alternative delegates projection to its incoming captured view. Concrete Error
payload identity uses the known Error implementations rather than exposing the
union wrapper as the value's type.

Keeping that distinction matters for Self. A union implementation can return a
different alternative: a reference probe's Alpha.flip() returns Beta. Rewriting
Self to Alpha would reject valid code or miscast its result. Direct and bound
calls, generic slots and defaults now retain the implementation's receiver and
return carrier. Interface Self results retain the same captured dictionary even
when the payload variant changes. Default bodies continue to call the captured
slots. Methods with additional/nested Self remain static-only at an existential
boundary; a concrete call may convert its receiver/arguments to the union.

Generic union implementation targets bind from receiver evidence, then register
the resolved target once. Resolution guards prevent a member-triggered discovery
from re-entering registration for its own union carrier. Different members of
the same instantiation reuse that registration; different generic arguments
retain different concrete carriers.

## Coverage and reference limitations

Focused JVM checks cover exact/subset/incomparable target selection, changing
Self results, default overrides, generic methods and targets, bound functions,
primitive identity, interface-valued alternatives, Error payloads, private
implementation capture and forbidden private/static-only calls. The new shared
fixture covers the passing common reference surface, including private choices
returned by two packages. Both Go modes pass it with explicit strict checking.

The Go reference still fails conversion of an already-captured Name view to a
Label implemented for Name | i32: the typed assignment fails and the next read
reports an undefined binding. That interface-alternative case remains a separate
JVM expected-output test, with the unsuccessful reference probe retained. The
shared fixture does not claim it as a Go pass. General Error/identity/protocol
coverage remains incomplete.

The full-spec text and canonical AST are unchanged. Repeated conformance passes
182/319 fixtures, with three independent executions per compiled fixture. All
preceding 318 inputs and 180 passes are preserved. The old union-target mismatch
and the new shared fixture pass. Remaining: 116 compilation errors, four output
mismatches, ten diagnostic cases and seven setup cases unverified. All 227
numbered spec headings still need normative coverage review.

Compiler: `/var/tmp/ablegraal-v12-union-views-final`.
SHA-256: `c179facd9aa33cf558794376c3d03dafbfdf28ddd242e8aea9c5d862b377653e`.
Snapshot: `/var/tmp/able-graal-union-views-final-source`.
Evidence prefix: `v12/docs/perf-baselines/2026-10-25-graal-union-views-`.

The restored JVM short suite passes 31.587s; the concrete/static-only Self test
also passes. Full Go reference commands pass in 87.864s and 136.341s, including command
overhead. Vet and the exact disabled-remainder control suite pass. The broad
short sweep retains the existing admission count failure (23 versus 21); its
compiler/JVM/parser/reference packages pass. The root wrapper validates 319
seeded entries and stops at the existing evidence-ledger assertion.

## Performance validation

All preceding 24 kernel sources and their frozen strong Go controls remain in
the comparison. The harness adds one new union-interface row; its old workload
counts, expected checksums, program generation and timing/recording functions
are unchanged. The new checksum has an independent arithmetic derivation and
small-count validation. No preceding native source is changed.

The new dynamically supplied Able function constructs a union-backed interface,
executes a default that calls read and a Self-changing flip, then reads the
returned view. Its native control uses the same union tag/value semantics and
lets Go inline the one statically known union implementation. Diagnostic Go
build output confirms every read, flip and measurement call inlines into the
native loop; no interface transport overhead is imposed on the control. The
preceding JVM does not support this new row; its failure remains explicit.

Five alternating cohorts use fifty warmups and ten timed samples. All 24,750
warmup and 4,950 timed checksums match. Four implementations run for each old
row (Go, preceding JVM, current checked control and current); the new row has
Go and both current JVM variants. The preceding JVM fails the new row and
supplies no scored time for it. Runtime definition, source compile, launch and
warmup are separate.

**14/25** meet 1.02. Eleven miss:

| Workload | Current / native Go |
| --- | ---: |
| array | 1.636980 |
| text_array | 1.186133 |
| wide_array | 1.577599 |
| float_arithmetic | 1.405060 |
| wide_text_array | 1.336178 |
| spawn_handoff | 1.169938 |
| ufcs_pattern | 1.488774 |
| union_payload | 1.026038 |
| function_overloads | 1.724608 |
| generator_linear | 1.340781 |
| union_interfaces | 1.484328 |

The final current/preceding JVM means retain misses for spawn_yield (1.02305)
and wide_integer_division (1.08274). Spawn_yield has identical Program bytecode;
the wide-division dump changes local initialization ordering and constant-pool
indices. Twelve of 24 preceding Program classes match exactly. These are
diagnostics, not proof that every timing difference is caused by the new rule.
Six generator/future/union traces show no Able compilation or inlining during
timed samples after fifty warmups, and no primary first sample exceeds three
times the remaining-sample median. Virtual-thread allocation counters remain
unavailable. There is no full-v12, application parity or universal 1.02 claim.

## Withdrawn parameter specialization experiment

A general experiment profiled integer parameters using guarded call sites:
a stable value could become a JIT constant, while a changed value permanently
switched the site to identity. It preserved primitive carriers and passed the
JVM suite and changing-value/capture checks. Its initial runtime-helper cache
failure exposed the need to admit new helper classes in the cache validator;
that was corrected before timing.

Five-cohort, fifty-warmup pilots retain 2,250 warmup and 450 timed checksums
across array, float_arithmetic and union_interfaces. Current/unprofiled ratios
are 1.00175, 1.08708 and 1.01852 respectively. The experiment was withdrawn.
Production sources and binary are restored exactly; the entire experimental
source and exact overlays independently reproduce the measured binary. All
pilot raw results and initial failed checks remain separate evidence. No
parameter-value profiling remains in production.

## Next work

Complete remaining union/interface composition, generic constraints/coherence,
named and fully qualified dispatch, static-only bound values, contextual/global
patterns, dynamic values/namespaces, Awaitable/kernel/stdlib/IO/host/tooling and
representative application comparisons. Address each native speed miss without
weakening semantics or replacing strong controls. When extending target lookup,
keep membership separate from implicit interface conversion, retain the declared
Self carrier, and test the payload identity after a Self-changing return.
