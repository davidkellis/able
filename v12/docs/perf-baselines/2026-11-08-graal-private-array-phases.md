# Private Array phase — unshipped native Go comparison

Both implementations use unchanged sources, 65536 bytes and checksum 8189175.
The native reference is standalone handwritten Go built by ordinary go build.
The trial is not applied to the checkout.

| Implementation | Mean ns | Elapsed / native Go | Clean JIT windows | <=1.02x qualified |
| --- | ---: | ---: | --- | --- |
| Native Go | 107568.5 | 1.0 | N/A | Baseline |
| Actual current compiler | 362709.9 | 3.371898 | 4/5 | No |
| Private-phase trial | 345169.5 | 3.208835 | 5/5 | No |

The trial/current mean is 0.951641; its paired descriptive
interval is 0.880067–1.029553.
Four of five cohorts are faster and one regresses. The 4.84%
lower mean is uncertain, so the prototype is withdrawn. One current-compiler
window has late VirtualThread compilation. The preceding current-code pipe
result of 3.330562x with five clean windows retains its own ranked scope.

Each JVM has 80000 excluded warmups; Go has 100. Five alternating cohorts have
1000 samples each. All 800500 warmup and 15000 measured checksums pass. Every
cohort and normal host activity is retained. Initial launch/install/warmup are
separate. SDK Java uses -Xbatch, CPU 0, one logical processor and a 512 MiB heap
within the original serial 3 GiB/zero-swap cgroup and 8 GiB host reserve.

A preceding no-op application experiment was interrupted after its class-control
check. All completed/partial timing records remain unqualified and separate.
The fresh baseline JFR profile is also unranked. Neither changes performance
qualification. Full normative v12 and application-wide native-Go acceptance
remain incomplete.

[Design and validation](../../design/graalvm-private-array-phases.md).
