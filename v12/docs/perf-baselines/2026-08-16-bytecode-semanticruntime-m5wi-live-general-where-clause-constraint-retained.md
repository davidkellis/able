# M5WI live general where-clause constraints retained

Decision: retain the live general `WhereClauseConstraint` program-image rule.
Program format advances from 10 to 11; the semantic image remains format and
semantic version 10 with 55 opcodes.

## Result

All 12 governing `WhereClauseConstraint` rejection rows are gone. Across the
complete corpus, 31 functions move from preflight-only to flow-validated:
29,139/118 flow/preflight functions become 29,170/87. Reachable rejections
fall from 70 to 60 and unreachable rejections from 48 to 27. Required dynamic
features remain 88.

The retained image records ordinary-function, inferred, ambient, and nested
lambda generic parameters numerically. Each obligation records its exact
subject type, owning parameter, canonical interface package and definition,
source, and resolution state. This preserves higher-kinded subjects such as
`C<B>` and follows facade aliases such as `able.core.interfaces.Hash` to the
kernel interface they denote.

Constrained member calls carry an exact constraint record and consume frozen
interface dictionaries. Nominal dictionaries reuse the general interface
upcast machinery. Kernel `Display` and `Clone` dictionaries use explicit
validated builtin flags for native primitive carriers; they do not wrap the
value in a legacy runtime object or call either interpreter.

The local nominal constraint fixture and verbose generic-lambda fixture each
execute three times with exact output, zero ordinary crossings, no retained
roots, and zero objects after collection. All five governing programs pass
tree-walker/legacy-bytecode parity three times. Malformed ownership,
resolution, package provenance, duplicate obligations, missing polymorphic
witnesses, and unresolved reachable constraints reject deterministically;
the unresolved case rejects before an instance is created.

## Honest boundary accounting

Ten of the 12 formerly rejected reachable governing functions now reach flow
lowering. The remaining two no longer fail on where-clause syntax; they expose
independent general boundaries:

- PersistentMap `create_branching_node` needs general generic-union injection
  assignability for `HamtSlot<K,V> <- HamtLeaf<K,V>`.
- Primitive `hash_value` needs a general frozen disposition for an explicitly
  typed interface upcast whose source register is still `dynamic`
  (`Hasher <- dynamic`).

The fixture application for PersistentMap also retains its pre-existing
explicit `<dynamic-call>` boundary. None of these were hidden with a
PersistentMap, HashSet, primitive-hash benchmark, or other named-type rule.

## Broad gates

All 284 fixture rows pass in 16 bounded parity batches. Semantic ABI/runtime,
program lowering, driver, typechecker, and scoped CLI tests pass. The complete
canonical stdlib suite passes in tree-walker mode in 17 seconds and in
bytecode mode in a separately bounded sub-minute run.

The 66-application external scan freezes 13 additional dependency functions
across five applications. No application becomes newly executable because
each retains an independent capability or audit boundary, so no equivalent-Go
or Python/Ruby A/B timing is triggered. Production/default selection is
unchanged.

All heavy work used disk-backed `/var/tmp`, `GOMAXPROCS` at most 2, and a 2–3
GiB Go memory limit. The bytecode stdlib rerun began with 48 GiB available;
101 MiB of task-owned scratch and binaries were removed afterward.

No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, named non-primitive, benchmark-specific, or WASM change was
made.

## Next

Complete M5AF, a production-neutral feasibility proof for general array-
pattern assignment targets. The refreshed corpus selects five reachable rows
across five programs and three fixture families.

Why: it is now the largest repeated eligible owner. A feasibility pass should
first prove left-to-right RHS evaluation, exact array arity/rest behavior,
transactional destructuring, nested identifier/wildcard/typed patterns,
diagnostic paths, and cleanup without executable AST or interpreter fallback.

What it entails: inventory the five source sites and checked types; define a
numeric assignment-pattern representation using the existing pattern and
binding machinery; prove malformed and dynamic pre-start rejection; then run
the five-program repeated parity, complete fixture, corpus, and benchmark
admission gates before authorizing live lowering.

Why it matters: assignment destructuring is the next shared static boundary.
Removing it generally keeps more Able execution inside the single-owner
semantic runtime while avoiding a benchmark- or container-specific shortcut.
