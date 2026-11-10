# Native indexed outcome values

Status: native indexed outcomes selected in the working tree; full v12 and
qualified performance remain open.

Sections 5.3 and 14.1.1 require indexing failures to remain inspectable values.
An indexed write yields its staged RHS after success and the setter's original
Error after failure. The maintainer also chose to return a compound getter's
Error unchanged before arithmetic or set. Those rules apply to the native
array lane as well as ordinary Index/IndexMut implementations.

The floating-result-guard checkpoint implements compatible indexed `!` returns,
but ordinary native reads/writes still raise immediately. The first isolated
candidate gives ordinary reads Result types, packages their value/Error using
the shared outcome machinery, and routes native compound reads through the
existing getter-error match plan. Receiver/key exceptions keep raising normally.
Explicit `!` retains its unboxed payload path, including the preserved legacy
plain-return/void behavior. General raw outcomes keep ordinary array storage;
read-only explicit propagation can still use scalar/affine/packed plans.

Candidate1 reproduces compiler SHA-256
`00def7102a67975f8726c0e3bd38a0ac13c1490ecd50ed663e681698aaa548c2`.
Its focused tests pass for heap/local reads, wide bounds, nested nil/Error
payloads, operand exceptions and failed compound getters. The original shared
Go probe also retained an array-literal contextual-inference failure: unsuffixed
`[7]` becomes Array i32 in the reference instead of adopting Array i64. Future
parity probes should use explicit literals while keeping that failure recorded.

The probe exposed two reference gaps. The tree walker's native assignment
fallback raised on bounds failure. Both native compound fallback paths applied
arithmetic to Error-valued elements, and the bytecode path panicked if a user
operator shortened the array before the final write. Both paths now retain
getter Errors and check current storage for the setter. The initial failing
test run, including the bytecode host panic, is retained. Direct-module tests
now inspect Error values themselves; the strict exec fixture checks Able-level
handling and RHS/receiver/key ordering in both runtimes.

New shared fixture: `11_02_native_index_assignment_results`. Focused Go tests,
its strict exec/parity harness, vet and both full interpreter suites pass
(tree walker 140.800 seconds; bytecode 139.970 seconds). The root wrapper still
fails its old performance-ledger snapshot check; the semantic source edits
invalidate older closure claims. The dated ledger/evidence is unchanged. The
reference source/binary reuse proofs recorded before these edits
remain historical; they do not validate the changed working reference sources.

Candidate2 adds native write outcomes using the existing `set_result` helper,
then substitutes the staged RHS on success. Discarded assignment statements
discard the Error value too. Native writes currently keep ordinary storage
until their scalar result/error lowering is implemented. This is a correctness
increment, not a performance claim. Both builds reproduce
`9dd0ab4cee8163cc537884eb07942151b9a7a55e9d9fa8defb43a7dbda66181f`.
Focused JVM/fixture checks pass. Three independent probe programs agree in
checked tree-walker/bytecode CLI runs and verified JVM executions after making
the reference probe's array literals explicit. The corrected reference binary
reproduces SHA-256
`58c43cc74b93798e54eb5ef7d4ad230308014bace6040d2fda5093232c50ba1e`.
The earlier failed checker/runtime probes remain recorded. Its current-library
audit passes 362/417: 29 compile errors, 10 unverified diagnostic cases, five
output mismatches and 11 unverified setup cases. It gains the existing array
mutability fixture and the new assignment-result fixture. Sixteen previous
passes now fail compilation because they use an indexed Result directly as a
field receiver, callable, operand or non-result return. No preceding input or
oracle was edited to obtain these counts.

The corrected reference checker rejects nine of those sixteen programs and
accepts seven. That does not settle their legality: applied-type member lookup
can fall through to UnknownType, indexed assignment also records UnknownType,
and generic return checking is incomplete. Do not infer an intentional implicit
Result-to-payload conversion from those omissions. After requesting a clearer
explanation, the maintainer asked which behavior reconciles with v12. Follow
the existing `!Value` and static-receiver rules: payload-specific use requires
handling, propagation or narrowing. Section 14.1.1 now makes that reading
explicit and retains §6.10 runtime checks for the dynamic realm. This is not a
claim that the reference checker already enforces every use. Preserve original
inputs/evidence, prepare explicit-handler examples separately, and complete
valid-program compatibility before promotion.

