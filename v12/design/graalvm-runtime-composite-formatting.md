# Runtime-known composite formatting

The JVM backend can now print Array, nominal and function values whose concrete
shape becomes known only in a runtime-compiled producer. Existing dynamic
results previously raised "open field value requires a typed pattern before
non-primitive Display" even for a simple `[1_i64, 2_i64]`. Producer-owned semantic
snapshots now supply the same resolved formatting operation used for closed
values. This is general semantic encoding, with no named-container dispatch.

## Value evidence and source context

A stateless generated TextView singleton records type arguments, source scope,
and selected dictionaries in code. FieldValue retains this formatter alongside
the payload and existing call/index/operator capabilities. Captured interface
FieldText retains priority. Formatting does not replace the payload used by calls,
Index or Apply, change the transport kind tags, or add a formatter allocation per
value. Primitive packers retain their small existing emission.

Nominal field formatting resolves to_string first, then Error.message, then the
ordered fallback field graph. Named fields sort by name; positional fields retain
declaration order. Recursive layouts reserve their packer before generating
children. Each child retains its actual generic arguments and dictionary proof.
Callbacks print `<function>` without invocation. Futures print `[future]` without
observation. Nil, void, false, Error, wide integers and primitive widths retain
their meanings. Storing a value runs no formatting body; effects, ambiguity and
raised formatting failures remain at the eventual formatting operation.

The producer source scope must also survive native capability emission and
nominal field codec generation. Layout ownership supplies its source home;
use-specific nominal layouts restore private dictionary evidence. Merely adding
formatting to a shared storage class loses distinct private proofs for values
with the same nominal class. That rejected prototype is retained in the workspace.

An invokedynamic constant links native field codecs to their original producer's
TextView singleton. Linking uses the codec's loader once. Hot formatting calls
use the typed interface, with no reflective lookup or Go callback per operation.
The SemanticTextLinker runtime helper is registered with the ordinary dependency
verification machinery. Canonical nominal sharing checks remain intact.

Language-owned Error/Future boundary codecs retain their established ABI. Their
per-value semantic snapshots can format without changing canonical runtime class
images. This is a runtime ABI boundary, not a fast path for a nominal container.
Canonical builtin layout registration supplies actual payload definitions in
imported producer scopes. Source declarations still take precedence.

Formatting may be the first use of a generic Display body or its defaults. The
normal implementation, generic and lambda queues must be drained before Program
serialization. A preflight closes those dependencies under each layout's own
source context. Formatter methods initialize their own scratch locals and
scheduler budget; caller locals must never be reused.

## Array reads and structural patterns

Array formatting captures the initial backing buffer and length, then reads each
slot when reached. Earlier Display calls can mutate later objects or slots in
that buffer. Growth does not extend the traversal or redirect reads to a new
buffer. The final regression fills capacity four, mutates the second object,
grows capacity to eight and replaces a slot in the new buffer: output remains
`[1, 9, 3, 4]`, while the live array has length five and its third value is 33.
Primitive element loads preserve bits and widths. Existing scheduler polls remain.

Open field access and structural patterns must preserve the same producer proof.
The semantic ValueView supplies data fields using the actual layout/evidence,
while shared nominal storage keeps its canonical field ABI. Open patterns retain
the complete FieldValue before projecting its raw payload and request dataField,
which bypasses methods. Existing native arity/shape checks, guarded re-reads and
missing-field versus nil distinctions remain. A matched private child therefore
prints with the same dictionary as direct field access, without executing Display
while matching. Four values sharing one JVM class retain alternating private
`a`/`b` proofs through whole-value, direct-field and pattern projection.

## Shared regression and process lessons

A new strict exec fixture covers recursive and positional records, markers,
arrays, nil/void/false and function values. The Go fixture printer helper now
uses the existing CLI/spec `<function>` sentinel for all callable representations;
previously TestExecFixtures alone rendered `[function]`. No other Go runtime,
checker, parser, AST, spec, kernel or canonical stdlib behavior changes.

Earlier prototypes exposed verifier-local aliasing, a transport kind collision,
missing canonical layouts, producer proof loss, an omitted linker dependency and
first-use generic method emission. Keep those failing logs. A missing runtime
helper must be fixed by dependency registration, never by weakening ABI sharing.
A static raw-field probe was itself invalid under the existing checked-projection
rule; the final private-field tests cross an explicit dynamic producer boundary.
The initial growth test did not actually grow its buffer; the final test proves
both capacity change and separation of old-buffer versus live-buffer reads.

