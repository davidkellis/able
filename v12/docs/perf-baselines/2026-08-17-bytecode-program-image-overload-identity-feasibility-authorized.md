# Bytecode Program-Image Overload Identity Feasibility Authorized

Date: 2026-08-17

Decision: authorize a live general overload-aware callable-identity tranche.
Retain only the test-owned numeric model, source-current inventory, and this
decision. No production typechecker, program image, lowerer, runtime,
interpreter, compiler, stdlib, language, dependency, benchmark, selection, or
WASM implementation changes in this feasibility tranche.

## Immediate question

After generic interface instantiations entered implementation provenance, the
only repeated external image-construction failure became legal overloads in
`AutomataDSL`: six applications and 24 fixture families stop at duplicate
`AutomataDSL.seq` catalogue names. This tranche asked whether a deterministic,
AST-free numeric identity can represent all legal overload distinctions and
bind exact checked calls without changing Able dispatch semantics.

The answer is yes, with one mandatory typechecker contract extension.

## Source-current correctness gap

Able §7.7 permits top-level and inherent functions with the same name when
their parameter shapes differ. The canonical stdlib has both:

- `seq(Array AutomataExpr)` and `seq(AutomataExpr, AutomataExpr)`;
- `union(Array AutomataExpr)` and `union(AutomataExpr, AutomataExpr)`.

The program lowerer currently rejects repeated owner/name display strings.
More importantly, `MethodSelection` records the selected method-set block but
not the exact overload declaration, and `selectedMethodTarget` returns the
first same-named function. Merely accepting duplicate names would therefore
make two-argument calls capable of silently targeting the one-argument body.
Top-level overload calls likewise lack a downstream exact-declaration target.

The live implementation may not relax catalogue uniqueness until the
typechecker freezes the exact selected `*ast.FunctionDefinition` for every
statically resolved overloaded call.

## Test-owned numeric model

The `OCI1` model assigns each callable a contiguous numeric ID in deterministic
module/declaration order. Numeric records retain:

- package, owner, name, and namespace symbols as descriptive metadata;
- source ordinal;
- parameter-type windows;
- enclosing and function generic-parameter windows;
- inline and `where` constraint windows;
- named-implementation and shorthand/default flags; and
- call-site ID to exact target-callable ID records.

The encoded image contains only numeric records plus the ordinary symbol
table. It contains no AST node, legacy runtime value, callback, interface
value, `any` field, named-container rule, or execution path. The construction
map from AST function pointers to numeric IDs is test-only and is absent from
the encoding.

The governing 712-byte image contains 18 symbols, six callables, nine
parameters, one generic, two constraints, and six exact call targets. It
separates:

- one-argument and two-argument inherent overloads;
- concrete and generic same-named functions;
- inline plus `where` constraints; and
- unnamed and explicitly named implementations with identical method shapes.

Malformed non-contiguous IDs, symbol references, parameter windows, call
targets, and duplicate call-site IDs reject deterministically.

## Broad inventory gate

Each of the six blocked applications typechecks without diagnostics, still
reproduces the source-current production `AutomataDSL.seq` collision, and then
constructs and validates the numeric model three times identically:

| Application | Callables | Parameters | Generics | Constraints | Encoded bytes |
|---|---:|---:|---:|---:|---:|
| config_validation_extraction | 717 | 1,198 | 164 | 10 | 68,806 |
| log_routing_redaction | 718 | 1,198 | 164 | 10 | 68,860 |
| policy_record_dispatch | 728 | 1,215 | 164 | 10 | 69,817 |
| regex_set_audit | 715 | 1,193 | 164 | 10 | 68,597 |
| regex_stream_audit | 715 | 1,194 | 164 | 10 | 68,608 |
| regex_suffix_audit | 716 | 1,194 | 164 | 10 | 68,686 |

All 24 affected fixture families also retain both `seq` and both `union`
declarations in the model while reproducing the current production collision.
This is a general callable-catalogue rule, not an AutomataDSL, regex, policy,
logging, configuration, container, or nominal-type special case.

## Verification and retained scope

- focused model and 30-program inventory tests pass three times;
- the complete `internal/semanticabi/...` suite passes;
- all 284 execution fixtures pass in 16 memory-bounded batches;
- the complete canonical stdlib passes in tree-walker and bytecode modes;
- model and inventory files are 551 and 253 lines;
- all work used `/var/tmp`, at most two Go workers, and at most 2 GiB;
- no task-owned scratch remains;
- no production execution code is retained, so application timing and
  equivalent-language A/B comparison are not triggered.

## Next recommendation

Next implement live general overload-aware callable identity.

Why: the numeric feasibility model clears all six external catalogue shapes
and all 24 affected families, but production lowering still rejects them and
cannot safely distinguish exact overload targets.

What it entails: extend the typechecker result with exact callable selections
for top-level and inherent overload calls; assign deterministic numeric IDs to
every function declaration; bind numeric `ProgramCall.TargetFunction` values
from the selected AST declarations; stop treating descriptive qualified names
as unique identity; make closure validation multiplicity/numeric-ID aware; and
add fail-closed tests for missing, foreign, or ambiguous selections. Then rerun
all six applications, full fixture/stdlib parity, corpus, and the 66-application
admission report.

Why it matters: this is the final broad static image-construction barrier.
Removing it correctly opens regex, policy, logging, and configuration
applications to the single-owner semantic runtime without string-based
dispatch, boxing, or interpreter fallback. Their newly visible boundaries can
then select the next performance tranche; primitive contextual move
assignability is only provisional until this expanded frontier is measured.

