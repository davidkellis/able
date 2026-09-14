# M5II live general iterator-literal program image retained

Decision: retain the version-8 live iterator-literal lowering and numeric
continuation. Production selection does not change: `semantic-bytecode`
remains opt-in and legacy bytecode remains the default.

## What became live

The semantic image now distinguishes ordinary and generator callables and
adds `MakeIterator`, `GeneratorYield`, and `GeneratorStop`. A generator keeps
its numeric status and next instruction in the existing `IteratorState`
layout, while captures remain shared `BindingCell` object identities. The
existing `Iterator` layout stores an executor-local numeric callable ID. No
image or heap field contains an AST node, legacy runtime value/environment,
Go callback, goroutine continuation, container name, or user-nominal dispatch
rule.

The live executor preserves lazy creation, yield/resume, sticky exhaustion,
stop/return, loop and while control, re-entrancy failure, and idempotent close.
Primitive values and static Arrays remain native semantic cells throughout
the continuation. Iterator creation, suspension, resume, and termination add
zero ordinary interpreter crossings.

Five current programs execute through the live path three times: four exact
success witnesses plus the exact re-entrancy failure witness. All seven
governing programs freeze iterator records, and all seven pass unchanged
tree-walker/legacy-bytecode parity three times. Two cannot yet execute in the
semantic runtime because of unrelated existing call/member blockers.

The program codec is deterministic. Clearing a generator callable's kind is
rejected by image validation before an instance can start. A direct live test
also proves that closing a never-started generator is lazy, idempotent, and
returns sticky `IteratorEnd`; all execution tests finish with no retained
roots and zero objects after collection.

One limit remains explicit. A yield that crosses a nested generator
`ensure`/`rescue` callable stays preflight-only; the live image does not yet
encode that cleanup continuation and therefore does not claim unsupported
unwind behavior. None of the seven current owner sites requires that form.

## Admission

The representative set moves from 1,666 flow / 4 preflight functions to
1,669 / 1. Across the complete fixture corpus, flow functions move from
29,065 to 29,116 and preflight functions fall from 192 to 141. Reachable
rejections fall from 100 to 87, and unreachable rejections fall from 92 to
54. The improvement is larger than the seven iterator sites because the same
general tranche also completes while-loop CFG lowering and static local
pipeline-call lowering. Exact iterator-literal rejections are now zero.

The current external audit covers all 66 applications. No benchmark source
contains an iterator literal. Nine of the 19 successfully lowered images
contain iterator records, but every such record is unreachable: four images
were already admitted and five retain unrelated features. The other 47
applications already stop on the pre-existing generic
`Iterable<String>` implementation-identity collision. No benchmark becomes
newly executable, so no equivalent-language A/B timing is required and this
tranche makes no performance claim.

## Verification

Manifest and ownership generation, semantic ABI/runtime/program lowering,
driver, stdlib, typechecker, CLI selection, deterministic and malformed-image
guards, repeated semantic execution, repeated seven-program parity, and all
284 fixtures in 16 bounded batches pass. All touched source files remain
below 1,000 lines. The semantic runtime has no production import of the AST,
legacy runtime/interpreter, or compiler.

No compiler, canonical stdlib, legacy interpreter/runtime, language,
dependency, benchmark-specific, named non-primitive, default-selection, or
WASM change was made.

## Next

Complete M5PF, a production-neutral general placeholder-expression
feasibility tranche.

Why: after M5II, `ast-node-placeholderexpression` is the largest qualified
reachable owner: six occurrences in six programs across five unrelated
fixture families.

What it entails: inventory placeholder roles in calls, member shorthand,
pipelines, and partial application; define deterministic AST-free hole,
argument-placement, capture, and callable records; prove evaluation order,
single evaluation, identity, pre-start rejection, roots, cleanup, and zero
ordinary crossings without changing live execution.

Why it matters: placeholder syntax currently forces otherwise static code out
of the semantic path. A feasibility gate can show that it lowers to ordinary
Go-like callable structure without hidden boxing or a fixture-specific
rewrite before live implementation is authorized.
