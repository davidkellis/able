# Able v12 Open Work

- Graal test-command adapter is applied; full v12/native-Go acceptance remains open.
  Fresh JVM 230 roots/108 subtests; shared Go 41/10; all 559 corpus outcomes preserved.
  Complete pipe: 1.564199x standalone native Go; <=1.02x remains unmet.
  Canonical Spec repeat/shuffle/parallel remain ineffective; all fields are forwarded.
  Selective-import Expectation.to checking remains a known gap; wildcard form works.
  Consumer dictionaries, nominal/callable ownership and application misses remain.
  Wider void/propagation questions remain explicit; virtual threads are preserved.
  Handoff: v12/design/graalvm-test-command.md.

- Complete concurrent/IO performance against handwritten native Go. The selected
  million-iteration Future/counter row qualifies at 0.936918x with all cohorts/upper
  interval and JIT windows passing. The 100000-iteration mean is 1.011850x but
  remains unqualified because two cohorts exceed 1.02x. Retain all cohorts and
  variable paired effects; do not infer universal speedup. Complete small-row
  stability and general append/copy/host/rendezvous costs. Application controls
  are unranked and do not refresh older buffered/rendezvous/pipe timing scopes.
  The preceding clean pipe baseline is 3.330562x with five clean JIT
  windows. Two bounds prototypes show uncertain gain and are withdrawn; prove
  actual element-loop/host marshalling costs next. Count-only attribution does
  not observe repeated partial-write copying. See
  `v12/design/graalvm-array-bounds-experiments.md`.
  A private Array construction phase is also withdrawn: 3.208835x native Go,
  uncertain paired gain and one regressing cohort. Its 85 prototype JVM roots,
  540 compatibility outcomes and ten strict diagnostics pass; actual code is
  unchanged. Fresh JFR confirms push is already inlined. Prove general source
  append/copy and host marshalling behavior before optimizing it; preserve
  actual callables, aliases, growth, partial failures and scheduler progress.
  See `v12/design/graalvm-private-array-phases.md`.
  Wider void-union/propagation/Error questions are unchanged.

- Nongeneric open interface members now retain producer-owned dictionaries,
  defaults and exact Self results. All 1,535 JVM roots and 529 strict shared
  fixtures in both Go modes pass. All 37 selected warmed native-Go rows qualify;
  full normative/application acceptance remains open. Dynamic imported interfaces,
  generic method values, inherited/anchored recursive and definition-target proofs,
  foreign caller graphs, runtime-only receiver specialization, Go alignment and
  concurrent/IO applications remain work. No wider void/union, propagation or
  field-collision policy was selected.
  Handoff: `v12/design/graalvm-open-interface-members.md`.

- Fixed generic completion arguments and canonical runtime type declarations now
  preserve Error identity, actual void, source shadows and Future status identity.
  All 32 selected warmed rows compare direct native Go sources and qualify on the
  recorded compiler. Full normative/application acceptance, opaque polymorphic
  schemes/captures and foreign graphs remain open. Go constructor/import and
  omission/error-boundary differences remain explicit. Handoff:
  `v12/design/graalvm-generic-completion-arguments.md`.

- Explicit generic nullable-tail calls and fixed argument conversions now have
  full JVM/frontend, strict shared fixture and parser coverage. Compact comparison
  syntax and generic calls are reconciled without changing AST structure. Complete
  opaque polymorphic schemes, captured generic callables, foreign executable/
  constructor graphs and normative/application acceptance. All 31 selected warmed
  rows qualify on the recorded compiler; broader workloads remain unqualified.
  Handoff: `v12/design/graalvm-explicit-generic-arguments-and-comparisons.md`.

- Align Go runtime/checker nullable omission and remaining raw slot diagnostics.
  Negative kernel slots now raise catchable Errors; the original partial-function and
  compact-parser failures remain retained historical controls. Keep nonnullable
  slot defaults/reads, signed argument validation and the existing void/Error/
  propagation questions open. Explicit generic !void Error admission and runtime
  type declaration ordering are corrected; broader constructor/import visibility
  remains under review. No wider coercion/prelude policy was chosen.

- Clarify §6.1.1 versus §5.2 for incompatible suffixed literals in typed patterns.
  `r := (x: i32 := 1_u64)` returns Error in the JVM and both unchecked Go modes;
  checked Go rejects first. The prior audit's mandatory-rejection diagnosis
  omitted §5.2's advisory-diagnostic rule. Explicit Graal `off|warn|strict`
  modes now have full regression coverage and ten exact strict diagnostic fixture checks.
  See `v12/design/graalvm-source-checking-modes.md`. A maintainer question is pending.

- Retained definition factories and original Error capabilities now cross
  producer-owned generic specialization. Canonical dynamic Array helpers retain
  void completion, payload identity and pending Future handles. Ordinary static-
  import generic owner dispatch on open receivers, opaque polymorphic schemes,
  additional capability/constructor graphs and literal/pattern checking reconciliation,
  normative review and broader
  applications remain open. No wider void/union rule was chosen.
  Handoff: `v12/design/graalvm-retained-definition-bindings.md`.

- Open native kernel Array members and bound values now preserve typed storage,
  receiver snapshots, scoped closed-receiver matching and caller-side spawn
  failures. Native receiver ownership and abrupt argument paths have coverage.
  Complete imported generic-owner methods on open receivers and the native
  generic/UFCS scope audit; the generic size<T> discrepancy remains explicit.
  Static polymorphic schemes in opaque fields, foreign graphs, normative review
  and broader applications remain open. No wider void/union or field-policy rule
  was chosen. Handoff: `v12/design/graalvm-dynamic-array-members.md`.

- Public dynamic receiver functions now preserve scoped/renamed calls, retained
  receivers, generic owners, mixed families and task result checks. Both Go modes
  preserve live publication and spawn snapshots. The remaining static polymorphic
  field scheme and imported generic-owner Array method gaps have retained valid failing sources.
  Review compact comparison parsing separately. The non-callable-field fallback
  question and wider void/union questions remain open; no broader rule was chosen.
  Full normative/application gates remain unfinished. Handoff: `v12/design/graalvm-dynamic-method-exports.md`.

- Explicit generic imported member spawns now preserve safe nil skipping,
  caller snapshots, contextual argument blocks and typed new-task results.
  Primitive result wrappers preserve only an already established pure-body proof;
  general tasks keep virtual threads. Both Go modes preserve wide spawn literals.
  Remaining callable/placeholder/Apply contexts, foreign graphs, full Value
  interchange, repeated-eval reuse and normative/application gates remain open.
  No broader void/union coercion rule was chosen. Handoff: `v12/design/graalvm-generic-member-spawn.md`.

- Retained imported native, generic and overloaded callable values now preserve
  dynamic storage, closure/return flow, live replacement and spawn snapshots.
  §13.5 static API restrictions and function-pattern matching remain unchanged.
  Full Value interchange, additional foreign proofs, repeated-eval reuse and
  normative/application qualification remain open. No broader void/union rule
  is chosen. Handoff: `v12/design/graalvm-retained-imported-callables.md`.

- Concrete dynamic overload families now publish through the ordinary matcher.
  Keep remaining member/placeholder callable families, generic/result contexts
  and the full normative/performance audit open. Result checks follow body
  effects; three older test oracles are corrected. No broader void/union rule
  changes. Handoff: `v12/design/graalvm-dynamic-concrete-overloads.md`.

- Imported spawn declaration snapshots and caller-side argument preparation now
  have JVM and shared Go regression coverage. General tasks retain virtual
  threads. Additional callable/proof graphs, normative review and broader
  concurrent/IO timing remain open. See
  `v12/design/graalvm-imported-spawn-capture.md`. No broader void/union rule changes.

