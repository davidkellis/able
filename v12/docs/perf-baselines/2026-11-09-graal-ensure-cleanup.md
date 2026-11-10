# Exception cleanup versus standalone native Go

Date: 2026-11-09
Compiler: 93053bd02a7467ddf7b36335b0f78e78a3f5bb2cbf6f00aa5d96395483d86b8b.

| Workload | Graal ns | Native Go ns | Graal/Go | Qualified |
| --- | ---: | ---: | ---: | --- |
| 1000 successful cleanups | 193.925 | 1614.756 | 0.120096 | True |
| Complete 65536-byte OS pipe | 169261.472 | 100552.283 | 1.683318 | False |

Cleanup cohort ratios: [0.11651139309541181, 0.12355829293439022, 0.11839935474101604, 0.11961467459933944, 0.12237920676291386].
Descriptive paired 95% interval: [0.11651753355651683, 0.12366763529671172].
All five JIT windows clean, with active regular-entry level-4 JVMCI guest methods.
The native Go helper can inline and directly increments the cleanup counter;
it incurs no defer overhead for this non-panicking body. Every run checks the
full sum and cleanup count, yielding 500500. This is the adapter's default reference.

Final cleanup: 320000 excluded JVM warmups, 100 excluded Go warmups and 4000
samples/lane in each of five cohorts. All 1600500 warmup and 40000 timed checksums
pass. Warmup, compiler/launch/install, output and carrier holds are outside calls.
Ordinary native go build has GOFLAGS unset. SDKs: GraalVM Java 25.0.4 and Go 1.26.5;
CPU 0 and one active processor per lane. Normal host activity and every cohort remain.
Only benchmark JVMs receive a 240-second initial-warmup deadline.

The pipe includes allocation/fill, OS pipe creation, producer spawn, EOF drain,
close/join and checksum 8189175. All 3200500 warmup and 60000 sample checksums
pass. All ten JVM windows are clean. Trial/base ratio of means is
1.040892; paired ratios are [1.0784747258685068, 1.0810706656705764, 0.8695341294054958, 0.984703712849936, 1.2077366963272733].
Its descriptive interval is [0.8880732764505467, 1.2005346955981688].
No pipe gain is established and the 1.02 target is missed.

The earlier cleanup comparison uses Go defer and 20000 JVM warmups. It observes
711983.862 ns before and 248.147 ns after;
two candidate windows compile ForkJoinPool.runWorker, so it remains unqualified.
The stricter direct reference above supplies final cleanup qualification.

Source1/6119 binds paired cleanup and pipe. Final source2/6120 changes benchmark
metadata/default reference only; compiler/runtime inputs and binary are identical.
The direct comparison is fresh on source2. Actual-checkout binaries have correctness
smokes, without transferred timing qualification. Broader v12 and performance
acceptance remain incomplete; old benchmark qualifications keep their own scopes.

Evidence: /var/tmp/able-graal-ensure-scratch-h0f5k3ts/qualification-direct and qualification-pipe.
Design: ../../design/graalvm-ensure-scratch-initialization.md.
