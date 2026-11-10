# Complete pipe application — bounded private Array construction

The unchanged complete 65536-byte pipe application now averages 166042.044 ns
versus 199502.502 ns for the paired preceding compiler: 16.77% less elapsed time,
ratio 0.832281. Every paired cohort improves; the paired descriptive ratio
interval is [0.747482, 0.918986]. All ten measured JVM windows are JIT-clean and
have active regular level4 JVMCI guest entries. Independently written standalone
native Go averages 102482.882 ns. Able is 1.620193x native Go, still above <=1.02.
Every cohort, normal host activity and full checksums remain included. Launch,
installation and initial warmup stay excluded and separately recorded. No older
application or selected-row qualification transfers to this compiler.


The native reference is independently written Go using goroutines, os.Pipe and
io.ReadAll, built by ordinary go build with GOFLAGS unset. It is not Able compiled
to Go. The unchanged workload times input allocation/fill, pipe creation,
spawned write, full EOF drain, close/join and payload checksum. Five cohorts
have 4000 measured calls per lane. JVMs receive 320000 excluded warmups per process,
Go 100; all 3200500 recorded warmup checksums and 60000 measured checksums pass.
Both output phase-name branches also receive 1024 checked untimed pre-warm calls.
All cohorts and normal background activity remain. No trimming or quiet-host
admission occurs. Actual Java execution uses the SDK binary and explicit flags
recorded in primary.json; compile/test wrappers do not wrap benchmark Java.
The verified cgroup still applies. Complete per-call clocks and recursive JIT
spans/events, with a 2ms margin, distinguish warmup from every measured window.

Only Program.class and Spawn0.class differ among 625 application classes after
normalizing the literal compiler path. The spawn class differs solely in its
generated target label. All host adapters and the other 623 classes match. Both
channel control graphs retain bytecode identity; their timings are not requalified.

Fresh diagnostic scope: the exact selected pipe JAR receives 80000 excluded
warmup calls and 40000 checksum-checked JFR calls on a virtual root. All 120000
results match 8189175. JFR records 2100 execution samples and 3211 native samples;
2060 execution and 259 native samples include the guest. Native waits stay separate.
The recording includes compilation/deoptimization events and is not qualification.
Allocation sample weights have high variance and may span warmup; they are not
exact byte accounting or a basis for an allocation-cost claim.

A separate Java-agent replay of the same JAR/input captures the actual runtime
ArgumentProfile class after 1024 checked calls. Its checksum loop is at BCI 844,
construction condition at BCI 352, and polling calls at 586/896. Of the 1068
execution samples whose leaf is Futures.poll, caller contexts are construction
989, the source append helper 49 and checksum 30. The emitted source budget is
already 1024: these samples do not imply polling on every element. Loop-head
bytecode and sampled frames also do not prove what Graal hoisted or its exact
cost. Retain the raw JFR, the captured class, class/JAR hashes and disassembly;
quantitative/native-code attribution is the next step before changing budgets.

All expensive jobs use the original common serial runner: 3 GiB maximum,
2 GiB high, zero swap, 128 pids and 8 GiB host reserve. Across
88 pre-close reports, peak observed memory is 1.324 GiB;
no OOM is observed. 4 scopes lack final
event samples, with limits verified. The census excludes cleanup's own scope and
final publication/seal/audit. Owned cache/tmp cleanup removes
1340432384 allocated bytes; the separately observed
immediate filesystem-free delta is 13729792
bytes. All source snapshots, compilers, diagnostics, raw timing/JIT records and
initial failures remain. The final external audit verifies all 43600 preceding
sealed files unchanged.

Workspace: /var/tmp/able-graal-private-reserve-xzg77e90. Source4 pins 6073 inputs; 6071 match the actual repositories.
Selected compiler3 SHA-256: 42f964b2bd971c474870b783f278d344e1423d2f52ef9f7d6a5411fa3f2d9061.
Production identity: source4-production-identity.json. Timing:
qualification-pipe3/{primary.json,review3.json,effect3.json,graal-compiler-proof3.json}.
Audit pointer: /var/tmp/able-graal-private-reserve-xzg77e90/audit-location4.json.