- Runtime generic calls now specialize with semantic argument guards. Remaining
  member/placeholder callable contexts, additional foreign
  proof graphs and repeated-eval reuse remain open; see
  `v12/design/graalvm-imported-spawn-capture.md`. The full normative and warmed
  application gates remain unfinished. No broader void/union rule is chosen.

- Error-interface methods now survive retained open results; stored nominal
  fields retain precedence. Canonical Error view ownership preserves nominal
  sharing. The previous explicit-u64 IndexError return failure is a field
  conversion mismatch: §11.3 uses u64/u64, while canonical stdlib and ambient JVM
  declarations use i64/i64. Reconcile declarations, checkers and runtimes together.
  Audit remaining generic method/Apply targets and unresolved placeholder
  inference separately. Open member preparation now preserves field precedence,
  nil skipping and Future handles, including generic identity and spawn-block
  results; see v12/design/graalvm-open-member-spawn.md.
  Handoff: `v12/design/graalvm-open-error-members.md`.

- Dynamic errors retain canonical ParseError/Span identity, UTF-8 offsets and
  incomplete-input metadata. Single-segment relative def/eval routing now uses
  independent destination state. Qualified dynamic headers remain contradictory:
  §6.10 allows `package root.tools`, while §13.2 forbids dotted declarations.
  A maintainer question about a dynamic-only grammar exception is pending;
  current parser rejection is preserved. Do not silently choose either rule.
  See `v12/design/v12-open-semantics.md` for examples and proposed wording.
  Remaining generic callable exports, repeated-eval compilation reuse and full Value interchange
  remain open. Open retained results support checked native field mutation.
  Native Future status/value/cancel members now retain the handle before
  observation, including bound/safe calls and producer replacement. Complete
  contextual spawn-block inference without weakening Future argument invariance.
  Known/open indexed writes now return conversion mismatches without storing,
  preserve converted results/setter Errors and retain Future handles through !
  and or. Known contracts convert before address evaluation; open receivers retain
  raw values until their contract is known. Compound writes now preserve the final
  checked storage result. Remaining operator/union/context, direct reference
  fallback and declaration/inference cases need coverage.
  Ordinary argument/key/return/cast errors and operand/task exceptions stay raised.
  Checked structural projection returns outcomes directly; literal adoption and
  existing nominal marker paths remain. See
  v12/design/graalvm-indexed-assignment-stores.md.
  General union-with-void coercion, inferred/top-level propagation, and user
  Error implementations for nil/void remain open. These questions are not
  resolved by the completion API correction.
  Completed API correction and remaining questions: v12/design/completion-api-void.md.
  Open Error completion conversions now preserve failure/payload in !void and
  equivalent aliases/unions; other existing non-Error acceptance is unchanged.
  Handoff: v12/design/graalvm-channel-constructor-contexts.md.

This file is a forward-only index of unresolved v12 language decisions and
selected implementation gaps. Completed work belongs in `LOG.md`, `v12/LOG.md`,
the dated records under `v12/docs/perf-baselines/`, and the relevant design
notes.

An item listed here is not implementation authorization by itself. Select work
through `PLAN.md`, cite the canonical specification rule or obtain the missing
language decision, and add cross-runtime coverage where behavior is observable.

## Currently selected implementation gaps

- Complete remaining generic Apply contexts, unresolved open placeholder inference,
  explicit generic open targets, native
  constructor targets, remaining method/placeholder forms and unannotated spawn-block
  propagation inference. Kernel/primitive complete calls and imported bound or
  partial methods now preserve caller preparation. Canonical Channel/Mutex imports
  now retain declaration-backed ordinary, bound, safe and spawned members.
  Unimported legacy methods still need declaration/fallback coverage. Reconcile unimported legacy
  String counts/iterator elements with canonical u64/char/u8 signatures. Reconcile
  inferred/top-level propagation and dynamic failure-time enforcement under
  §6.10/§11.2.2. Explicit statically known propagation into void-only source
  functions is rejected. Newly created items are dynamically
  typed; successful paths alone do not settle the required check timing. Align the Go callback-placeholder
  builder with §7.6.3. §12.2.2's timing decision is resolved.
  Covered generic Apply value calls, partials, callback/result contexts and spawn
  now share ordinary method specialization. The existing shared explicit-generic
  widening rejection remains (i64 type argument with i32 argument), including
  ordinary functions and dot methods. Do not broaden that rule incidentally.
  Handoff: `v12/design/graalvm-channel-constructor-contexts.md`.

- Meet the warmed native-Go target across remaining workloads. Current rows:
  scoped_predicate 0.205824x (qualified); eager_operator_returns 0.079730x (qualified); call_operand_returns 0.079415x (qualified); open_callable_spawn 0.055978x (qualified); foreign_predicate 0.204747x (qualified); foreign_mixed_format 0.174884x (qualified). Historical qualifications and 132 checksum rows do not transfer.
  Full JVM 1339 roots/3265 passes, two skips; Go 3266 per mode/three skips. Corpus: 494/513
  keeps every earlier 512 source/oracle/status entry; 9 compile failures and 10 diagnostic
  qualifications remain. Complete 227-section normative review and application
  coverage. Auxiliary native AOT and wrapper outcomes remain separate.
  Handoff: `v12/design/graalvm-late-result-joins.md`.

- Complete remaining open/generic/member/index/placeholder/callback and repeated-eval
  contexts. Unconstrained imported results now retain their actual values through
  joins and safe callable fields. New open-result spawn blocks adopt a required
  Future payload contract; known payloads and existing handles retain invariance.
  These changes do not complete the general dynamic ABI or resolve the open
  union-with-void, inferred propagation, nil/void Error or qualified-header questions.

- Complete concurrent application performance and native-host progress beyond
  FileSystem/FileHandle. General Graal tasks use virtual threads; filesystem
  syscalls now park their caller on an IO-worker completion. Arbitrary host
  JNI/native blocking and other path/process/terminal services remain unverified.
  Preserve extern caller context and cancellation-as-request semantics. Extend
  beyond the qualified private scalar worker shape without weakening arithmetic
  or fairness.
  Handoff: `v12/design/graalvm-reduction-chunks.md` and
  `v12/design/graalvm-virtual-thread-io.md`.

- Complete remaining callback inference through generic Apply methods,
  generic/dependent interface statics, nested qualified paths, unknown receivers,
  arbitrary local flow and generic/partial contexts. Extend qualified Self to
  generic constrained constructor receivers, nontrailing holes, phantom owner
  arguments and inference from nonreceiver parameters. Concrete trailing-hole
  constructor receivers now preserve bound nominal prefixes and infer omitted
  interface arguments across the checker, both Go modes and the JVM. Complete
  copied type-definition flow, Go alias runtime lookup and namespace/coherence
  rules. Retain private Apply and singleton/constructor differences; source
  method generic arity and receiver proofs remain unchanged.
  Handoff: v12/design/graalvm-qualified-interface-checker.md.

- Review compact comparison/generic-argument disambiguation; retain the
  original unspaced-less-than source and syntax diagnostic.

- Extend late captured generic interface slots beyond closed forwarding defaults.
  Known requests before compilation retain defaults and private overrides; late
  closed defaults now use producer proof and original native receiver slots.
  Arbitrary overrides and declaration globals/helpers still require their
  original executable graph and live storage. Transport consumer constraint
  dictionaries, dependent obligations and nominal arguments. Complete remaining
  return/parameter/overload contexts without weakening invariant Future arguments.
  Handoff: `v12/design/graalvm-late-generic-defaults.md`.

