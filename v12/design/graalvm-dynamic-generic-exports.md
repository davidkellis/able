# Runtime generic function exports

Date: 2026-11-05
Status: selected implementation passes full bounded validation; whole-language work remains

## Contract and implementation

Runtime definitions and imports retain generic functions (§6.10, §7.1.4,
§7.1.5, §13.4). The previous compiler reported imported `identity<T>` as
undefined. A generic parameter describes an Able type, never the JVM
`FieldValue` transport class.

The producer now publishes a template entry and specializes it on a cold
call, using the ordinary compiler and its parameter, result, literal,
constraint and nominal rules. A request carries semantic types, explicit
arguments and expected result information. Large requests are archive
resources selected by a hash; they cannot overflow a JVM UTF-8 constant.
Typed pattern declarations supply inference context without changing the
returned-failure channel of their assertion.

Native arguments keep native call descriptors. An open argument uses its
producer's semantic type catalogue before specialization. A guarded site
then invokes the checked native target. Argument arrays, resource reads,
reflection and compilation belong to cold linkage. A stable call does not
interpret an AST, look up a symbol map or allocate a linkage argument array.
Different actual types must satisfy the same ordinary invariant generic
constraints; two opaque carriers do not establish equal language types.

Semantic snapshots retain an immutable type-catalogue owner through outcome
and value views. A standalone packer owns its description; an instance field
uses its declaring carrier. Referring to Program from every nominal class
would prevent otherwise valid nominal graph sharing, so snapshots do not
introduce that dependency. Nil and void remain distinct values.

Declaration snapshots now retain parsed function source independently of
ordinary executable ownership. Specialization reuses live globals and does
not run their initializers again or publish its synthetic entry. Nongeneric
helpers keep their live package bindings. Replacement invalidates generic
and ordinary targets, including replacement by a private declaration.
Export selection excludes private overloads regardless of declaration order;
private helpers remain accessible inside their original public function bodies.
Symbol and cache monitors never span compilation or user code. A caller-owned
ClassValue cache retains at most 64 completed specialization entries; active
compilations may temporarily exceed that count. Open sites retain eight
guarded shapes before resetting their dispatch chain.

## Identical executable context

A retained Error may reference its original Program methods. Reusing that
nominal graph requires a positive context proof in addition to the existing
identity, class-image and dependency checks. Dynamic artifacts fingerprint
the compiler executable, canonical parsed declaration/template sources and
origins, live storage contracts, nominal layouts/prefixes, and imported source
contents. Only equal nonempty context fingerprints permit a Program edge.
Logical kernel origins need not name files. When an imported source is
unavailable, compilation omits this optional proof instead of rejecting a valid
program; a Program edge still fails verification. Changed bodies,
origins, storage contracts and imports have negative controls.

This proof covers re-materializing the same declaration graph for a generic
specialization. It does not authorize sharing an arbitrary changed Program
or complete the remaining retired executable/dictionary graph work.

## Cold compilation and memory

All runtime acquisition, source compilation and generic specialization share one
fair compiler permit. Waiting virtual threads park; warmed native targets bypass
this queue. Interruption reaps the owned child before admission is released and
preserves interrupt status. This bounds compiler fanout without changing the
production virtual-thread scheduler or serializing ordinary Able tasks.

Builds and validation use the verified 3 GiB cgroup runner, 2 GiB high watermark,
zero swap and 8 GiB host reserve. Distinct concurrent Future specializations have
a regression test. This does not establish whole-process bounded memory under
unbounded user programs or finish repeated-eval artifact ownership.

## Related corrections and validation

Generic binding canonicalizes the JVM Unit carrier to Able void. A dynamic
ABI declaration now names encoded parameters consistently when an unsigned
or narrow result requires semantic metadata. Checked projections also
register their array support classes, including a factory whose array type
comes entirely from its expected result.

The retained bare value-producing `or` handler already works after the prior
late-result correction; a regression now freezes it. It is not a new language
decision. Returned Errors retain payloads and identity; raised Errors reach
rescue. No general union-with-void rule changes here.

Full JVM validation passes 3301 terminal cases with 2 skips across
all 1350 inventory roots. Each strict Go mode passes 3268 cases with three
skips, covering all 1687 roots and 16 fresh fixture batches. Frontends pass
835 cases with one skip. Every prior test ID/status is preserved; each
terminal case is below one minute. Scoped vet and a byte-identical cold build
pass. The shared nine-line fixture passes both interpreter modes and the JVM.
Corpus: 495/514, preserving all prior
513 source/oracle/status entries. Remaining compile/diagnostic cases are retained.

Source4 binds 5658 live/frozen inputs and 46 changed/new inputs.
Seven earlier evidence workspaces remain exactly unchanged. The partial runs
and failed prototype drafts are unselected. In particular, logical kernel
origins disabled an optional proof rather than indicating an invalid program;
the full Future boundary checks pass after that correction. Peak sampled scope:
1.542 GiB, no observed OOM. Native Go AOT prints `3` instead of `13` after mutating the shared generic Array;
JVM and both Go interpreters preserve the alias. The required wrapper retains
three historical spec-fingerprint failures.

The two new benchmark payloads compare known boolean arguments and
runtime-typed arguments to a foreign generic identity. Equivalent native Go
uses its ordinary generic identity and the same predicate and wrapping sum.
An independent odd-index square-sum oracle checks every record. No earlier
compiler qualification transfers to this source.

Remaining work includes direct spawning of dynamically imported functions,
generic retained callable values, additional foreign constraint/executable
graphs, repeated-eval reuse, the full normative audit and application timing.
General union-with-void coercion, inferred/top-level propagation, nil/void
Error implementations and qualified dynamic headers remain explicit design
questions. Full v12 and the overall warmed 1.02x goal remain unfinished.

## Next implementation boundary

Implement direct imported spawn targets through the shared call planner. Capture
callee selection and argument effects in the caller, retaining a pending Future
handle and moving only function-body execution into the virtual task. Cover an
argument that mutates/replaces its target, argument failures reaching caller
rescue, body failures retained by the Future, generic specialization, public
visibility and source diagnostics. A spawn-block workaround changes evaluation
timing and is not an implementation of that rule. Do not treat this gap or
retained generic callable values as covered by the ordinary-call fixture.

Current fresh measurements: scoped_predicate 0.202052x (qualified); eager_operator_returns 0.079375x (qualified); call_operand_returns 0.081728x (qualified); open_callable_spawn 0.057817x (qualified); foreign_predicate 0.214864x (qualified); foreign_mixed_format 0.165001x (qualified); dynamic_generic_exports 0.203060x (qualified); dynamic_generic_open 0.220733x (qualified).

Validation: `v12/docs/graal-dynamic-generic-exports-2026-11-05.json`. Measurements: `v12/docs/perf-baselines/2026-11-05-graal-dynamic-generic-exports.md`.
Evidence: `/var/tmp/able-graal-handler-returns-xlgwba20`.

Reclaimed 3.532 GiB of owned caches/scratch; raw evidence is individually verified before removal.