Producer preflight also materializes a previously unresolved blanket Reader
implementation for its actual Foreign carrier. The old
TestForeignInterfaceUnmaterializedProofIsExplicit asserted the former unsupported
diagnostic and fails on source14 with false. A baseline/current control preserves
raw U versus P metadata, a nonempty concrete view class and actual read/Self/default
method calls returning 7. The revised TestForeignInterfaceProducerMaterializesGenericProof
requires false followed by all three 7 results. ForeignInterfaces selection and
metadata verification code remain unchanged. No missing proof is treated as
nonconformance, and no eligibility or visibility check is relaxed. The original
failed root log remains separate from final passing results.

## Checked outcome projection

The broad source14/source16 audit also exposed pre-existing VerifyErrors in
TestRawSyncCheckedContextProjection , TestRawSyncCheckedWidthsAndOutcomes and
TestOpenReceiverLexicalGenericResultInference.
Standalone controls reproduce them with both the unchanged baseline and source16;
the exact failing SemanticProject class bytes are identical. Outcome success and
Error packing used an uninitialized scratchObj index, implicitly overwriting
parameter local zero with a boxed Long or Error. The later branch frame still
required FieldValue in that slot.

Final source18 reserves scratchRef at one and scratchObj at two, then starts
ordinary temporaries at three. The receiver remains in local zero across every
accepted numeric-width branch, nil/Error alternative, observation retry and shared
success join. This changes local-slot allocation, not numeric, union, assignment
or Future semantics. The existing behavior tests exercise actual verifier
loading and results, including widening, wrong-width rejection, nil and Error.
No implementation-mirroring test replaces their behavior oracles.

The prior broad audit and final checks have different scopes. The broad audit
covers 1626 roots on source14/source16 and retains five initial failed assertions (three projector defects and two obsolete/weak oracles) plus four
existing native-parity short skips. Final source18 has its own fresh 276 selected
roots, including both repaired cases, and a fresh full JVM fixture corpus/strict
diagnostics run. The initial Go/AST/strict exec runs retain identical Go, parser,
checker, kernel and stdlib inputs. No all-green final-source full-suite claim or
blanket transfer of earlier performance qualification is made. Final compiler
timing, rebuild and actual-checkout evidence are separate and directly recorded.

## Stronger invocation and invariance oracles

The full audit exposed two additional test assertions, with baseline/current
controls in oracle-controls17.json. Under v12 7.4.1 a function redefined from
a nullable final parameter to a required final parameter yields a partial when
called with only the first argument. Both baseline and current compilers can
call that partial and return 99. The old test's required output came from
catching its unsupported function-formatting Error, not from enforcing arity.
The final test now prints <function> and invokes the partial, then confirms
subsequent optional signature replacements still produce new and 14.

The old invariance test used a fresh Array literal. Both baseline and current
compilers contextualize it, while both reject a previously constructed Array i32
value passed to identity<(Array i64)>. The final negative test uses that explicit
constructed value, as required by 4.1.7. No production generic solver change or
broader nonempty Array literal contextual-conversion rule is selected. The other
four width/inferred-invariance cases remain. Final source18 changes these two
test oracles only relative to source17; production bytes remain identical.

The semantic application driver initially rejected a one-sample setup before
running programs; the final controls use five samples and remain unranked. An
actual-checkout fixture selector also used the wrong directory number and the
explicit-pass guard rejected its empty result. The corrected literal 06_16 path
executes both official Go harnesses in both modes. Both setup failures remain
separate from program/compiler failures; they are not omitted timing cohorts.

The first 160000-warmup complete pipe comparison has a late JIT trap/recompilation
in the fourth trial cohort (index 3) and is unqualified. The whole comparison is repeated with
320000 excluded JVM warmups, unchanged helpers/workload/flags and five new paired
cohorts. Every original record is retained. No cohort filtering or cross-protocol
pooling is used, and no quiet-machine request or background-job exclusion applies.

The no-formatting Future control returns 'issue\nafter\n' in both the previous
and final compilers. The inline always-raising spawn field inference/conversion
remains open. A typed failing function retains its handle in the formatting
regression. No broader Future observation or inference rule is chosen.

## Validation and continuation

Runtime-known Array, nominal and function values now format using producer-owned
semantic snapshots. Private generic Display proofs survive shared storage classes,
direct fields and structural patterns; formatting remains lazy. Future handles,
Error payload identity, void/nil, callable/index/apply capabilities and canonical
runtime ABI sharing remain covered. JVM tasks continue to use virtual threads.

