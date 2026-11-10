# Overlapping implementation selection

The JVM compiler now retains overlapping implementation dictionaries and
selects them using v12 section 10.2.5. It previously rejected a second method
before comparing the declarations, so the existing specificity/named-override
fixture could not compile. Full v12 conformance and the universal warmed
1.02x native Go target remain open.

## Declaration patterns and selection

Freeze each implementation's target and constraints in its declaration scope.
Comparing the substituted receiver alone loses the distinction between
`Pair T i32` and `Pair U V`. The shared callable shape records nominal/kernel
constructors, concrete arguments, generic variables and obligations. Repeated
variables retain their equality relation; `Pair T T` is narrower than
`Pair U V`. Constraint inclusion follows interface inheritance as well as
explicit obligations. Closed union targets retain their subset relation.

Concrete declarations outrank generic declarations. Otherwise a winner must
contain no broader argument/constraint pattern and be strictly narrower in at
least one respect. Mixed incomparable positions remain ambiguous. There are
no container-name-specific branches.

Select implementations within each interface before ordinary callable
resolution. Do this for direct methods, syntax protocols, generic-method
discovery, defaults and existential upcasts. The ordinary inherent/UFCS rules
still apply to the resulting callable pool. Keep implementation-specific JVM
method names and interface views, so retaining multiple dictionaries does not
introduce a runtime search on statically selected calls.

An ambiguous use lists declaration locations and suggests hiding an import or
calling a named implementation. Merely importing conflicting declarations is
allowed when values already carry their selected dictionaries. Named
implementations remain explicit and private implementations retain scope.

## Captured evidence and generic methods

An incoming constrained value already owns its selected implementation.
Re-applying the same interface's templates used to put an older dictionary
inside a new dictionary and then append both to default-method Self evidence.
Do not rematerialize an implicit implementation for an interface already
provided by captured evidence. Explicit named implementation requests remain
separate. Existing private/evidence tests cover independent callers and
control-flow joins.

Generic-method discovery previously deduplicated solely by interface owner.
For a partially applied constructor, that could discard a more specific
implementation before its method context was considered. Select eligible
dictionaries first, then deduplicate shared signature contexts. Specialization
and view forwarding continue to use the chosen dictionary's identity.

Impl parameter names belong to the impl declaration. Receiver validation must
not overwrite a parameter just because it has the same spelling as an
interface parameter. Defaults still use the interface declaration's scope.

## Coverage and remaining work

Targeted tests exercise the unchanged existing specificity fixture, direct
members, inherited constraints, concrete/generic targets, partial nominal
applications, repeated variables, syntax operators, generic defaults and
overrides, constrained functions and interface values. Negative cases retain
incomparable constraints and mixed argument positions. Imported captured
dictionaries remain usable while a fresh ambiguous upcast is rejected.

The protocol/explicit-generic-method probe agrees across both checked Go
modes and the JVM. Three other probes retain reference gaps: inherited
constraint selection and repeated-variable inference are rejected by the Go
checker, while a partial-constructor generic member is unavailable at Go
runtime. Their complete diagnostics and JVM outputs are retained separately;
they are not cross-runtime parity passes or grounds to relax the spec.

Validation and the complete quiet performance window are recorded in
`../docs/perf-baselines/2026-10-28-graal-implementation-specificity.md`.
Keep every preceding fixture/benchmark input and every measured miss.

This work does not establish arbitrary overlapping higher-order or
variable-containing union-pattern inclusion. Broader dynamic values, result
inference, concurrency/host gaps, the remaining conformance failures and the
227-heading normative review remain. The indexed-write result decision is
still pending; these changes do not decide it.

## Process lessons

Apply implementation selection before generic method deduplication; ordering
after specialization cannot recover a discarded implementation. Compare
declaration patterns before substitution, and preserve variable correlation.
Exercise default bodies through both direct and existential receivers: testing
only overridden non-generic members misses dictionary self-capture.

## Accepted checkpoint

Compiler SHA-256: `f4a94403a7ce5c7ec68c61b1a5aba2452dadc3bb6b7a5bd8868360ccfb43e2ca`. Final JVM short 255.998s, focused 3.566s, both full
strict Go packages 141.008s / 131.866s, and vet pass. Conformance is 351/395 ported
and 343/395 compiler-only, preserving all 395 preceding inputs and passes.
The root wrapper retains its ledger failure. The quiet window passes
46/56 means with 10 misses, all 120,000 warmup / 105,000 timed
checksums valid and every preceding comparison input intact. Retain each
status change, the rejected 4cbb proof regression, its exact rebuild and the
three reference probe differences. Full v12 and universal 1.02 remain unmet.