Candidate3 preserves those logical Result types while restoring eligible local
array scalar, affine and packed-boolean storage. Ordinary successful reads and
inspected writes use shared outcome coercion; bounds failures produce Error
values, and discarded failed writes leave storage intact. Explicit propagation
keeps its existing unboxed path. Payload forwarding is disabled when an ordinary
Error can continue execution, and string-size caching is restricted to the
read-only propagation proof. Affine derivation is restricted to read-only arrays.
Both builds reproduce
`741498b9224774d5f14d94a12606fb8bb3ee4dd5aa916325835d0a4823da6075`.
Expanded focused tests pass (1.484 seconds), including full-width bounds,
continued execution after failed writes, RHS/key effects, category-two operand
stack prefixes, floats, references, scalar tableswitches and all 64 packed
boolean positions. Disassembly checks confirm eligible array storage is absent.
Four frozen source probes agree in all sixteen tree-walker, bytecode and
verified candidate2/candidate3 JVM runs. The full 417-case audit is unchanged
from candidate2: 362 passes and no changed statuses, inputs or expectations.
The supplemental ordinary-outcome timing could not obtain a quiet admission.
An explicitly unranked contended diagnostic validates all 15,000 excluded
warmup and 1,500 sample checksums. Mean scalar/ordinary-storage time is
0.229652x (cohorts 0.246678, 0.247092, 0.258009, 0.243037, 0.176739); the
ordinary-storage and scalar means are respectively 2.397144x and 0.550509x
native Go. These are useful exploratory evidence, not accepted ratios or a
change to the historical 56/60 score. The controller always records
`accepted=false` for this shared-machine mode. All preceding 134 benchmark
inputs and the native Go control remain unchanged. Separate explicit-handler
copies of the sixteen older examples expose additional return/payload context
issues; their failed drafts and checker rejections are retained. A handler on
an assignment must wrap the assignment itself, e.g. `((xs[0] = 7) or {...})`,
because `=` binds more loosely than `or`.

The shared mapper also reassociated explicitly parenthesized assignments.
Grammar/AST/shared runtime coverage and the correction are documented in
`assignment-handler-parentheses.md`; the current corpus is now 418 cases.
Candidate4 carries that parser fix and passes fourteen of the sixteen separate
handler examples. Subsequent candidates preserve handled Future member
receivers without altering ordinary value-view `or` operands, and expose bound
Future status/value/cancel methods through the existing partial-capture ABI.
Ordinary callable lookup still precedes intrinsic dispatch. Callee-owned scratch
locals must be initialized with typed nulls before branch frames: candidate6's
value-method verifier failure and candidate7's untyped-null assembler panic are
retained. Candidate8 reproduces
`97f00dbcf4a521e69f20e9f48818ca67bbec18d57699ec73181e275a3e029bb1`
and passes expanded outcome/Future checks in 5.448 seconds, including capture
order/identity, memoization, cancellation and callable-pool lookup.

The last generic alias example needs an Error-specific match, not an `or`
that also removes nil: its original successful nil branch must remain visible.
With that correction, all sixteen separate examples match their original JVM
outputs; the Go fixture harness passes all 32 tree-walker/bytecode runs (2.040
seconds). Sixteen working-tree Able source files now adopt those reviewed
handlers/narrowing patterns. Strict root exec/parity checks pass (2.540 seconds).
Every expected output is unchanged. Original source bytes and hashes are saved
in `able-graal-native-read-outcomes-fixture-migration1-before`, with a separate
migration binding; do not reinterpret older compatibility reports using the
new source inputs.

The candidate6 historical audit passes 363/418, adding the new grouping fixture
without changing any preceding 417 statuses, inputs or expectations. Its full
JVM short suite fails with 38 top-level test failures (366.016 seconds); review
and migrate those older test programs before promotion. Candidate8 and later
changes require their own validation; the candidate6 run does not prove them.