- Complete retired executable/proof, Error/interface and declaration scope graphs
  after dynamic type replacement. Native struct and named-union storage, including
  recursive graphs and source-backed carriers, now pass checked extensions. The two Go
  modes retain undefined-global differences for newly defined source-backed
  functions, including preloaded variants. See
  `v12/design/graalvm-retired-unions.md`. Both Go modes also retain generic-union
  write, callable-result and failed-definition publication differences in the six
  original wider probes. Shared initialized locations, aliases,
  captured dictionaries and generators retain their existing common checks. Complete
  fully dynamic typing, generic exports, relative package routing and namespace
  interchange; retain Go private-import and method replacement differences.
  Align Go Future !T propagation with §12.3 and retain result validation ordering.
  Complete unknown-receiver method/UFCS invocation, general simple indexed writes,
  runtime-dependent operator and Index/Apply overload selection, remaining
  comparison contexts and broad dynamic typing. Stored reads, nominal arithmetic/unary
  operators and comparisons, indexed compound updates and callable values use native
  producer bridges. Retain Go parameter-check, complete function-pattern and
  combined protocol lookup
  differences alongside Future value-view differences.
  Align Go Future comparison value views with §12.3 (retained false/eq diagnostic).
  Handoff: `v12/design/graalvm-dynamic-local-bindings.md`.
  Known native UFCS targets remain available when no stored field is present.
  Stored callable fields now support direct open calls and safe argument skips.
  Complete runtime-polymorphic overload/generic values, live function references
  and remaining call-completion contexts. Preserve native non-generic partials,
  final-nullable defaults and required-type Future projection. Complete
  fully open helper consumers and runtime-dependent result types. Checked
  nongeneric native results now relink. Complete contextual factories and open
  typed patterns; retain the
  argument-order question, failed-definition publication, private recovery and
  numeric/Future cast reference differences.
  Retain heterogeneous PartialEq/PartialOrd, nil-contract and literal-context
  reference differences. Generic comparison proofs, erased receivers and more
  complex outcome/Future comparison contexts remain unverified.
  Fix the parser grouping of a semicolon followed by an anonymous function:
  `offset := self.value + rhs; fn(x:i64)->i64 {x+offset}` is currently
  interpreted as a call on the preceding binary expression. Explicit return
  avoids the parser failure; the failing source remains retained.
  Review the unspaced `union Choice T=T|bool` parser probe. Both JVM compiler
  checkpoints reject it; the spaced form passes the retained UFCS comparison.
  Keep Go dynamic operator recovery/conversion and cross-package protocol
  lookup differences, including distinct local Add declarations, visible.
  Resolve §14.1.1 conversion-before-address wording for dynamically chosen
  simple-write destinations whose element type is unknown until the receiver
  runs. A dynamic-only ordering exception is proposed, not yet adopted.
  Broaden guarded indexed loops beyond the checked small signed-i64/key shapes
  and qualify the remaining workloads. Handoff:
  `v12/design/graalvm-guarded-index-loops.md`.

- Complete remaining mutable nominal representation conversions, equivalent
  callable generic/overloaded contexts and dynamic publication. Canonical
  callable interfaces now preserve generic record/array aliases, nested sums,
  outcomes, partials, captures and private implementation isolation. All full
  JVM/strict Go suites, the shared 62-line fixture and 84 checksum smokes pass;
  201 inputs retain all preceding 199. Keep the exact static Go destructuring
  checker failure and earlier callback-pattern differences visible. Full v12
  and universal speed remain unmet. Handoff:
  `v12/design/graalvm-canonical-callable-abi.md`.

- Review remaining omitted-parameter and body-driven callable inference contexts,
  the annotation wording in §7.1.1, explicit owner/method factory arguments,
  `Self` construction and namespace selection. Keep the extra Go reference
  failures and nonnormative Future formatting differences separate from common
  semantic fixtures. Handoff: `v12/design/graalvm-method-parameter-inference.md`.

- Complete shared storage for remaining initial carriers, named union identity,
  polymorphic callable families, growing cycles and unsuffixed mixed-width literal
  adoption. Future/interface/monomorphic-function initial values and common-input
  callable return alternatives now pass captured static/dynamic checks. Complete
  heterogeneous input/partial contexts and joined captured proofs. Preserve Go
  Future/function pattern-shape differences and indirect callee mutation gaps.
  Handoff: `v12/design/graalvm-shared-handle-storage.md`.

- Complete JVM method splitting, constant-pool/name limits and general resource
  diagnostics beyond code/local/stack checks. Complete source lines and cached
  large literals now pass shared Go/JVM checks and independent content digests.
  Preserve the original failures, no-preload reference gap and 189 pinned inputs.
  Handoff: `v12/design/graalvm-large-literals.md`.

- Complete representative native-speed coverage beyond individually qualified
  rows. Existing interface-pattern and explicit-adapter misses now average
  0.920728x/0.899741x Go; the foreign control averages 0.624396x. All selected
  cohorts and upper intervals meet 1.02. All 195 inputs remain unchanged.
  Other qualifications and misses retain their compiler scopes. Full v12 and
  universal speed remain unmet. Handoff: `v12/design/graalvm-interface-pattern-alias-checks.md`.

- Review the compact `while index<3` parser ambiguity, Go typed Array f64
  element conversion, named division-error matching and the retained dynamic
  literal-context/protocol-identity gaps. Spaced comparisons and wildcard
  handlers isolate storage probes without establishing those missing behaviors.
  Exact failed drafts remain with the region-local checkpoint.

- Complete general captured/control-flow storage beyond literal writes, callable
  schemes, first-use generic proofs, nominal conversion and namespace publication.
  Post-conversion assignment values now pass full strict Go/JVM checks, exact
  width/view/guard controls and 73 checksum smokes. Fresh compatibility is
  412/445 with all preceding 442 inputs/oracles/statuses unchanged. The user chose
  conversions before both storage and the assignment result; destructuring keeps
  its aggregate. Preserve unresolved normative and speed gates. Handoff:
  `v12/design/graalvm-assignment-conversions.md`.

- Complete qualified native-speed coverage without weakening numeric semantics.
  Four float-conversion variants remain unselected after interrupted/failed
  admission and an unranked concurrent diagnostic. Those trials restored their
  preceding JVM artifact; a new integer/floating boundary test passes on it.
  Preserve all 179 benchmark inputs and every earlier miss. Handoff:
  `v12/design/graalvm-float-conversion-trials.md`.

- Review deferred implicit access and shorthand receiver storage under §7.6.1.
  Explicit named-parameter rebinding now follows current lexical storage in both
  Go modes, including aliasing, shadowing and captured writes. Full strict Go,
  checker/parser/AST and vet checks pass. The JVM artifact is unchanged and its
  existing full suite and 73 smokes retain that identity; the new fixture passes.
  Compatibility extends to 407/440 through 439 unchanged qualified inputs and
  one fresh execution. Full v12 and warmed 1.02 remain unmet. Handoff:
  `v12/design/graalvm-implicit-parameter-storage.md`.

- Complete local type changes across captures and control-flow joins, and
  heterogeneous callable schemes. Proven-safe root-sequence versions now retain
  each early return's visible bindings during inferred return typing. Focused
  checks, full JVM short (502.597s), scoped vet and 73 checksum smokes pass;
  all 179 inputs are unchanged. Fresh compatibility remains 407/440 with every
  prior source/oracle/status unchanged. Exact and recursive comparisons agree
  across all runtimes for corrected paths. Three captured/conditional probes
  remain unsupported. No complete selected performance gate exists. Handoff:
  `v12/design/graalvm-return-binding-versions.md`.

- Complete distinct-representation conversion and runtime declaration identity
  behind §6.10 `dyn.as_interface`, checked first-use generic slots/proofs,
  namespace lifetime and atomic publication. Entry/import identities, matching
  nominal arguments/results and separately published dictionaries now work;
  typed and erased assumptions invalidate without changing captured views.
  Full JVM/strict Go suites and scoped vet pass. Compatibility is 403/438 with
  all prior 435 sources/oracles/statuses unchanged; original probes pass 18/18,
  boundary probes 19/21. All 72 smokes pass with 174 inputs, retaining all prior
  169. Two focused attempts fail quiet admission without timing; the separate
  warmed diagnostic is unranked. No historical score transfers. Full v12 and
  universal warmed 1.02 remain unmet; keep the 227-heading review and all
  compatibility/performance gaps open. Handoff:
  `v12/design/graalvm-shared-nominal-abi.md`.