The broad source14/source16 audit covers all 1626 listed JVM roots: 1617 pass,
four existing native-Go parity roots skip in short mode, and five original assertions fail: three pre-existing checked-projection
VerifyErrors and two obsolete/weak test oracles. The oracles now check actual
underapplication and constructed-value Array invariance, with baseline controls. Baseline/current controls
have identical invalid projector class bytes. Final source18 fixes their scratch
allocation: outcome packing uses local two, preserving the receiver in local zero.
Fresh final validation passes 276 selected JVM roots/207 subtests,
without skips, including all repaired cases, both strengthened oracles and the foreign proof case;
maximum root 23.63s. This is not a full final-source backend
suite rerun. All raw initial failures and precise input scopes remain recorded.
The former unsupported foreign-proof assertion is replaced by actual successful
read/Self/default calls; concrete proof metadata and baseline control support it.

Fresh JVM compatibility on the final compiler is 526/545: all preceding 544
source/oracle/outcome records remain unchanged. Nine raw compile errors and ten
default diagnostic cases remain separate; all ten exact strict diagnostics pass.
Fresh Go validation in this increment passes 520 selected roots, 183 AST fixtures
per mode and all 545 strict exec fixtures per mode/harness (2180 explicit passes).
Those source14 runs retain identical Go interpreter/parser/shared-fixture/kernel/stdlib inputs.
334 checker roots/217 subtests retain unchanged preceding inputs, not a fresh run.
All 21 focused final cases are covered within the 276-root run. Scoped vet and an
identical final compiler rebuild pass. Fifteen focused roots and the new fixture
in both Go modes/harnesses pass in the actual checkout. The original wrapper
stops at the same three inherited BytecodeNativeHotTierBudgetTests evidence/
admission failures. A no-formatting bottom-only Future construction control has
the same result before/after; that existing inference/conversion case stays open.

Final compiler18 is freshly timed on the complete 65536-byte OS pipe application
against independently written native Go: 229346.832 versus
103329.450 ns, or 2.219569x native Go. This misses the <=1.02 target.
The paired previous compiler is 2.309574x; its third cohort (index 2) has JIT activity, so
the before/after effect is unqualified and descriptive only; final/previous is
0.961029, with descriptive 95% paired interval 0.745588–1.231385.
All five cohorts and normal host activity remain included. The repeated run is
JIT-clean for the final/native-Go comparison; unqualified for the previous-compiler effect. The initial 160000-warmup comparison averaged 2.115890x native Go
and remains unqualified after JIT activity in the fourth trial cohort (index 3); all its cohorts and
logs remain separate. This is a complete repeat with longer warmup, without
filtering or merging cohorts across protocols. 9/10 timed JVM
windows are JIT-clean after 320000 excluded warmups per process. All checksums
pass; every window has an active regular-entry level4 JVMCI guest method.
All three application checksum controls (buffered/rendezvous/pipe) pass; those
five-sample controls are unranked. No earlier selected-row/application
qualification is transferred to this compiler.
Full normative v12 and application performance acceptance remain incomplete.

Next: complete broader open/interface/native-free and consumer selection,
redefinition/foreign graphs and normative phase/oracle review. Separate remaining
pipe construction, host unsigned-array conversion, scheduler and actual IO
write-size/partial-write costs before optimizing. Preserve host copies until
ownership is proved. Keep bottom-only Future inference explicit. General
void-union coercion, inferred/top-level propagation and user nil/void Error
implementations remain unchosen.

Workspace: `/var/tmp/able-graal-open-format-03z6hf61`. Source18 pins 6060 inputs,
6058 matched in the actual repositories. Compiler18:
`9103d10c928e4339a8d52fa154017f02c5eceff5aa306c66af65c0cfb5acd003`.
Final controllers run serially through the original 3 GiB/zero-swap runner with
an 8 GiB host reserve. An early prototype2 launch preceded build-wrapper completion
notification; no universal prototype-seriality claim is made. Across 370
pre-close reports peak observed memory is 1.150 GiB, with no observed OOM;
5 short scopes lack final event samples but limits verify. Owned cache/tmp
cleanup removes 5251629056 allocated bytes; the immediate filesystem-free
delta is 2470391808 bytes, a separate observation. Diagnostic jars, snapshots,
binaries, failed logs, raw benchmark and JIT records remain retained.
All 37000 preceding sealed files verify unchanged. Spec, canonical external
stdlib, frozen workspaces and archived stdlib are untouched.

Design: `v12/design/graalvm-runtime-composite-formatting.md`. Validation:
`v12/docs/graal-runtime-composite-formatting-2026-11-08.json`. Performance:
`v12/docs/perf-baselines/2026-11-08-graal-runtime-composite-formatting.md`.
Final seal verification: `/var/tmp/able-graal-open-format-audit-n4ss_9qd/verification1.json`.
