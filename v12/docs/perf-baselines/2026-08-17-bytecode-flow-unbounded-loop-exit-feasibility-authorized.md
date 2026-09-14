# Bytecode Flow Unbounded-Loop Exit Feasibility Authorized

Date: 2026-08-17

Decision: authorize live general break-aware unbounded-loop continuation
lowering. Retain only the test-owned numeric model, exact source-current
inventory, and this decision. No production lowerer, image, executor,
interpreter, compiler, stdlib, language, dependency, selection, or WASM change
was made in this feasibility tranche.

## Immediate question

After overload-aware callable identity removed the last image-catalogue
collision, the corpus ranked `semanticabi: flow function 0 block 8 is
unreachable` first. The question was whether block 8 is genuinely dead or is
missing a valid predecessor edge.

It is genuinely dead for this exact owner. The live flow lowerer allocates an
exit block for every unbounded `loop` before lowering its body. When the loop
contains no break owned by that loop, no instruction can target the exit. The
lowerer nevertheless selects it as the current block and emits the source's
post-loop defensive expression there, producing a well-formed but unreachable
block that validation correctly rejects.

## Exact inventory

The deterministic corpus remains byte-identical at SHA-256
`9fd2fdfff9275f365c9b7182593eacfea8ed79848f4c0922fa76dc7c97aa5f09`.
It contains 72 exact occurrences: 14 reachable and 58 unreachable across 24
programs and families. The admission-driving 14 rows span eight programs and
families:

- `parse_regex_class`: six reachable occurrences;
- `parse_regex_named_capture`: six reachable occurrences; and
- `parse_regex_replacement_name`: two reachable occurrences.

All three canonical functions have the same decisive properties: an unbounded
loop, zero loop-scoped breaks, reachable loop paths that return, raise, or
continue, and a defensive expression after the loop. That expression cannot
execute under Able's loop semantics.

The inventory's apparent eight-program breadth comes from dependency
reachability over three shared canonical functions. Generality therefore also
required independent non-regex witnesses rather than treating fixture-family
count alone as sufficient.

## Test-owned proof

Three unlike non-regex source shapes reproduce the current rejection:

1. a loop whose conditional and fallthrough paths both return;
2. a loop whose paths return or continue; and
3. a nested conditional whose paths return, raise in the numeric model, or
   continue.

A counterexample with a real loop-scoped `break` lowers to a validated image
and keeps its post-loop continuation. Breaks inside nested loops or callable
scopes are excluded from the owning loop's break census.

The deterministic 591-byte `version 1` numeric model contains three programs,
17 blocks, and 13 edges. It has no AST, callback, runtime value, named
container, or execution path. Its dead regions may contain effects only when
they are unreachable. Validation rejects a reachable exit, missing branch
edge, foreign target, non-contiguous block ID, invalid symbol, unowned dead
block, and a dead mark on a reachable effect. The exact 14-row inventory
encoding is 2,624 bytes and repeats identically three times.

This proof authorizes construction-time omission of an impossible
continuation. It does not authorize broad unreachable-block deletion, which
could mask a real missing edge.

## Verification and scope

- focused model, corruption, non-regex, break-counterexample, and exact
  eight-program inventory guards pass;
- complete semantic ABI/runtime, program lowering, driver, and typechecker
  packages pass; the longest package is 42.372 seconds;
- all 284 fixture parity rows pass in 16 bounded batches, slowest 6.977 seconds;
- canonical stdlib tree-walker passes in 14 seconds and bytecode in 13 seconds;
- every new file is below 1,000 lines and every test remains below one minute;
- work used disk-backed `/var/tmp`, at most two Go workers, and a 2 GiB limit;
- no application was newly admitted because production behavior did not
  change, so no equivalent-language A/B timing was triggered.

## Next recommendation

Next implement live general break-aware unbounded-loop continuation lowering.

Why: the feasibility proof shows that unconditional exit allocation—not a
missing edge—is the widest current reachable flow-lowering defect.

What it entails: scan only breaks owned by the current unbounded loop while
excluding nested loops and callable scopes; allocate an exit only when one
exists; preserve break-bearing loops unchanged; and keep break-free lowering
terminated so later statements are not emitted. Add live canonical,
non-regex, nested-scope, reachable-effect, execution, validation, corpus,
application-admission, fixture, and stdlib guards.

Why it matters: this removes impossible CFG continuations without broad
dead-code deletion, preserves every reachable effect after a real break, and
allows more Able functions to remain inside the single-owner semantic runtime
through a general language-level control-flow rule.