- Complete heterogeneous callable/value/union/arity dispatch, dynamic nominal
  interchange, namespace/protocol scope, remaining compatibility failures and
  the 227-heading normative review. Checked erased field reads cover nullable/
  Future/union receivers and logical typed patterns. Fresh nil snapshots reduce
  escaping carriers; cache/truth/pattern trials remain unselected. Both Go modes
  clean up terminal await errors and publish serial task context once.
  Full JVM/strict Go suites, checker/vet, Unicode and targeted race checks pass;
  native results retain identical runtime/test/fixture inputs. Compatibility is
  397/432 with all 430 prior sources/oracles/statuses intact. All 69 checksum
  smokes pass with 161 inputs. Exact-source Go probes pass 35/40; member Error,
  narrowing and Display reference gaps remain. Keep atomic multi-arm fairness,
  static Array lookup and general dynamic ABI work open. The final 69-workload window fails quiet admission without measurement.
  Full v12 and universal warmed 1.02 remain unmet. Handoff:
  `v12/design/graalvm-dynamic-open-fields-and-await-cleanup.md`.

- Complete generic callable families, heterogeneous value/union/arity dispatch,
  dynamic nominal interchange and protocol/namespace scope. Wrapped Apply objects
  now retain field priority, including Error implementations, interface payloads,
  generic owners, partials and captured targets. Both Go references bind Apply
  before arguments. Shared match frames and early generic interface signature
  publication have independent regressions. Fresh JVM/strict Go suites,
  checker/vet and Unicode pass. Compatibility is 394/429 with all 428 preceding
  sources/oracles/statuses preserved. All 32 new CLI probes and 66 checksum
  smokes pass, with 149 unchanged benchmark inputs and three appended inputs.
  Two existing Future tests use distinct gates with unchanged output after
  reproducing the original race on the old compiler. Preserve the separate
  namespace-local Apply and missing canonical-import preload probes. Full v12
  and universal warmed 1.02 remain unmet. The full 66-workload timing plan fails
  quiet admission without measurement; the new row's separate 0.120053x Go
  five-cohort diagnostic is unranked. Handoff:
  `v12/design/graalvm-wrapped-apply-fields.md`.

- Complete general runtime callable-family/Apply/union/arity dispatch and
  nominal/value interchange. Wrapped ordinary function fields now take priority
  over colliding methods/UFCS with a common signature; argument mutation,
  partial capture and returned/raised Error behavior have shared coverage.
  Bytecode fallback capture and lexical lookup match both reference modes,
  retaining canonical fast paths. Fresh full JVM/strict Go suites, checker/vet
  and Unicode pass. Compatibility is 393/428 with all 427 preceding sources,
  oracles and statuses preserved. All 36 new Go CLI probes and 65 checksum
  smokes pass, with 146 unchanged benchmark inputs and three appended inputs.
  One legacy wrong JVM oracle migrates with unchanged source and four reference
  runs. Keep the separate non-callable-field fallback decision open; no new
  decision was needed for actual callable priority. The full 65-workload warmed
  plan fails quiet admission without measurement. Full v12 and universal warmed
  1.02 remain unproven. Handoff:
  `v12/design/graalvm-wrapped-field-priority.md`.

- Trace direct array literal method registration/visibility in whole-program
  checking, preserving the remaining size-method diagnostic in both Go modes.
  The annotated Array probe silently returns Unknown without method selection;
  its success is not evidence that lookup works. Preserve this observation and
  explicit kernel import probes rather than inventing global method visibility.
  Safe captured callables, immediate calls, residual partials and nullable
  chaining now follow §6.3.4. Exact-source replay passes 54/56 static and 56/56
  runtime-defined executions, adding twenty static passes. Fresh full JVM and
  strict Go suites, checker/vet and Unicode pass. Compatibility is 392/427,
  preserving all old sources/oracles/statuses; all 64 checksum smokes pass with
  146 unchanged inputs. The full warmed window checks 640,000 warmup / 113,000
  timed results but is unqualified after unrelated activity; raw 57/64 is
  diagnostic only. Full v12 and
  universal 1.02 remain open. No new language decision is needed. Handoff:
  `v12/design/graalvm-safe-member-typechecking.md`.

- Complete general runtime callable/value/union/arity dispatch and nominal
  interchange under section 6.10, plus remaining static-checker omissions.
  Non-colliding stored callable fields now retain checked invocation, snapshots,
  partial application and generic families. Safe field calls now skip arguments
  on nil receivers and retain void/Result values through ordinary call lowering.
  Composite compatibility is 389/424, combining prior records from the same
  compiler with the new or case. All 423 preceding exec sources/oracles remain, and two AST
  migrations reflect the accepted returned-values-only rule.
  Full JVM, strict Go modes, checker/vet and Unicode pass; all 63 checksum smokes
  pass. The newer wrapped-field checkpoint above covers ordinary function
  collisions; the newer Apply checkpoint covers common-signature objects.
  Complete broader callable families, unions and differing signatures.
  Actual callable-field priority is already specified; the pending non-callable
  fallback question is separate.
  Go failed indexed receivers still need inspectable errors and evaluation-order
  parity. The new field diagnostic is unranked; full v12/native performance
  remains unproven. Handoff: `v12/design/graalvm-or-returned-values.md`.
  Preserve the earlier indexed-outcome/callable records, four fixture migrations
  with unchanged oracles, root ledger failure, unverified setup/diagnostic cases
  and scheduler-order fixture limits. Their evidence remains in
  `v12/design/graalvm-native-index-outcome-values.md` and
  `v12/design/graalvm-dynamic-indexed-callables.md`.

- Complete local overload declarations, overloaded values, mutable callable
  alias identity, dynamic/nominal ABI, erased evidence and eval/host/async gaps.
  Local recursive result components, finite private callable dispatch and
  paired private integer reductions now
  have focused/shared coverage. The float-result guard checkpoint preserves all
  416 inputs/oracles/passes at 376/416 current-library and 363/416 older-library
  compatibility. A fresh quiet full window passes 56/60 with four misses, every
  600,000 warmup / 109,000 sample checksum valid, and all 134 preceding inputs,
  native controls and windows unchanged. The remaining means are float
  arithmetic 1.073731x, spawn handoff 1.194770x, recursive quicksort 1.213325x and
  await 1.022657x Go. Full v12 and the universal native limit remain unmet. See
  `v12/docs/perf-baselines/2026-10-29-graal-float-result-guards.md`.
  Preserve the repeated cancellation failure, public String iterator decision,
  full 227-heading normative review, and checker limits: local result publication
  is not a recursive constraint solver. The typed-binding probe is retained with
  its corrected interpretation as a runtime assertion.
  Handoff: `v12/design/graalvm-local-recursive-results-and-finite-callables.md`.
  Evidence: `v12/docs/perf-baselines/2026-10-29-graal-recursive-results.md`.

  Measurement supplement: `v12/docs/perf-baselines/2026-10-29-graal-steady-warmup.md`.
  Interface-overload experiments remain unselected: sections 7.7/10.2.5
  require one signature per interface method name. Unused generic interfaces
  now receive declaration-time name checks; preserve the legacy fixture/oracles.

  Declaration check and correction: `v12/docs/perf-baselines/2026-10-29-graal-interface-method-contract.md`.

