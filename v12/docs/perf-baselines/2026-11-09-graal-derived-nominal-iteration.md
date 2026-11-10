# Derived nominal iteration: complete native-Go comparison

Date: 2026-11-09
Selected compiler: 8118b072782bf409415deed6aeafc63e15f9f8ebd0c7c4f067532870a2ad56b2.

| Complete workload | Graal mean ns | Native Go mean ns | Graal/Go | Qualified |
| --- | ---: | ---: | ---: | --- |
| OS pipe, 65536 bytes | 208562.243 | 104572.917 | 1.994419 | False |

Five retained cohort ratios: [1.7090126519948046, 1.6126937060932023, 3.16921026594546, 1.6248009040656648, 1.8846433439821049].
Paired descriptive 95% interval: [1.1774255122667454, 2.8227188365657487].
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

Evidence: /var/tmp/able-graal-derived-iteration-7yut7gcr/qualification-pipe.
Review SHA256: 761921d1c30c774246d38ede51d610efab965c41bd76e3603de7bfc598184d79.
Source inventory: /var/tmp/able-graal-derived-iteration-7yut7gcr/source.json (6114 inputs).
