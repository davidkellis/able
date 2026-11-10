# Concrete Self in derived iteration: complete native-Go comparison

Date: 2026-11-09
Selected compiler: 8d4a93000f87105d3c8316ab165c49e422b26f6190a956856a7023d057189051.

| Complete workload | Graal mean ns | Native Go mean ns | Graal/Go | Qualified |
| --- | ---: | ---: | ---: | --- |
| OS pipe, 65536 bytes | 194016.381 | 110916.182 | 1.749216 | False |

Five retained cohort ratios: [1.7800402518913443, 2.023924885769511, 1.7499794164866445, 1.508648207830699, 1.6966769027689763].
Paired descriptive 95% interval: [1.5220503749350198, 1.9816574909638505].
All timed JIT windows clean: True.
Each window has an active regular-entry level-4 JVMCI guest method.

Both lanes allocate/fill, open an OS pipe, spawn a producer, drain through EOF,
close/join and sum all bytes (checksum 8189175). Native Go is independently
handwritten and ordinarily built with GOFLAGS unset, with no Able implementation.

Per cohort: 320000 excluded JVM warmups, 100 Go warmups and 4000 measured samples
per lane. All 1600500 warmup and 40000 timed checksums pass.
Harness phase/carrier warmups and holds are outside calls. All cohorts and normal
host activity remain. Recursive JIT event/span review uses a 2 ms margin.
Only benchmark JVMs receive a 240-second initial-warmup deadline; test roots
retain 59 seconds and fixture children 50 seconds.

Recorded SDK: GraalVM Java 25.0.4; native Go 1.26.5. CPU 0, one active processor
per lane. Original serial 3 GiB/zero-swap scope with 8 GiB host reserve.
No runtime optimization was made here; no difference is attributed to this
checker correction. No old qualification transfers. Full v12/<=1.02x remain unmet.
The separate actual-checkout compiler is correctness-checked, not timed.

Evidence: /var/tmp/able-graal-self-iteration-profile-r_ke_2by/qualification-selected-pipe.
Review SHA256: e5ad8d072b7e5fdba26f008465a19bfe86121d545a9c89591ae99066cbf922d6.
Source inventory: /var/tmp/able-graal-self-iteration-profile-r_ke_2by/source.json (6118 inputs).

The separate append chunk experiment is withdrawn: observed trial/baseline mean
ratio 1.262701, slower in every cohort, with one dirty baseline JIT window.
All experiment rows and its source/compiler snapshot remain separate. It is not
the selected backend and contributes no qualification to this record.