- Reconcile the reference implicit pipe receiver extension with section 7.6.1.
  The unchanged 06_01 fixture uses #inc inside parameterless main, which the
  normative first-parameter rule rejects. Both checked Go modes accept it; the
  JVM rejects it. Preserve the explicit probe and every legacy fixture input;
  do not count this as missing JVM lowering without a language decision.

- Reconcile Go UFCS resolution with sections 7.7/9.4: the explicit-u8 probe
  selects the generic interface in both checked Go modes (0), while the JVM
  selects the specified non-generic free function (1). The unsuffixed version
  separately fails Go array-literal return-context checking. Preserve both
  probes and the documented unit/shared test-wrapper correction; do not report checked parity.

- Reconcile reference runtime lookup for fixed type-alias constructors: the
  isolated IntTag {} probe is accepted by checked Go typechecking but fails
  both runtime modes; the equivalent Tag i32 {} construction works. Preserve
  the probe and distinguish type-position aliases from value-name lookup.

- Reconcile reference checking of an empty OverflowError struct pattern against
  Error with the accepted equivalent typed pattern. The guarded reduction
  examples retain concrete typed error checks across all three checked CLIs.

- Reconcile reference dynamic-boundary enforcement with section 6.10. Both
  checked Go modes accept some narrowing/sign conversions when a value fits,
  and some parameter/return mismatches bypass Able rescue as fatal host
  diagnostics. Positive exact-type and widening probes agree with the JVM;
  negative probes are differences, not parity passes. Preserve the normative
  no-narrowing boundary rule and ensure ordinary Error handling.

- Complete remaining host/async and platform boundaries. Canonical Java
  filesystem/temp/process/terminal adapters now pass focused shared/JVM checks,
  including exact exit/signal status, file flags and real PTY restoration.
  Current conformance is 348/394; compiler-only conformance is 340/394, with all
  392 preceding inputs and 340 passes preserved. Preserve source separation
  and every performance miss. Complete constructor aliases,
  static methods, existential/coherence cases and reference Self-application
  checking, general dynamic/erased values and concurrency/IO handle boundaries.
  General outcome equality and closure declaration context have targeted tests.
  Finish the 18 remaining compile failures, seven output mismatches,
  diagnostic/setup verification and the 227-heading normative review. Full v12
  and universal warmed 1.02x native Go remain unmet. See
  `v12/design/graalvm-filesystem-process-terminal.md` for current checks and timings.

- Raw Channel/Mutex operations and await helpers pass shared/JVM checks with
  semantic payload transport, guarded contexts and runtime-loaded registry
  identity. Canonical conformance is 334/390: all 389 preceding inputs and 331
  passes remain. Complete canonical concurrency error payloads, typed/raw handle
  interchange, host IO/adapters, the 28 compile failures, seven output mismatches
  and diagnostic/setup verification. General erased calls and interface proofs
  remain partial. Preserve the rejected verifier/ABI candidate and legacy
  receiver/handle/reference findings. JVM short/vet, both full strict Go packages
  and both checked CLIs pass; the root ledger failure persists. The final quiet
  window passes 30/49 with nineteen misses; raw channel transport is 1.005797x
  Go. All 106,000 excluded warmup / 98,000 timed checksums match. Retain every
  whole trial and cohort; full v12, the 227-heading review and universal 1.02
  remain unmet. Handoff: `v12/design/graalvm-raw-kernel-sync.md`.

- Forward factory, match and kernel argument contexts now pass shared/JVM
  checks, preserving exact resolved types and condition/argument scope.
  Canonical conformance is 320/381, with all 380 preceding inputs and 317
  preceding passes preserved. Complete the 35 compile gaps, diagnostic/setup
  checks, output mismatches and 227-heading normative review. Keep the rejected
  body-to-guard context candidate and whole timing window, plus the isolated Go
  alias-qualifier failure. JVM short/vet, native parity table, matching rebuild
  and both full strict Go packages pass; root wrapper retains its ledger
  failure. Final warmed timing passes 26/46, twenty misses; all 100,000 excluded
  warmup / 95,000 timed checksums match. Await's primary 1.029931x miss remains
  counted. Full v12 and universal 1.02 are unmet. See
  `v12/design/graalvm-forward-factory-contexts.md`.

- Guarded mutable optionals and nil-eliminating matches now refine safely
  across ordinary writes/loop backedges, and optional-alias inference defers
  missing evidence from nil. Canonical conformance is 317/380, preserving all
  379 preceding inputs and all 314 preceding passes. Complete broader optional/
  union contexts, 37 compile gaps, diagnostic/setup checks, output mismatches
  and the normative inventory. Keep unguarded nil propagation constrained by
  section 11.2.2. JVM short/vet,
  matching source rebuild and both full strict Go packages pass; root wrapper
  retains its ledger failure. Fresh warmed timing passes 27/46, nineteen misses;
  all 100,000 warmup / 95,000 timed checksums match. Keep the rejected overbroad
  capture candidate and its separate window. Full v12 and universal 1.02 remain
  unmet. See `v12/design/graalvm-mutable-optional-flow.md`.

- Kernel Array metadata reads and shared optional-field stack joins now pass
  JVM/shared checks. Canonical conformance is 314/379; all 378 preceding inputs
  and every preceding pass are preserved. Complete metadata writes, raw handles,
  slot defaults and general optional/union projections. Keep Go's user-Array
  name and constructor-alias findings open. Thirty-nine compile errors, all
  diagnostic/setup/output failures and the 227-heading review remain. Fresh
  timing passes 27/46; nineteen misses remain, with all 100,000 warmup / 95,000
  timed checksums matching. See `v12/design/graalvm-array-metadata-fields.md`.

- Refutable-assignment planning now preserves runtime mismatch, RHS effects,
  atomic commit and undefined captured storage under §§5.2.7/5.3. Canonical
  conformance is 311/378, preserving all 376 preceding inputs and all preceding
  passes. Complete general failed-binding type inference and primitive/union
  subject patterns; 41 compile failures, diagnostics/setup/output failures and
  the 227-heading review remain. Full v12 and universal 1.02 are unmet. See
  `v12/design/graalvm-refutable-assignment-planning.md`.
  The accepted warmed window passes 27/46; nineteen misses remain. Every
  100,000 warmup / 95,000 timed checksum matches. The numeric-context and
  unsupported-domain proof candidates remain rejected evidence.
- Review new reference findings: both Go modes ignore a separate struct field
  TypeAnnotation in the tested assignment shape, while an explicit parenthesized
  TypedPattern guards correctly. Go also lets undefined-name errors escape
  rescue while JVM catches them. Shared tests cover the common fatal read;
  these parity gaps are unresolved, not silently declared equivalent.
  Go also defaults the tested unsuffixed literal to i32 before write/return
  context, producing overflow even with a write annotation. Keep the explicitly
  suffixed shared cases and JVM ordinary/failed-binding context regression;
  do not count the Go context gap as fixed.

- Source-backed dynamic function calls and package lookup now use the canonical
  runtime resolver, retain entry context and publish direct typed targets.
  Complete namespace values, nominal/numeric semantic ABI, generic exports,
  initializer reentrancy/concurrent cycles and loader ownership/deployment.
  Canonical conformance is 306/375; 43 compile failures, diagnostics/setup and
  227-heading normative review remain. Primary warmed score is 25/46, including
  await's 1.020034x miss and both scalar misses. All checksums match. Keep the
  separate paired await repeat and earlier failed candidates. See
  `v12/design/graalvm-source-backed-dynamic-packages.md`.

- Primitive dynamic calls now preserve String/bool/f32/f64 arguments and typed
  results; direct print/interpolation and discard consumers relink on return
  changes. Canonical conformance is 304/374 with 43 compile failures and all
  preceding inputs/passes preserved. Complete general dynamic values, numeric
  semantic metadata, nominal identities and source-backed dynimport. Keep
  diagnostic/setup failures and normative review open. Fresh warmed evidence
  passes 26/44 unchanged pilots; the new mixed-scalar row misses at 1.511008x Go,
  for 26/45 overall. All checksums match. See
  `v12/design/graalvm-dynamic-scalar-boundaries.md`.

