# Primitive host-array copy performance

The selected compiler4/source5 executes the complete warmed OS-pipe workload in
198500.875 ns versus 224445.930 ns for the preceding
compiler, a 11.56% reduction in elapsed time (ratio of means
0.884404). Paired cohort ratios are
0.908911, 0.876423, 0.854558, 0.920413, 0.865097; every cohort improves.
The paired ratio mean is 0.885081, with descriptive 95% interval
[0.849840, 0.920321].

Standalone handwritten native Go averages 105316.346 ns.
Able/native Go is 1.884806x elapsed time and misses <=1.02.
Every final/native-Go cohort misses the target. No older row qualification is
transferred; full v12 and application-wide performance acceptance remain open.

All ten JVM timed windows are JIT-clean and contain an active regular-entry
level4 JVMCI guest run/profile-body method. Each JVM has 320000 excluded recorded
warmups, plus 1024 pre-warm calls for each phase-label branch. Each Go process has
100 excluded warmups. Five alternating cohorts retain 4000 samples per lane,
all normal host activity, 3200500 recorded warmup checksums and
60000 sample checksums. The complete 65536-byte input creation,
OS pipe allocation, spawned writer/join, EOF read, closure and payload sum remain
in the timed call. Expected checksum is 8189175. Source compilation, launch,
installation, initial warmup, carrier holds and output remain separately excluded.
Only benchmark JVMs have 120s for initial warmup; unit roots retain 59s and fixture
children 50s. Memory remains within the original verified 3 GiB/zero-swap scope.

The channel application class graphs remain unchanged. The pipe graph has the
same 625 classes, with only its generated Host class changed. No work is removed
and no benchmark spelling or input value affects compiler eligibility. Signed,
unsigned, floating, bool, char, nested arrays and copy ownership have behavior
controls. Source5 changes only a bracket in the new oracle relative to source4;
all production/unit inputs and the selected compiler4 are identical.

Compiler: `dc4483c6dfad3d08b84916a51a2a8a5893039e37007be8eb4edcf2af9bbb60d5`.
Raw report/JIT logs/checksums: `/var/tmp/able-graal-host-array-p1qjry3t/qualification-pipe4`.
See [validation](../graal-host-primitive-array-copies-2026-11-08.json) and
[design](../../design/graalvm-host-primitive-array-copies.md).
