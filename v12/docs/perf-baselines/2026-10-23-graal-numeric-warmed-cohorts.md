# Numeric backend warmed kernel measurements

Date: 2026-10-23. Five independent alternating cohorts; 10 warmup and 10 timed runs per implementation/process. GraalVM runs generated and runtime-defined code. Checksums are independently computed in Python and checked on every native Go/JVM warmup and timed run.

This is a pilot kernel corpus. Full v12 conformance and the <=1.02 native Go target are **not established**. The four array rows and floating arithmetic miss even the point-estimate runtime limit. Initial source compilation, dynamic installation, and warmup are excluded from steady timings and retained separately in the JSON. The JVM and Go process use the same pinned CPU and one active processor. No verification tests ran concurrently.

| Kernel | Native Go ms | JVM ms | JVM / Go | Paired process ratios min–max |
|---|---:|---:|---:|---:|
| arithmetic | 2.622 | 2.582 | 0.985 | 0.964–0.992 |
| array | 1.364 | 2.158 | 1.582 | 1.559–1.633 |
| bool_array | 3.662 | 4.655 | 1.271 | 1.167–1.343 |
| text_array | 3.080 | 3.565 | 1.157 | 1.148–1.171 |
| wide_array | 5.497 | 10.175 | 1.851 | 1.728–1.902 |
| text | 10.155 | 3.374 | 0.332 | 0.330–0.334 |
| float_arithmetic | 1.147 | 1.679 | 1.464 | 1.442–1.477 |

All kernels execute through a stable typed dynamic call site; native Go controls use direct calls and may inline. Float arithmetic uses f64 JVM instructions and a checked cast back to i64. The language requires that cast to check range; generated-code analysis is still needed to eliminate redundant checks on proven ranges. The benchmark does not remove those checks from Able or add work to Go.

The loop accumulator/index now explicitly use i64 in Able, preserving the native reference ABI after correcting the language literal default to i32. The arithmetic/array/text algorithms are unchanged. This source change and the new float workload mean historical raw files must remain distinct.

This record predates the separate local-array tableswitch experiment. Compiler, generated JAR, harness, and all source hashes, JDK/Go versions, JVM flags, affinity, installation timings, allocations, and raw process records are in the adjacent JSON. Formal warmup stability and broad application-level parity remain open requirements.
