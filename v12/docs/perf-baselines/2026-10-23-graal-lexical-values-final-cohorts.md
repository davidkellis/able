# Lexical/value conformance and scalar forwarding: verified cohorts

Date: 2026-10-23. **Full v12 conformance and the warmed 1.02 native Go limit remain unmet.**

The final compiler passes 86/286 exec fixtures (previous checkpoint: 40), with no regressions among the previous passes. Remaining: 188 compile failures, one observable mismatch, ten unverified diagnostic cases, and one unverified setup case. All 227 numbered spec headings still require normative review. No shared fixture or spec expectation was changed.

Five independent alternating process cohorts compare native Go, a compiler control, and the retained compiler. The control differs only by disabling the scalar store/read forwarding call using a Go build overlay. Every process has ten warmups and ten timed runs: 1,350 independently verified warmup results and 1,350 timed results across nine kernels. JVM launch, artifact generation, runtime source compilation, publication, and JIT warmup are excluded from steady timing and retained separately in the JSON. Correctness/build work finished before timing.

| Kernel | Go ms | Control ms | Retained ms | Retained / Go | Control / retained |
|---|---:|---:|---:|---:|---:|
| arithmetic | 2.622 | 2.597 | 2.582 | 0.985 | 1.006 |
| array | 1.355 | 2.146 | 2.151 | 1.587 | 0.998 |
| bool_array | 3.546 | 4.640 | 2.862 | 0.807 | 1.622 |
| text_array | 3.086 | 3.586 | 3.584 | 1.161 | 1.001 |
| wide_array | 5.453 | 9.200 | 8.585 | 1.574 | 1.072 |
| wide_bool_array | 1.985 | 2.452 | 1.340 | 0.675 | 1.829 |
| wide_text_array | 3.471 | 4.566 | 4.621 | 1.331 | 0.988 |
| text | 10.308 | 3.443 | 3.459 | 0.336 | 0.995 |
| float_arithmetic | 1.143 | 1.673 | 1.678 | 1.468 | 0.997 |

Boolean kernels improve 1.622x and 1.829x versus the control, and both run faster than native Go in this experiment. The wider integer-array kernel improves 1.072x. The other rows have no established improvement; their small differences are retained, including regressions. All array kernels retain zero steady backing allocations.

Five rows still fail the <=1.02 ratio: array, text_array, wide_array, wide_text_array, and float_arithmetic. These point estimates cover bounded dynamic-call kernels, not representative applications or full-language performance. Initial warmup is explicitly excluded; general warmup/uncertainty admission and application coverage remain open. No average can clear an individual missed row.

The forwarding proof requires a non-escaping scalar array, an identical pure typed index built from immutable primitive parameters/constants, and no intervening writes or unknown effects. Captured cells, all parameter writes (including destructuring), calls, deferred execution, and control flow conservatively invalidate or disable forwarding. The original write still checks its complete index and performs the mutation. The read reuses its unique staged RHS without dropping effects, exceptions, or reference identity.

Other retained changes implement lexical bindings, void/nil and logical values, assignment results/atomic patterns, function and local-lambda inference, for-pattern results/captures, typed range endpoints, package union identities, recursive nominal layout reservation, and source-located JVM/dynamic errors. See [the design and remaining gaps](../../design/graalvm-lexical-values-conformance.md). Callable signatures survive declaration collection so later-declared consumers can constrain earlier lambdas.

Validation on the final source: short JVM suite passes in 12.650s; native Go comparison group passes in 50.162s with two explicitly unavailable oracles (Euclidean error-message omission and failed statement destructuring). Both have independent active Graal spec-output tests. Vet passes. All JVM Go/Java source files are below 1,000 lines. The repository wrapper still fails the inherited frontier hash census (recorded 96dcfc3a..., current c5077f06...); historical evidence was preserved.

The ensure-error fixture remains a recorded observable mismatch: it expects no stderr, while the JVM prints the uncaught error and source position required by spec 15.3. Unsupported/unverified cases are never passes.

Adjacent JSON retains toolchains, flags, CPU affinity, hashes, per-process warmups, steady timings/allocations, cold costs, and independent checksums. The matching verified source manifest and conformance report use the same compiler hash. Immutable executables: `/var/tmp/ablegraal-v12-lexical-values-verified` and `/var/tmp/ablegraal-v12-lexical-values-control-verified`; source snapshot: `/var/tmp/able-graal-lexical-values-verified-source`. Earlier lexical/value pilot records remain separate historical evidence.