Dynamic definitions are a separate correctness requirement. Three frozen
programs show that both reference runtimes accept indexed arithmetic/fields
inside `dyn.Package.def`, and retain a stored failed read for later handling.
The first two regress in candidate8; the stored-Error case also fails at the
older verified JVM checkpoint. Candidate9 marks only runtime-defined package
bodies, retains logical Result storage, and requests checked projections where
a concrete operand or annotated return is required. Cold incompatible edges
reuse shared primitive/nominal semantic encoding. Imported static packages keep
their static realm. The compiler reproduces
`e02b9959f40457f0ce3705d71bd41d1c15c0946fd24279f54ebb6700d766cf34`.
All three probes now match both Go interpreters; outcome/Future checks pass in
3.543 seconds and the broader dynamic suite passes in 50.900 seconds. Further
dynamic operand/method/callable coverage, static-import boundary checks and
valid-program migration remain open; this is not full §6.10 conformance.

The benchmark bootstrap duplicated every dynamic definition as an unused
static function. A separate bootstrap adapter removes only those duplicates;
the installer retains the exact original dynamic definition text. The existing
native control, oracle, timed loop and benchmark input files are unchanged.
An array smoke run passes both compilers and Go with one warmup/five samples;
it is correctness evidence, not accepted performance evidence. Preserve the
first failed adapter draft and all original artifacts. Qualify a fresh full
performance window after correctness and test migration are complete.

Candidate10 restores ordered affine stores without weakening Result types.
Full-width bounds checks precede reads; a recorded invalid store key cannot
match a later valid key. Candidate11 also fixes speculative `or` planning:
failed inference no longer leaves an incomplete plan marked ready, and retry
retains its existing handler binding slot. Focused checks pass in 9.210 seconds,
including failed affine writes, aliasing and handled field assignment.

The candidate9 canonical audit passes 379/418 after the sixteen fixture source
migrations: thirteen compile failures, ten unverified diagnostic cases, five
output mismatches and eleven unverified setup cases remain. These changed
inputs are explicitly separate from the earlier unchanged-input audits.

Candidate12 treats source-backed dynamic package bodies as runtime code while
keeping their static imports static. It also fixes outcome truthiness: success
does not imply truth when the payload is false, nil or Error. Candidate13
extends the shared checked projection to dynamic method receivers and captured
methods, retaining explicit Result-receiver callables in the ordinary pool.
Generic truth inspection also respects semantic FieldValue truth. Its builds
reproduce `13495448c0e4d6c381f8215e0c66efcc6f43adf4c3ddca3c078f6e6ab7a5a2b6`.
Expanded focused checks pass in 9.854 seconds. Source-backed dynamic indexing,
static-import rejection, direct/captured nominal receivers, Error inspection,
false/nil payloads and existing scalar/affine/packed storage checks are covered.

The first 44-workload smoke check found two boolean checksum failures, two
dynamic text installation failures and a recursive adapter bootstrap omission.
All failures and the original reports remain. The corrected external adapter
applies the same bootstrap transform to separately loaded benchmark modules.
The second smoke passes all 44 workloads with both frozen compilers and native
Go: 132 warmup and 660 sample checksums match. All 134 original input hashes
remain unchanged. One warmup/five samples are compilation/checksum evidence
only; this report explicitly disclaims accepted performance evidence.

The new shared truthiness fixture brings the corpus to 419. Strict fixture/parity
checks exposed an independent checker omission: success values were accepted
in Result returns but rejected in Result arguments. General assignability now
admits the success alternative in value contexts while preserving array and
callable invariance. The full checker suite and strict truthiness fixture pass.
Both full interpreter modes pass (tree walker 169.492 seconds; explicitly
selected bytecode 152.660 seconds). The first nominally bytecode-labelled run
actually used the default tree walker because the harness reads `-exec-mode`,
not an environment variable; retain that duplicate 169.595-second run without
claiming it as bytecode evidence. The full isolated JVM short suite passes in
326.570 seconds. The canonical audit passes 380/419: all preceding 418 inputs,
expectations and statuses match candidate9; the sole addition is truthiness.
Thirteen compile failures, ten unverified diagnostic cases, five output
mismatches and eleven unverified setup cases remain visible.

