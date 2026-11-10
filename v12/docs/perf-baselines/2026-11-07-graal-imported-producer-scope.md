# Imported producer helper comparison — 2026-11-07

The accepted fresh five-cohort replay uses 40,000 excluded JVM warmup calls, 100 excluded native-Go warmups and 1,000 measured calls per implementation/cohort. Mean elapsed time is 433,561 ns for Graal and 593,321 ns for native Go: **0.730736327x native Go**, with paired descriptive 95% interval **0.694387299–0.769160302** and maximum cohort ratio 0.747141997. All five timed JIT windows are clean, active Graal guest methods are verified, and every cohort and upper interval meets 1.02. All 200,500 warmup checksums and 10,000 measured checksums pass. This qualifies only this narrow row on the identified compiler.

The earlier complete 20,000-warmup replay is retained at 0.781556260x and remains unqualified: one cohort contains output-library JIT events. The fresh replay repeats all cohorts with a longer initial warmup; no program, native reference, harness, JVM profile, host policy or timing gate was changed. The older static-forwarding compiler and its short unranked comparison are withdrawn and do not establish the selected compiler's speed.

The baseline is direct handwritten Go, compiled by native `go build`; it is
not the Able Go compiler. The independent one-million-iteration checksum is
500000500000000000. Definition, launch and initial warmup are excluded.
Normal background host activity is permitted and all cohorts are retained.

Evidence: `/var/tmp/able-graal-array-capacity-gaitha2j/producer-jit-replay5/primary.json` and `review1.json`;
the failed qualification remains under `producer-jit-replay4`. Native binary
and compiler ELF hashes are in `producer-native-artifacts5.json`.
Compiler SHA-256: `6c4cfaa4d4fa381545e6b02c6f868e4f9da9927b851a57ebd45f6031ad9d0756`.
Native reference source SHA-256: `8560812ecc3bfe04fc6d76f566919ec6bb85d33723b01365f7e2effeb59abc53`.

This adds one qualified narrow workload, not a refreshed aggregate score.
The preceding comprehensive compiler had 38/41 qualified selected rows;
its rendezvous/pipe application misses and JIT-window problems remain work.
Full v12 and application acceptance are not established.

See [design](../../design/graalvm-imported-producer-scope.md) and
[validation](../graal-imported-producer-scope-2026-11-07.json).