- The preceding integer-array checkpoint passed 26/44 warmed rows; 18 missed
  1.02, while all compile and all checksums match. Canonical conformance remains
  302/373 with 46 compile failures and full normative review open. Preserve
  the two array gains and every failed earlier runner attempt. Continue the
  dynamic value ABI, host/runtime boundaries and measured misses. General
  CLI/Graal module-environment kernel discovery is fixed; audit the native Go
  compiler's separate generated discovery helper when extending its dynamic
  imports. Direct out-of-range Go f64-to-i64 conversion
  also remains incorrect even though corrected math helpers avoid that cast.
  See `v12/design/graalvm-affine-local-arrays.md` and
  `v12/design/graalvm-float-casts-and-math.md`.

- The corrected canonical math root passes 302/373 JVM fixtures; 46 compile
  failures, dynamic value ABI and full normative review remain. Direct checked
  f32-to-i64 conversion improves the weighted float pilot to 1.190569x Go,
  still above 1.02. All 44 unchanged pilot workloads are being measured with
  the same compiler. The new canonical math boundaries pass both strict Go
  suites and standalone tree/bytecode/AOT/JVM checks. Broader external test
  discovery retains existing checker failures. See
  `v12/design/graalvm-float-casts-and-math.md`.

- Numeric context coverage now includes direct integer-to-f32 rounding,
  negative zero, generic/optional/union results and checked bytecode admission.
  Native Go AOT now passes the same fixture after general unary-receiver
  grouping and floating negation fixes. JVM conformance is 301/373 canonical;
  47 compile failures remain. The separately counted weighted float pilot
  misses 1.02 at 1.377947x Go. See
  `v12/design/graalvm-float-literal-contexts.md`.

- Broader shared checker/runtime pattern gaps remain: the extended nested
  Result probe emits struct-pattern and argument-membership diagnostics, and
  both Go runtimes lose union-method access through a whole typed union pattern.
  General JVM nested outcome matching and conservative checker catchall facts
  now have shared coverage; see `v12/design/graalvm-nested-outcome-patterns.md`.

- Canonical Await imports, source/native selection and Channel iteration have
  JVM coverage; the operand grammar and shared Go fixture checks remain green.
  Readiness and channel storage optimization reaches 1.002014x and 0.980299x Go
  in two long await-pilot windows. JVM checks pass; fresh handoff
  still misses at 1.753368x Go. The source/artifact checkpoint is retained; continue
  runtime and ABI coverage. Current pattern retiming misses the second await
  window at 1.033310x, String at 1.910342x and handoff at 1.850469x. Remaining full-spec review and all
  other workload targets stay open. See `v12/design/graalvm-await-readiness.md`;
  the earlier prototype-import timing is not canonical API evidence.

- Equivalent rank-1 polymorphic closure values now pass JVM/shared checks
  across reassignment, branch joins, arrays and generic callbacks. Complete
  dependent closure constraints, general inferred schemes and broader
  definition contexts. The new fixture also corrects bytecode capture analysis
  for plain and compound assignments to enclosing bindings. Conformance is
  258/370 selected and 294/370 canonical with no preceding input/pass changes.
  Fresh warmed means are 0.269916x native Go for the new runtime-selected
  closure workload and 1.147952x for simple generic closures; the latter and
  the historical unchanged String workload still miss 1.02. Native AOT rejects
  the new callback result context; preserve earlier failures too. Full v12 and
  universal 1.02 remain open. See
  `v12/design/graalvm-polymorphic-closure-values.md`.

- Productive recursive results and proven discarded nil/void result entries pass
  JVM/shared checks; complete pattern/handler and dependent seed contexts, then
  broader callable inference. Conformance at that checkpoint is
  254/367 selected and 290/367 canonical, without changed previous inputs or
  regressed passes. Native Go AOT still rejects the new inferred callable result.
  The new sorting pilot is 1.285328x native Go after a 2.96% mean-time reduction;
  platform allocations fall from 1,205.136 to 552 bytes/sort. Prior 39 program
  entries remain identical and their timings are historical. Full v12 and
  universal 1.02 remain open. See `v12/design/graalvm-recursive-results.md`.

- Dynamic package lookup, scoped/module imports and recoverable definition/link
  errors now have shared/JVM coverage. Complete the general dynamic value ABI,
  compiled-backed namespaces, wildcard imports, relative eval/definition routing,
  host bindings and canonical nominal Error identity across loaders. Native Go
  AOT fails the new fixture's formatting and returned-closure import scope.
  Resolve §6.10's `def -> !nil` against nil propagation and the Go runtimes'
  void success value; the maintainer has been asked about `!void`. See
  `v12/design/graalvm-dynamic-package-boundaries.md`. Full v12 and universal
  warmed 1.02 remain unestablished. Correctness checks pass with selected
  conformance 252/366 and canonical 288/366, preserving all preceding inputs and
  passes. The fresh warmed gate remains 14/39, with 25 misses; the paired
  preceding compiler also passes 14. All measurements and handoff variability
  are retained. The normative spec and JVM success result are unchanged.

- Compact primitive integer Array storage and byte-backed UTF-8 bridges pass
  the preceding JVM/shared correctness checks. That checkpoint's warmed gate is 14/39,
  with String at 2.080073x Go; see
  `v12/design/graalvm-primitive-integer-array-storage.md`. Raw
  sparse/out-of-range integer slots still produce zero in the JVM and nil in
  both Go interpreters. Preserve that probe and the Go signed-minimum literal
  failures; resolve their kernel/value and numeric-contract implications.

- Parameterized interface joins now preserve common argument proofs and opaque
  guarantees for differing captured choices, including inherited obligations.
  See `v12/design/graalvm-interface-argument-joins.md`. Complete runtime proof
  dispatch for returned raw values, dependent contexts, backward inference and
  PersistentQueue/List. Both Go private-proof gaps remain; the new shared join
  fixture prints only one of eight expected lines under native Go AOT with
  fallbacks disabled. Preserve it and the earlier qualified-call omission.
  That join checkpoint passed 250/364 and 286/364; see the newer primitive
  storage result above. Full v12/universal 1.02 remain open.

- Complete iterator-only map spreads, broader map inference/partial contexts
  and nominal capability capture. Both Go modes lose private Hash on populated
  private-key maps; unconstrained JVM raw lookup still loses that proof.
  General dynamic value/type ABI, propagation, host/IO and exposed handle roots
  remain open. The earlier map checkpoint is
  `v12/design/graalvm-explicit-map-types.md`.

- Primitive String identity and tested immutable snapshots work on JVM. Complete
  String method visibility/count widths and Go reference immutability: both Go
  modes still expose shared mutable canonical String bytes. The earlier boundary
  checkpoint is `v12/design/graalvm-primitive-string-boundary.md`.

- The approved inherent/interface tie rule is implemented for tested calls;
  finish Go constrained-interface specificity and remaining generic contexts.
  `v12/design/graalvm-method-contexts-and-ties.md` retains the prior checkpoint.

- Shorthand outcomes now convert to explicit generic unions through shared
  assignability/coercion; incompatible return payloads and non-Error failures
  are rejected, and overlapping concrete Error result patterns preserve identity.
  See `v12/design/graalvm-outcome-union-bootstrap.md`. Complete general outcome
  composition/truthiness and source/kernel representation; the newer tie rule
  resolves the canonical Array.get selection barrier. Keep the selected-cache
  (198/327) and canonical-workspace (199/327) matrices distinct. Warmed performance
  passes 15/33; full v12 and universal 1.02 remain unmet.