Twenty-three older JVM test files have separate static-source migrations under
review. Their outputs/assertions remain unchanged. Protect host extern bodies
as whole blocks when changing Able sources; placeholder names must have unique
terminators, since a prefix such as placeholder1 also matches placeholder10.
The failed first host migration is retained; the corrected draft leaves host
bodies byte-identical. Runtime-generated definitions must retain runtime checks
rather than being migrated as static code.

The supplemental benchmark keeps the existing native Go control byte-identical
and removes only the explicit `!` from a private lookup already returning
`!i64`. The caller still handles its Error with `or`. It is a separate valid-
program probe, not a replacement for the historical benchmark or its score.

Sources, overlays, reproduced builds, probes and failed drafts are under
`/var/tmp/able-graal-native-read-outcomes-*` and
`/var/tmp/able-graal-native-array-assignment-go-*`.

The validated candidate13 production and test-source changes are now selected
in the workspace, with every preceding workspace byte saved before mutation.
The working compiler also includes the corrected Go checker and native fallback
reference code; its independently reproduced SHA-256 is
`258a4589333c524984030e6ee2e42d30f5a9ac118c038032685b675043ad76c9`.
Only those three reference production files differ from the isolated closure.
The corrected reference compiler independently reproduces
`e37d5fe385df9028773a5d5f44e85ccfea43d4e10a29e85375a963c4721eb465`.
The full working-source JVM short suite passes in 280.739 seconds. Four
representative complete JAR entry maps match the isolated compiler exactly;
the working-source canonical audit has identical inputs/statuses. Vet and all
1,093 Unicode cases pass in the two reference modes and the working JVM.
The root wrapper retains its dated performance-ledger source-closure failure.

The working compiler's fresh canonical audit also passes 380/419 with identical
inputs/statuses to candidate13. Its prepared full warmed 60-workload controller
could not obtain sixty continuous idle seconds during the 120-second admission
period. No timing started and no new performance score is claimed. The observed
test process belongs to another project; it was left alone.

Candidate14 separately restores proven local String byte-size metadata through
ordinary outcomes, explicit propagation and handlers ending in an unconditional
raise. It stages source sizes before destination keys, keeps failed writes from
updating metadata and retains ordinary length evaluation for replacement-valued
handlers. Callable-pool resolution still precedes the intrinsic shortcut.
The compiler reproduces
`03c9c212429e976038454f4b89be9f7dca705d59bcf7cdbce54a91fc991fb8bb`.
Focused checks pass in 8.541 seconds, including disassembly proving eligible
programs avoid UTF-8 re-encoding and native array storage. Full JVM/canonical
checks pass (JVM short 346.447 seconds; 380/419 canonical, all 419 inputs and
statuses unchanged). The warmed paired diagnostic checks every checksum and
cohort independently: 30,000 excluded warmup and 3,000 timed checksums match.
Cached/preceding mean time is 0.635692x for text arrays and 0.282096x for wide
text arrays; every paired cohort improves. The corresponding exploratory
cached/Go means are 0.586192x and 0.313598x. This is explicitly unranked shared-
machine evidence, not an accepted performance window or a new 60-row score.
The candidate14 changes are selected, including the formatted regression file.
The working compiler matches both frozen candidate builds byte-for-byte at the
SHA-256 above; selected-source focused checks and candidate vet also pass.

A separate frozen dynamic callable probe exposes a remaining §6.10 gap:
`callbacks[index](argument())` inside a runtime-defined body is rejected at
installation. Both references execute the successful case, and evaluate the
argument before diagnosing a non-callable failed read. Their invalid-call
diagnostic also escapes an Able rescue. Any checked callable projection must
preserve argument evaluation order; review diagnostic versus raised-Error
behavior before treating this as a simple receiver cast. The probe and its
reference/JVM failures remain under `dynamic-callable-probe1`.

The corpus has 419 cases; historical 376/416 and 363/416 counts still describe
their original frozen compilers/libraries and inputs. Original sources and all
expectations remain preserved in their evidence snapshots. Keep historical benchmark sources/results
intact and establish valid-program compatibility and performance for the new
representation. Dynamic definitions require the runtime checks specified in
§6.10: do not classify every formerly accepted program as an invalid static
example without checking whether it runs in the dynamic realm. General dynamic
result/operator/callable dispatch remains relevant to this migration. Full v12
conformance and the universal 1.02 gate remain open.
