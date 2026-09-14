# Semantic Bytecode Retained Frontier Selects Primitive Result Aux Predecode

Date: 2026-08-18

Decision: retain no production or test code and select repeated primitive
result-type normalization as the next production-neutral feasibility target.
The exact eligible owner is the integerBinary -> auxForType ->
integerAuxForName -> baseTypeName path. Every executed integer operation
currently recovers an integer aux from a result-type string even though
compileCode has already predecoded that string into its runtime-private
executable instruction.

This tranche changed no executor, heap, ABI, compiler, stdlib, legacy runtime,
selection, language, dependency, nominal special case, benchmark rule, or
WASM path.

## Immediate question

The retained comparable global key removed the owner selected by the preceding
frontier. The question was which exact non-closed owner is now largest across
at least three unlike programs.

Five simultaneous CPU/allocation profiles were collected for each of audio
voices, packet codecs, scene tiles, state machines, stateful pipeline, and tree
folds. Every one of the 30 measured processes used the exact retained binary,
hit its isolated image cache, selected semantic bytecode before evaluation,
produced its stable output hash, and passed its external verifier.

The refreshed intersection selects primitive result aux recovery. It is a
general primitive lowering/runtime-predecode rule: executable instruction
construction can compute a known integer aux once, retain the original type
string and an explicit unknown state, and let integer execution use that aux
with the existing operand-derived fallback. It does not specialize any
application, container, or non-primitive nominal type.

## Measurement protocol

The executable SHA-256 was
ceb4a48d00f5b94ea81abbe82beac32efc78b53563fc225194dcc3c94b2795a2,
exactly matching the retained global-key binary. Runs were serialized on
logical CPU 15 with GOMAXPROCS=1, GOMEMLIMIT=2GiB, a 120-second timeout,
disk-backed /var/tmp, one isolated warm-up per application, and five fresh
profiled processes per application. CPU and allocation profiles were captured
together and merged only within one application. The active workstation's CPU
load was not an admission gate.

The 30 measured rows are retained in the sibling raw-runs TSV with SHA-256
1296a0d06b03f0300b2143ef8fcaaca510c9408a0372d7d828125045c802205d.
The merged owner summary is retained in the sibling summary TSV with SHA-256
6974961d96052f50c34a7ad533180ec50014cbf20318c44bb56b1a85923bdc13.

## Refreshed frontier

CPU values for the selected owner are inclusive samples under
integerAuxForName only when the stack also contains integerBinary. This
isolates primitive result-type recovery from unrelated member/type-name work.
Allocation values are complete merged alloc-space totals across the five
profiles. The selected owner allocates no sampled bytes.

| Application | CPU total | Result-aux CPU | Reach | Allocation total |
| --- | ---: | ---: | --- | ---: |
| Audio voices | 6.92 s | 0.16 s | yes | 826.03 MiB |
| Packet codecs | 5.40 s | 0.03 s | yes | 419.17 MiB |
| Scene tiles | 2.11 s | 0.03 s | yes | 338.90 MiB |
| State machines | 0.80 s | 0.02 s | yes; direct function sample below floor | 157.53 MiB |
| Stateful pipeline | 2.68 s | 0.02 s | yes; direct function sample below floor | 5,488.93 MiB |
| Tree folds | 1.11 s | 0.02 s | yes; direct function sample below floor | 198.38 MiB |
| Aggregate | 19.02 s | 0.28 s | 6/6 | 7,425.13 MiB |

The selected subtree owns 1.47% of the merged CPU corpus. Its baseTypeName
child owns 0.22 sampled seconds and performs TrimSpace, generic stripping, and
qualified-name stripping on an already stable instruction result type. The
bare integerKind function owns another 0.15 seconds, but disassembly confirms
that Go already emits a bounds check plus jump table for its switch. It is not
selected independently.

## Selection gates

Larger repeated samples were excluded before selection:

- runFrame, frame store/binding refresh, and their descendants are closed
  frame/register routes;
- resolveMember, getMember, and baseTypeName samples outside the selected
  integerBinary stack are closed member/index/type-name routes;
- the remaining 426.56 MiB of cloneFields samples are mutable Heap.Resolve
  snapshots and retain their copy contract;
- NewFields, heap slots/layouts, struct objects, and backing storage are
  required semantic state;
- 748.94 MiB of legacy small-integer-box cache initialization is fixed
  interpreter-package ballast;
- the 5,035.11 MiB HostRegistry.Update sample appears only in stateful
  pipeline and fails the unlike-program gate;
- cloneProgramImage, parser, loader, decode, validation, and profiler setup are
  launch work; and
- Go allocation, GC, cgo, maps, strings, and byte mechanisms are not one exact
  removable Able owner.

The selected path clears the gate because it is reached by all six unlike
programs, is confined to primitive result metadata, and can be moved from the
execution loop to existing runtime-private instruction predecode. The fallback
must remain for empty, non-integer, generic, qualified, and otherwise unknown
type names.

## Verification and scope

- all six isolated warm-ups selected and verified;
- all 30 measured processes were warm-cache hits, selected before evaluation,
  produced one stable output hash per application, and passed verification;
- the exact six-application and governing parity/crossing guards passed
  together in 25.189 seconds and retain zero ordinary crossings;
- the guard command's complete wall time was 25.70 seconds with 189,008 KiB
  peak RSS;
- the complete scratch tree peaked at 285 MiB on disk-backed /var/tmp;
- no source or test file changed, so a broad code suite was not required for
  this selection-only tranche; and
- the exact disposable scratch tree is removed after retaining this evidence.

The external scoreboard is unchanged because its selected bytecode rows still
measure the legacy default engine, while this work concerns the opt-in
semantic-bytecode runtime.

## Next recommendation

Build a production-neutral primitive-result-aux feasibility model and exact
six-application reach inventory before authorizing a live A/B.

Why: result-type string normalization is the largest exact eligible owner on
the current retained binary. Profiles prove broad CPU reach, but not the exact
distribution of known integer result types, fallback types, comparisons,
wide-integer operations, or unary operations.

What it entails: inventory executable OpUnaryValue and OpBinaryValue
instructions by predecoded result type across the six applications; model a
runtime-private integerAux plus known flag on executableInstruction; prove
parity for signed/unsigned widths, aliases, qualified names, generic text,
empty/unknown types, comparisons, casts, wide integers, indirect aux bits, and
operand-derived fallback. Keep the observer and model out of production. Only
after the model proves full parity and broad reach should a live candidate
face interleaved repeated A/B timing, allocation profiles, external verifiers,
and the zero-crossing guard.

Why it is important: moving stable primitive type metadata out of the hot loop
brings semantic bytecode closer to native typed execution without boxing,
crossing into the interpreter, changing the semantic ABI, or creating a
non-primitive nominal fast path.