- Tested generic result contexts now cover explicit/implicit returns, nested
  calls, literals, callbacks, branches, closures, result-only parameters and
  callable values through shared nominal specialization. See
  `v12/design/graalvm-generic-result-contexts.md`. Complete method result inference
  and all subject/receiver/operand, partial and flow/coherence contexts. The Go
  reference still constructs Parcel<i32> for unsuffixed nonempty byte-array
  arguments despite a Parcel<u8> result context; its failed probes remain explicit.
  That checkpoint passed 197/326 and 15/32; see the newer bootstrap result above.

- Repeated/diamond imports now preserve declaration identity; source wildcard
  exports use a separate JVM public namespace, and both Go modes deduplicate
  repeated functions/named implementations. See
  `v12/design/graalvm-module-reexports.md`. Complete remaining namespace/local
  import and collision/visibility cases, canonical kernel/stdlib identity and
  dynamic ABI shapes. Qualified generic annotations through a re-exported module
  remain a Go reference limitation; failed-binding member reads now diagnose the
  undefined variable instead of panicking in bytecode. The current corpus is 195/325 and the warmed
  native gate 15/31; full v12 and universal 1.02 remain unmet.

- Declaration-scoped generic interface signatures/default results and typed
  Index reads/writes have JVM/shared coverage. Single-location protocol writes
  now return the RHS on setter success or the setter Error, matching both Go
  modes and the clarified sections 5.3/14.1.1. Complete compound indexed
  updates, native-array outcome interoperability and all generic/callable
  contexts. Caller-private default-method constraints remain a Go reference
  limitation; setup fixtures remain explicitly unverified in the JVM corpus.
- Complete dependent bounds on generic methods and generic closures. Named
  functions support self/forward/where constraints with declaration-owned
  type names and caller-owned evidence. The Go typechecker now predeclares
  all binders, but its unchecked runtime constraint/overload paths still have
  concrete-interface-argument and multiple-instance gaps. Keep the stronger
  JVM tests and failed Go reproducers; see the Ratio/reduction design note.
- The active GraalVM implementation is partial. Complete its v12 coverage
  inventory, remaining declaration
  and flow/contextual type rules, remaining numeric contexts/helpers and wide storage,
  operations, dynamic namespace/value
  interoperability and recoverable errors, and stdlib/kernel/concurrency
  behavior through `v12/design/graalvm-implementation-plan.md` and `PLAN.md`.
  These are implementation gaps, not changes to the language contract.
- Standalone typed assertions and exact union inference now have shared/JVM
  coverage (`v12/design/graalvm-typed-assignments.md`). Finish all nested,
  contextual and generic pattern paths, union-target interface upcasts, and
  normative review of undefined-binding diagnostics/catchability. Go undefined
  lookup still escapes `rescue` as a runtime diagnostic; JVM guarded reads raise
  a language Error. Do not infer complete parity from successful binding cases.
- Union-target interface selection and declared Self carriers now have JVM/shared
  coverage (`v12/design/graalvm-union-interface-targets.md`). Complete union and
  interface composition, constraints/coherence, fully qualified dispatch and
  static-only bound values. The Go reference rejects conversion from a captured
  Name view to a trait implemented for Name | i32; that case remains a JVM
  expected-output check and an explicit reference limitation.
- Explicit named dictionaries, imports, defaults and typed callable paths now have
  JVM/shared coverage (`v12/design/graalvm-named-implementations.md`). Finish
  constructor/HKT targets, generic statics, incomplete generic partial contexts,
  first-class namespaces and all import/coherence combinations. The corpus is
  183/320 and the warmed native gate 14/26; full v12 and the 1.02 goal remain open.
- Qualified concrete/captured calls, concrete Self callable values and defaults,
  and common-carrier composite dictionaries now have JVM/shared coverage
  (`v12/design/graalvm-interface-calls.md`). Finish mixed-carrier/interface-valued
  intersections, remaining inherited delegation and all proof/coherence
  paths. Go reference qualification now preserves inherited signatures and Self
  views; competing producer-private/consumer-public scope remains a reference gap.
  That checkpoint passed 186/321 and 15/27 native gates; full v12 remains incomplete.
- Typed arithmetic/bitwise/comparison protocols, inherited slots, nominal compound
  updates, callable operands, Display and unit returns now have JVM/shared coverage
  (`v12/design/graalvm-operator-protocols.md`). Finish Index/IndexMut and remaining
  contextual/generic protocol paths. That checkpoint passed 189/322; warmed native gate:
  15/28. The new operator row is 1.213319x Go despite inlined calls. Profile its
  residual costs while preserving overflow/error and aliasing semantics.
- Order-independent concrete implementation registration, common-carrier inherited
  slots and private captured-base conversion now have JVM/shared coverage
  (`v12/design/graalvm-inherited-implementations.md`). Complete mixed carriers,
  explicit inherited overrides and all coherence/proof cases. That checkpoint:
  191/323; warmed native gate: 15/29. The new inherited row is 1.815144x Go.
  A general typed-field staging experiment had no warmed gain and is absent
  from production; its exact rejected overlay and pilot remain archived.
- Native-limb i128/u128 arithmetic and boundaries now have shared coverage
  (`v12/design/graalvm-wide-integers.md`). Inferred parameters and tested generic
  interface-target composition and generic method/implementation targets now
  pass the kernel-backed Array method barrier
  (`v12/design/graalvm-method-targets.md`). Complete callable specificity,
  static/generic method inference, all dictionary
  composition/proof cases, higher-kinded self patterns,
  named/qualified dispatch, generic contexts, and full import/coherence rules.
- The JVM now has tested unified member call selection and generic payload/
  residual matching (`v12/design/graalvm-callable-patterns.md`). Finish
  runtime-polymorphic overload/partial values, unresolved/type-qualified and
  null-safe partial targets, complete generic specificity/inference, and multi-alternative
  flow refinement. Tested ordinary declaration groups, nullable final arguments,
  contextual function values, import/privacy/spawn paths, and reference fixes
  are recorded in `v12/design/graalvm-function-overloads.md`. The Go reference
  checker now accepts the import fixture's returned function and typed module
  binding without diagnostics; public/private overload exports are corrected
  (`v12/design/graalvm-checked-function-exports.md`). The 9.4 exact-tie policy is now approved and tested. The reference still
  misses a constrained generic interface implementation over an unconstrained
  inherent method; complete constraint specificity before claiming full parity.
- Typed partial calls, bound values, generic callable contexts and nominal Apply
  invocation now have shared/JVM coverage, including eager capture and identity
  (`v12/design/graalvm-partial-callables.md`). Full dynamically selected callable
  groups and all generic/context combinations remain incomplete.
- Shared union resolution, nested/forward alternatives, recursive generic
  struct boundaries, and composite nil/Error propagation now have coverage
  (`v12/design/graalvm-union-outcomes.md`). Finish transparent/expanding union
  recursion, shorthand/outcome interchange and truthiness, arbitrary value
  control-transfer contexts, unresolved/forward captures, and mixed interface
  Error detection. Tested nil/Error binding and ensure transfers now have
  shared coverage (`v12/design/graalvm-ensure-or-scopes.md`). Explicitly typed
  Go functions now return propagated Error values; unannotated/top-level legacy
  error propagation remains to be reconciled with complete inference.
- The parser treats compact `while i<2` as a malformed type prefix while the
  spaced comparison parses. Resolve the grammar ambiguity with corpus coverage
  before altering AST mapping; this is an implementation gap, not a language decision.
- The Go compiler loses an indexed write to a module-level Array in the
  attempted Graal oracle. Track the unresolved reference limitation in
  `v12/design/graalvm-modules-conformance.md`; retain the JVM spec-output test
  and do not claim native Go compiler parity for that case.

