# Semantic bytecode three-application earliest divergence: no-go

Date: 2026-08-17

Decision: reject the proposed shared interface/callable/nominal owner and retain
no live code. The three failures are not explained by one general semantic
rule.

## Earliest divergence

With only the existing test-owned empty argument mask, three restored runs
reproduced the same boundaries:

| Application | Earliest stable observation |
| --- | --- |
| `concurrent_audio_voices` | Completes with zero ordinary crossings; phase checksums, final phases, and final steps match the canonical lane, while envelope/amplitude-derived totals and checksums differ. |
| `concurrent_scene_tiles` | Completes with zero ordinary crossings; minimum and maximum distances match the canonical lane, while shader/intensity-derived bright counts, energy, and checksums differ. |
| `concurrent_packet_codecs` | After 4,095 successful `DecodeStep` values, the next `DeltaCodec.decode` returns `nil`; `decode_stream` then rejects field access on a non-nominal value. |

Audio and scene therefore first diverge in captured-callable-derived values,
after interface receiver selection and nominal geometry/state are already
correct. Packet first diverges earlier in stream construction and propagation,
not in interface selection, validator evaluation, or nominal `DecodeStep`
construction.

## Packet isolation trial

A production-neutral trial coerced the result of an ordinary function declared
`void` to the semantic void carrier. This exposed the packet chain:

1. Kernel `Array.push` ends in a no-else `if`. The flow image can return `nil`
   even though the function is declared `void`.
2. `push_word` evaluates `bytes.push(...)!` twice. The first leaked `nil`
   triggers propagation and skips the second write.
3. A direct deterministic probe built a 4,096-field delta stream with 4,096
   bytes instead of the required 8,192 bytes.
4. Packet decoding consequently receives 4,095 valid steps and then `nil`.

With declared-void coercion enabled, three runs produced the exact canonical
packet output with zero ordinary crossings:

```text
16384:16384:14631:10237:2,50,2981,71:65529,65533,9377,65525:478531,117243,169364,286880:610256,204520,462962,420944:695740,94433,664404,109032:8192,3072,8192,3075:52196,22170,3486,31658:0,0,0,0:52015:505771
```

The same three candidate runs left audio and scene byte-for-byte at their
prior verifier mismatches. The candidate therefore corrected one application,
not all three, and failed the authorized broad gate.

## Restored verification

The declared-void trial, direct probe, and all temporary diagnostics were
removed. Three restored runs passed the frozen rejection guards in 10.515
seconds: audio and scene reproduced their exact mismatching outputs, packet
reproduced its exact nominal-value boundary, and no ordinary interpreter
crossing was introduced. No runtime, semantic ABI, compiler, CLI, stdlib,
language, dependency, nominal special case, benchmark-specific rule, or WASM
change remains from this tranche.

## Next tranche

Complete production-neutral captured-callable binding and invocation
feasibility across `concurrent_audio_voices`, `concurrent_scene_tiles`, and one
unlike current application selected by inventory because it uses the same
general callback boundary and already reaches zero-crossing semantic
execution. Compare factory arguments, frozen capture names and operands,
BindingCell identities, callable arguments, and the first returned scalar
against the canonical bytecode/tree-walker lane. Require three deterministic
runs and one name-independent rule across all three before authorizing live
code.

Keep the declared-void correction as a separate, checked one-application
finding; it may be reconsidered only after two unlike programs independently
demonstrate the same return-contract defect.

This is important because audio and scene provide the largest remaining shared
correctness signal. Correcting their callback boundary would admit two broad
applications without boxing or interpreter crossing, while the third program
prevents a benchmark-family or source-shape special case.
