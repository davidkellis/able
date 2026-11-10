# Lexical receivers in pipes

Historical pipe checkpoint. The subsequent [parameter-storage correction](graalvm-implicit-parameter-storage.md) repairs the named-parameter rebinding boundary retained below.

The maintainer confirmed the existing §7.6.1 rule: `#member` refers to the
enclosing function's first parameter. A pipe never introduces that parameter.
`fn main() { box |> #inc }` is therefore invalid. The spec is unchanged; the
earlier pipe-topic prototype remains unselected.

## Runtime and checker correction

Both Go modes use `evaluatePipeExpression`. It no longer pushes the subject onto
the implicit receiver stack. It also stops dropping the subject when the RHS is
a bound method. Per §6.2, that method already owns its receiver and receives the
pipe subject as its next ordinary argument. Explicit RHS arguments follow it.
Subject, callee and argument evaluation order remains unchanged.

A shared AST traversal finds `#member` without a lexical first parameter.
Functions and explicit lambdas establish a new context, including a context
without parameters; ordinary expressions and pipes retain the current one.
Shorthand method definitions supply their specified implicit receiver. The
typechecker reports these errors at module checking, and both unchecked Go
evaluators reject them before evaluating the module. This also prevents a
parameterless nested function from accidentally using its caller's receiver.
The canonical AST node structure and serialized fields are unchanged.

The explicit `(@.inc())` alternative exposed a placeholder boundary bug. A call
on a receiver built directly from `@` now belongs to that placeholder lambda in
both the checker and evaluator. Existing immediate application boundaries such
as `add(@, 1)(value)` remain intact. The three historical AST pipe examples and
the executable pipe example now use explicit lambdas; their expected values
and output are unchanged. Parser tests verify their canonical JSON, including
the required `isTrailingLambda: false` field.

The JVM already followed lexical pipe receiver scope. The new comparison found
an independent shorthand bug: `fn #from(other: Self)` mistook `other` for an
already inserted receiver. Expansion now always inserts the receiver when the
shorthand flag is set, then clears that flag for idempotence. This is a general
method rule, with no nominal-name exception.

## Evidence

Selected compiler: `/var/tmp/able-graal-implicit-pipes-compiler1`, SHA-256
`654c77e797870d84fba5a61ab2a6c46976ef462b52a7b64af87ea58c265ba147`.
The reference CLI is `/var/tmp/able-graal-implicit-pipes-reference1`, SHA-256
`1e1e615e465f343ca0f54efb86138b388d4bcd3dd75d9d74b786afa67aab51c2`.
Both closed-overlay rebuilds match.

- Full JVM short tests pass in 545.929s. Full strict Go interpreter suites pass
  in 237.685s (tree-walker) and 237.029s (bytecode).
- Complete checker, parser and AST suites and scoped vet pass. All changed
  shared AST fixtures are exercised by both full interpreter harnesses.
- Compatibility is 406/439. The sole preceding executable source change repairs
  the old pipe example; all 438 preceding expected results remain unchanged.
  That row improves from compile error to pass, and the new lexical-pipe fixture
  passes. No prior passing row regresses.
- Eight independent cases pass all three selected implementations: 24/24.
  They include missing parameters, nested function boundaries, module scope,
  field assignment, bound-call arity, the lexical receiver and explicit
  placeholder method calls. Old Go CLI results remain as regression evidence.
- All 73 checksum smokes pass with all 179 preceding inputs unchanged:
  146 excluded warmups and 730 timed checksums. This is correctness evidence,
  not a qualified performance window. No historical timing transfers.

Initial full Go runs failed an obsolete unit test using the pipe-topic rule;
the example was corrected and both complete suites rerun. The initial parser
run caught omitted canonical JSON flags; the corrected complete suite passes.
The initial JVM focused run caught the shorthand expansion defect above. Raw
attempts are retained alongside the final results.

## Repository wrapper and remaining gaps

The checked performance selection report had falsely retained historical
closures as current after source drift. Regenerating the selector's JSON and
Markdown now marks all 23 closures invalidated. No benchmark was rerun by that
tool, no measurements were relabeled, and the underlying closure snapshots were
neither bootstrapped nor advanced. All ten selector tests pass. The wrapper now
reaches an independent stale compiled static-boundary census frontier digest;
its failure is retained. Full repository acceptance remains open.

A separate boundary probe finds a remaining Go defect outside this pipe scope:
after `first = Box { value: 9 }`, `#value` still reads the original argument's
value `3`. §7.6.1 requires the current parameter binding. The JVM prints `9`;
both Go modes print `3`. Preserve this as a failing language probe and correct
parameter storage tracking separately, including shadowing and captured storage.
Do not count the 24 pipe checks as full implicit-member conformance.

Captured/conditional local type changes, first-use generic interface slots and
proofs, distinct nominal representations, declaration generations and namespace
publication remain incomplete. The 227-heading normative audit and the warmed
1.02 limit across every representative workload remain unmet. No full selected
timing window was attempted in this correctness tranche. Unicode was not rerun.

The dated evidence record links the complete source manifest and retained logs.
