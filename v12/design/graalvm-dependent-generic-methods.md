# Dependent generic method constraints

Status: focused/full runtime, compatibility and source reproduction checks pass.
The fresh full timing window is invalidated by unrelated tests; no quiet retry
was admitted. Full v12 and universal warmed 1.02 remain unmet.

The preceding frozen checkpoint is `graalvm-compact-division-indexed-updates.md`.
Preserve its 50/57 timing means, all seven misses and 364/405 current-library
compatibility result. The compiler/reference identities and source closure are
in its dated baseline; no earlier fixture or benchmark input is changed here.

## Dependent method bounds

Interface method declarations previously resolved each constraint immediately.
Consequently `fn same<T:Add T T>` and forward/where equivalents failed before
their call-site parameters could bind. Generic interface methods now reuse the
function template collector, registering every own binder first and retaining
dependent interface expressions until all arguments/results have types.
Declaration names resolve at the interface home; implementation dictionaries
are selected at the caller and retained in specialization identity.

The older inherent-method compatibility registry stores resolved class names.
Its eager collection rejected the same valid constraints even though the
shared receiver matcher can specialize them. Dependent declarations, and
method-local owner requirements, now use that shared matcher. Header validation
still rejects unknown constraints, including unused method declarations.
The rule applies to structs, unions, static methods and owner parameters.

Implementation requirements are compared in canonical binder-position form,
including both inline and where spellings. Aliases use declaration identities;
an implementation may rename or omit requirements but cannot add stronger ones.
The expected requirement set includes inherited bases after symbolic argument
substitution, so Derived U can justify Base U without erasing the argument
relationship. Constructor-specific Self obligations retain their separate
existing validation.

A second bug conflated interface and implementation binder maps when names were
permuted. Specialized method metadata now retains the interface's call-site
substitution separately; body names receive only their positional arguments.
Interface ABI metadata erases this evidence together with existing parameter
and owner evidence. This adds no runtime value wrapper or reflective dispatch.

An additional probe found that an inherent method's own T incorrectly shared
the receiver owner's T. Owner requirements and receiver reconstruction now use
one binding map; method inference, requirements and body use another. Static
factories retain their already-resolved Self and explicitly seeded method
arguments. Specificity builds the receiver shape before introducing method
binders, so same-named parameters do not acquire each other's requirements.

The checked Go CLI exposed the same lexical capture in the reference checker,
despite the execution fixture harness passing. Receiver/interface substitution
now protects a function's own binders and substitutes ambient requirements;
actual invocation still instantiates the completed function. Type-qualified
exports can also carry owner parameters, so the AST definition distinguishes
those from a function's own declarations. New checker probes cover inherent and
interface shadowing plus missing evidence. Keep checked CLI runs as well as
fixture harness runs; the latter did not detect this static-checking gap.

A separate fixed-type alias qualifier probe is rejected by the JVM but remains
unchecked by the Go checker. The exact probe also fails against the preceding
frozen checker; preserve it as an existing reference gap, rather than weakening
the shared method fixture or treating it as a regression from this work.

One full bytecode run and an isolated retry failed external Go-plugin builds
while obtaining VCS status (exit 128). A trace probe, isolated recheck and full
rerun then pass without a source change. The cause remains unestablished. Keep
the failed logs and use complete final-artifact checks for acceptance.

The final complete current-library matrix hit the unchanged 20-second compile
budget on persistent-map/set while other validation was active. The identical
fixture passes a same-budget isolated recheck; final matrix provenance retains
both records. No source, expected output or timeout is changed. Performance
admission also waits for unrelated Go build/test activity on the shared host
to finish, then monitors process ancestry during the timing window.

## Coverage and scope

The new shared `10_34_dependent_method_bounds` fixture covers self/forward/where
bounds on inherent, owner and interface methods; renamed implementation binders;
and direct, default and existential dispatch. It passes both strict Go harnesses.
Stronger JVM tests cover contextual result inference, permuted names, valid
weaker/inherited obligations, rejected stronger/missing/unknown requirements,
static/union targets and independent private dictionaries in two callers with
colliding aliases, in both first-use orders.

The old method-set fixture deliberately ends in an invalid bool call. Its
compile rejection does not by itself prove an unsupported feature. Test valid
programs separately before selecting work from compatibility errors.

The first implied-base probe accidentally constrained the interface argument
instead of declaring inheritance. Its corrected header uses an explicit
`for Self` before the base list. Preserve the initial setup failure rather than
reporting it as a compiler regression. An earlier test insertion also produced
a Go syntax error; the corrected focused test logs are authoritative.
Anchor test insertions outside raw source strings: a brace inside Able source
is not the end of its enclosing Go test function.

A static coverage-index audit recomputes heading counts from the final fixture
rows, correcting two stale aggregates after the timeout recheck. The 227
numbered headings include 49 without a mapped fixture and 50 without a passing
mapped fixture. Every heading still requires normative review; fixture mappings
alone establish neither full support nor a missing implementation.

No AST or grammar changes are needed. Broader Self-dependent method evidence,
dynamic/nominal ABI, contextual/eval and host/async gaps, the public String
iterator-size decision and the complete normative section review remain open.

## Arithmetic experiment

The preceding Ratio diagnostic shows a 339-byte division method containing
both the compact lane and full-width correction. The experiment extracts the
unchanged checked fallback into a private helper while preserving the public
pair-returning API. It is built against the preceding frozen frontend with all
new live Go files explicitly hidden, isolating the arithmetic source change.
The mask must cover the whole main module, including new checker files, rather
than just the JVM command directory. Refresh it after adding either kind of file.
Both wide-integer oracles pass before timing. The paired result is effectively
unchanged (1.001523 after/before), so this split is rejected.

A quotient-only lane preserves the pair-returning API for remainder/divmod and
keeps checked full-width division as fallback. Unlike the earlier rejected
two-accessor experiment, common Euclidean remainder loops now use native locals
and only quotient emission changes. All five paired Ratio cohorts improve;
mean after/before is 0.955218 and mean Able/Go is 1.247700. This remains a miss.
The independent oracle adds direct quotient success, overflow and zero-divisor
checks without changing any original input sequence (656,158 total checks).

A further compact quotient-zero/one shortcut and an exhaustive 0..32 numerator,
1..32 divisor grid pass the oracle (658,270 checks). Its paired mean after/before is
1.006918 with inconsistent cohorts, so the shortcut is rejected. The simpler
quotient-only lane and the broader oracle grid are retained.

Raw evidence uses `/var/tmp/able-graal-dependent-method-`. Final counts,
experiments, generated-code observations, source hashes and remaining work are
recorded in `../docs/perf-baselines/2026-10-28-graal-dependent-method.md`.
