# Compile-time constructor interfaces on GraalVM

Status: explicit HKT receiver/implementation binding and tested nominal
applications implemented; full v12 and the universal warmed native-Go limit
remain open. This follows `graalvm-raw-kernel-sync.md` and spec 4.1.7,
10.1.3 and 10.2.3. No normative spec, parser/AST, Go production or canonical
stdlib source changed.

## Translation and scope

An explicit interface self pattern such as `for M _` supplies a compile-time
constructor. Implementation headers are copied into applied receiver patterns
for the existing matcher. Constructor substitutions retain the actual nominal
declaration and fixed prefix arguments. Applications use shared struct/union
instantiation and existing kernel type boundaries; no stdlib container name
selects a new lowering path. Multi-parameter patterns and partial nominal
targets have focused coverage.

`M A` and `Self A` resolve structurally in signatures and bodies. Changing the
argument to `B` changes the ordinary nominal instantiation. Applying the same
arguments preserves the receiver's captured proofs. Callable scoring uses that
same declaration shape, retaining the approved inherent-method tie rule.
Ordinary generic parameters do not inherit the constructor permission, and
cached storage types erase the compiler-only metadata.

HKT methods specialize on demand. Eagerly compiling unused defaults caused
unbounded nested container instantiation in the first collection probe; those
timeouts and the bounded stack diagnostic remain evidence. Concrete constructor
contexts own their specializations and obligations. A missing constraint on an
unused different receiver cannot invalidate the selected receiver's call.
Only ordinary typed functions are emitted; no constructor is carried at runtime.

Explicit overrides cannot strengthen constructor-dependent obligations, and
alpha-renamed method parameters preserve equivalent requirements. Recursive
obligation lookup can publish an in-progress specialization through another
receiver; publication retains one callable for the generated function.

Failed specialization results retain their original diagnostic. A tentative
failure must not leave a successful-looking cache entry for a later retry.
Fresh semantic interface contexts keep separate error caches as well as their
existing signature caches.

## Iterator sentinel identity

Generator construction resolves IteratorEnd in the selected Iterator declaration's
package. Importing Iterator without importing its sentinel, or declaring an
unrelated local IteratorEnd, cannot change the generator's result union. Native
generator/protocol signatures are checked before publishing a bridge. This fixes
the verifier failure exposed by the canonical deque iterator and uses the
ordinary generator/interface machinery.

## Checks and reference findings

Focused tests cover changed element types, defaults, inherited methods, copied
Self values, partial/multi-parameter constructors, nominal and union targets,
primitive arrays, declaration imports/renames and unrelated same-named types.
Negative checks retain incorrect result families, ordinary applied generics,
missing selected constructor constraints and fixed-family mismatches.

The shared 10_33 fixture passes both checked Go CLI modes. Its implementation
spells its result as `Basket B`; the JVM also tests the specified `Self B` form.
Both Go references currently reject the latter because their checker produces
`Basket A B`. The partial-target probe similarly produces `Pair String A B`.
Those unchanged sources and failures are retained; this checkpoint does not
claim a reference checker/runtime correction.

The first full run used the default Go cache and exposed stale linked parser
assets, as well as an earlier await failure. The repository's `.gocache` is the
build/test cache used for accepted validation. Preserve the failed commands and
reports, and compare the final exact compiler against all preceding fixture
inputs and passes. Never interpret a parser rejection as language coverage.

## Performance and remaining work

The new runtime-compiled constructor pilot maps through a generic callback,
copies Self and extracts a primitive. Native Go uses ordinary generic pointer
structs and permits callback inlining and escape analysis. Both implementations
use wrapping addition. An independent closed-form sum checks every warmup and
timed checksum. Compilation, installation and warmup are recorded separately.
The short smoke is diagnostic only. The full quiet window must retain every
preceding workload and each miss.

Complete constructor aliases with holes, static constructor methods, all
existential/qualification/coherence cases, dependent defaults/constraints and
reference HKT checking. General dynamic value/nominal ABI, host IO, concurrency
payload/handle boundaries, remaining corpus/diagnostic/setup failures, indexed
assignment's pending result decision, the 227-heading normative review and all
missed performance targets remain required work.

Final compiler `/var/tmp/ablegraal-v12-constructors-constraints` has SHA-256
`5203c6dfb723db425788d8d392369cb90ab8afb75742c3361973b5e35080d8a3`.
Its JVM short suite passes in 216.014s and vet passes. The full strict Go
interpreter packages pass in 127.447s / 132.016s, and both checked CLI modes
match the shared fixture. Final conformance passes 337/391, with all 390
preceding inputs and 334 passes preserved without a compiler panic. Twenty-six
compile errors, seven output mismatches, ten diagnostic checks and eleven
setup checks remain. The wrapper validates 391 seeded fixtures / 392 directories
then retains its historical performance-ledger failure.

The 8b5c313d pre-constraint compiler's matching smoke and 337/391 report remain
diagnostic. An attempted source reconstruction yields 6873e7b8, so that attempt
does not establish byte-identical reproduction of that intermediate compiler.
The final accepted compiler requires its own matching frozen rebuild. No
intermediate timing substitutes for the final independent performance window.

## Final warmed window and checkpoint

The final independent quiet window passes 31/50 with nineteen misses and no
failed workloads. Every 108,000 excluded warmup / 99,000 timed checksum matches.
The new constructor pilot takes 0.867414x native Go, with cohort ratios
0.912256, 0.827514, 0.876712, 0.868620 and 0.849091. The unchanged preceding
49-row subset remains 30/49. No optimization gain is attributed to unrelated
rows or timing variation. Raw-channel transport takes 0.934545x Go on the mean;
its individual cohort ratios remain visible, including two above 1.02.
This representative pilot does not establish full application/native parity.

The source/dependency closure, all checks, intermediate failures and complete
benchmark artifacts are recorded in
`../docs/perf-baselines/2026-10-27-graal-constructor-interfaces-source-manifest.json`.
The manifest links the preserved raw-kernel checkpoint. Only explicitly matching
frozen rebuilds establish binary/source reproduction; unmatched development
reconstruction attempts remain diagnostic evidence.