The older mode-aware performance selector selects no Go-compiled or bytecode
owner. It does not govern the maintainer-selected GraalVM workstream. Do not
infer a new Go/bytecode performance task from historical status notes.

## Unresolved specification decisions

- §6.3.2 and §11.3.2 show `OverflowError { message }` and
  `ShiftOutOfRangeError { message }`. The canonical stdlib exposes `operation`
  and `shift` respectively. Decide the field contract and align the
  declarations, raised values, and `Error.message()` across runtimes.
- §9.4 says a non-callable field blocks a same-named method, while existing
  Error/Named programs use method fallback over String fields. Maintainer
  clarification was requested on 2026-10-25. Callable fields have the specified
  priority; preserve existing non-callable fallback pending that response.
- §6.9 bans keywords as identifiers, while §14.2 explicitly specifies
  `Regex.match` as `fn match(...)`; canonical stdlib also declares
  `process.spawn`. Clarify whether keyword identifiers are contextual in
  declaration/member positions or those APIs must change. Maintainer
  clarification was requested on 2026-10-24. Blanket keyword enforcement
  and its negative tests remain held; preserve existing APIs meanwhile.
- `export Name` / `export * from path` exist in the grammar and appear in one
  §13.4 example, but their semantics are undefined. Implementations currently
  re-export imported bindings implicitly (e.g. `able.spec` exposes `to`, which it
  only imports from `able.spec.assertions`). Decide whether top-level imports
  are re-exported and specify `export`. Identified 2026-11-09.
- §7.1.4 argument-position inference binds argument types first, so
  `expect(x).to(eq(nil))` / `eq("s")` with `x: ?String`, and `eq(Less)` for an
  `Ordering`, are errors (`EqMatcher nil` is not `Matcher ?String`); callers
  must write `eq<?String>(nil)`. ~70 stdlib test calls hit this. Decide whether
  that is intended or whether an expected type should be allowed to widen an
  argument-bound parameter to a union containing it. Identified 2026-11-10.

When a new decision is identified, resolve one item at a time in
`spec/full_spec_v12.md`. The same tranche must add parser/AST coverage when
syntax changes and tree-walker, bytecode, typechecker, compiler, and fixture
coverage wherever the decision affects those surfaces.

## Closed tracked surfaces

- Canonical-stdlib externalization gaps: none tracked.
- Regex engine/API gaps: none tracked. Unsupported regex options remain
  specified errors, not silently ignored features.
- Parser/AST coverage: the existing corpus is recorded in
  `v12/design/parser-ast-coverage.md`. Unicode, keyword-prefix, and source
  encoding corrections are in `v12/design/graalvm-identifiers-encoding.md`;
  negative keyword tests remain held for the decision above.
- Typechecker implementation queue: complete remaining callable-context
  composition and generic specificity alongside the callable parity work above;
  use concrete reproductions as required by `v12/design/typechecker-plan.md`.
- Compiler-native performance queue: empty pending a genuine mode-aware
  invalidation and a general owner shared by unlike programs.
- Canonical-spec contradictions identified by the 2026-07-31 open-work audit:
  none tracked.

## Active implementation authorities

- JVM/GraalVM implementation: `v12/design/graalvm-implementation-plan.md`
- Forward roadmap and performance admission: `PLAN.md`
- Language contract: `spec/full_spec_v12.md`
- Compiler lowering contract: `v12/design/compiler-go-lowering-spec.md`
- Compiler lowering process: `v12/design/compiler-go-lowering-plan.md`
- Native-carrier guardrails: `v12/design/compiler-native-lowering-guardrails.md`
- Generic specialization guardrails: `v12/design/compiler-monomorphization.md`
- Explicit compiled control-flow contract: `v12/design/compiler-no-panic-flow-control.md`
- Union carrier contract: `v12/design/compiler-union-abi.md`
- Historical container staging record: `v12/design/monomorphized-container-abi.md`

## Earlier JVM implementation gaps (2026-10-25)

This historical checkpoint is superseded by the selected gaps above. The v12
language contract is unchanged. At this checkpoint the JVM backend passed 177/317 shared
exec fixtures and does not establish full-spec conformance. Remaining cases:
119 compile failures, four observable mismatches, ten unverified diagnostics,
and seven unverified setup cases. Concrete failures and raw outputs are retained
by `v12/graal/check_conformance.py`. Current scope/limits and next work:
`v12/design/graalvm-interface-definition-contexts.md`. The harness retains three
executions per compiled fixture; a transient future pass is not credited.
Imported interface signatures/bases/defaults retain declaration context, generic
alias implementation headers resolve transparently, and shared Go base argument
checks substitute Self. Canonical unsigned floor helpers now construct their
nominal return value explicitly; the installed pin retains its source error.

General lazy generators, callback suspension and linear/private-loop
optimizations now have JVM coverage. Complete efficient non-linear suspension,
inherited/composite iterator interfaces, legacy nominal close fallback and full
callable-pool precedence. Selected pinned Iterator helpers omit lifecycle
cleanup; StringBytesIter also adds size outside that Iterator declaration.
Preserve the selected source failure while reconciling canonical sources/pins.
The shared parser now accepts specified void values/patterns (§4.2), using
existing canonical unit nodes. JVM loop/breakpoint/while result and bottom paths
have targeted coverage. Proven static linear yield callbacks avoid suspension;
generic, overloaded, member and escaping callbacks still need further work.

Tested pipes, implicit first-parameter members, placeholder boundaries and
checked primitive doubling now have JVM coverage. Reconcile the pipe subject
rule (§6.3.2) with unchecked Go bound-method calls; clarification is pending.
The Go implicit-pipe shorthand fixture remains unlowered. Complete general
placeholder/return contexts and Go checker implicit receiver typing; retain
annotated partial-return and cast-placeholder gaps as reference limitations.

Unresolved requirements include remaining declaration graphs, complete
contextual/flow typing, definite assignment of new pattern bindings after
mismatch, all control-transfer/cleanup values, remaining wide storage and
numeric contexts, complete dynamic/concurrency/stdlib/kernel/IO/host/tooling
support, and normative review of all 227 numbered spec headings. The ensure
error-passthrough fixture expects no stderr despite §15.3 requiring an
unhandled error message; retain the recorded mismatch until reconciled.
Future payloads/arguments, canonical status, explicit `value(): !T`, implicit
failure rethrow, and supported composite handle contexts now have coverage.
Complete general Awaitable registration/wakers, callback captures and result
types, open/safe/partial spawned targets, custom error details/dynamic identity, and remaining
contextual views. Three newly reachable fixtures depend on the Go harness's
default SerialExecutor ordering and remain recorded JVM mismatches. The JVM
prints handles as `[future]`, matching both Go interpreters; the native Go
compiler instead prints `<future>` and rejects typed i64 Future assignment with
`expected integer, got *runtime.FutureValue`. Keep those reference gaps explicit.
The new parser corpus fixes method-call `or` ambiguity in type contexts; the
`while i<100` expression/type ambiguity remains open.
The shared resolver does not imply full kernel/stdlib source lowering.
Generic union declaration graphs and nominal text integration now block
many imported modules. Finish kernel handle/field access, Array API details,
and concrete native error payloads. The selected cached stdlib uses i32 for
Array get/set index declarations while §6.12.2 describes u64; reconcile this
source/spec discrepancy without silently changing either contract.
The pinned cached regex source also references undeclared ReplacementLiteral/
ReplacementFunction variants. The sibling canonical source has explicit
structs; retain the pinned-source failure rather than synthesize nominal types
or change the pin to improve corpus counts.

## Maintenance rule

Add an item only when the canonical spec or a reproduced implementation
failure identifies a concrete unresolved requirement. Remove it when the
decision and implementation land. Preserve completed measurements and
rationale in the logs, dated evidence, or design record rather than appending
them here.
