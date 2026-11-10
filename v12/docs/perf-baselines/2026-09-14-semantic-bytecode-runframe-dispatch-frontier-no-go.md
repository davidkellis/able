# Semantic Bytecode runFrame Dispatch Frontier No-Go

Date: 2026-09-14

Decision: retain no production or test code. After the newStruct owned-carrier
retention, the current governing programs contain no exact, removable, general
owner inside `Executor.runFrame` that is shared by at least three unlike
applications once closed frame/register, member/index, required arithmetic,
and required live object storage are excluded.

No compiler, bytecode image/ABI, stdlib, legacy interpreter/runtime, language,
selection, dependency, application, named container, non-primitive nominal
special case, or WASM path changed.

## Immediate question and answer

The previous handoff forbade treating `NewFields`, heap slots, or the
remaining `newStruct` backing array as redundant copies, and asked whether
`Executor.runFrame` (27.66%-32.68% flat CPU) was the next shared owner.

The answer is no live candidate. `runFrame` as a representation remains the
closed frame/register route. A production-neutral census of the current
seven-application governing trio found that the only unused argument-slice
literals in the loop have **zero** executions, while the actual volume is
already-pooled `OpInvoke`, register moves, prepared constants, primitive
binaries, member reads, and pattern matching.

## Measurement protocol

Temporary observers counted (1) ephemeral `[]executionValue` sites that still
allocate composite literals and (2) every opcode plus `OpInvoke` dispatch
class. Each governing application ran once, verifier-backed, on logical CPU 2
with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, semantic-bytecode selection, and an
isolated image cache. The observers were removed afterward. Busy-CPU preflight
was omitted. Scratch lived under disk-backed `/var/tmp`.

## Argument-slice inventory

`OpInvoke`, `OpInvokeValue`, host-effect resume, and spawn already reuse
`frame.arguments` via `loadArguments`. Remaining composite literals are
binary method dispatch, index get, index-assign get/set, and rescue.

| Application | Allocating sites | Pooled `OpInvoke` |
| --- | ---: | ---: |
| Channel Rollup | 0 | 7,586,324 |
| Document Pipeline | 0 | 8,137,181 |
| Sensor Calibration | 0 | 9,142,061 |

Routing those literals through the frame buffer would not reach three unlike
programs. It is not authorized.

## Opcode and invoke census

Combined instruction volume is 47.74M / 52.30M / 57.44M. Shared high-volume
opcodes:

| Opcode | Channel | Document | Sensor | Classification |
| --- | ---: | ---: | ---: | --- |
| MoveValue | 7,415,032 | 8,184,100 | 9,223,198 | closed frame/register |
| Invoke | 7,586,324 | 8,137,181 | 9,142,061 | already-pooled arguments |
| LoadConst | 5,546,360 | 6,148,766 | 7,046,188 | retained prepared constants |
| Branch | 6,400,027 | 7,020,982 | 6,943,244 | required control |
| BinaryValue | 5,000,380 | 5,644,120 | 6,216,971 | required arithmetic; whole-operation predecode rejected |
| Jump | 4,814,468 | 5,292,671 | 5,971,212 | required control |
| GetMemberValue | 3,115,383 | 3,375,985 | 4,529,433 | closed member/index |
| ReturnValue | 3,951,739 | 4,336,670 | 4,505,118 | closed frame/register |
| PatternTest | 2,603,485 | 2,779,271 | 2,362,115 | retained frame pattern buffer |
| PatternBind | 1,224,978 | 1,369,090 | 1,209,858 | retained frame pattern buffer |

Shared invoke classes that actually run:

| Class | Channel | Document | Sensor | Classification |
| --- | ---: | ---: | ---: | --- |
| invoke_function | 3,174,025 | 3,377,067 | 3,443,985 | required call setup |
| `__able_array_size` | 947,617 | 998,628 | 1,246,470 | required native Array |
| `set_member\|length` | 947,617 | 998,628 | 1,456,649 | required native Array length |
| `__able_array_read` | 777,702 | 956,481 | 925,188 | required native Array |
| member:get | 777,702 | 956,481 | 847,361 | closed member/index |
| `__able_char_from_codepoint` | 442,447 | 412,608 | 282,368 | retained primitive |
| struct_literal codepoint/next_offset | 442,447 | 412,608 | 282,368 | retained predecoded metadata |

Index, binary-method-dispatch, and rescue argument literals do not appear.
`NewFields`, heap slots, and the remaining `newStruct` backing array stay
required live object storage.

The retained inventory is the sibling `-inventory.tsv`, SHA-256
`fc32a472d61063a99748f66ae6d9b81ee259310ae39204a72f52cbf779ce91a1`.

## Why production did not change

A live `loadArguments` reuse of the unused literals would be a general
single-owner rule, but it fails the three-unlike-program reach gate. Broad
`runFrame` / `store` / `refreshBindings` / `loadBinding` work remains the
closed frame/register route and was not reopened. Required arithmetic, member
reads, native Array operations, and live object storage were not treated as
redundant copies.

## Verification and scope

- all three census processes selected semantic bytecode, produced canonical
  output, and verified;
- production `executor_frame.go` remains 850 lines with no dispatch change;
- no compiler, ABI, stdlib, legacy, nominal-special-case, benchmark, or WASM
  change was made; and
- the disposable `/var/tmp` scratch tree is removed after retaining the
  census.

The external scoreboard is unchanged. The seven rows remain 6.65x-104.70x
Python and 6.95x-49.51x Ruby against the prior verified reference cohort.

## Next recommendation

Do not implement another cell-copy or frame-buffer reuse until a new inventory
shows a redundant leaf in three unlike programs.

Why: this census closed the obvious runFrame copy (unused argument literals)
and reconfirmed that the remaining volume is closed or required.

What it entails: a dispatch *representation* change (threaded loop, fused
move/invoke, narrower instruction) needs an explicit checked invalidation of
the closed frame/register route, with a production-neutral model that does not
box natives, change the semantic ABI, or add named-nominal rules. Otherwise
select a new redundant allocation leaf outside that class.

Why it is important: the bytecode mission is still the interpreter loop, but
reopening a closed register ABI without invalidation would repeat rejected
work.
