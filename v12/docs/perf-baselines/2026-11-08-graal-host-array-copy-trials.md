# Primitive host-array copy comparisons — withheld

Concrete Arrays now format recursively for print and interpolation under v12
section 6.12.0, including nested/nullable/result values, primitive widths,
characters, void, functions and existing element Display behavior. Formatting
evaluates its argument once, reads elements in order, retains the initial buffer
and length, and propagates raised Display failures. New alias/growth probes
match both unchanged production Go modes. Future elements retain handle views.
The shared fixture printer now matches the existing CLI for these Array values.

All 334 checker roots, 520 selected Go roots and 243 selected JVM roots pass,
plus the final alias/Future root with two subtests (244 JVM roots total).
All 183 AST fixtures pass in both modes under the unchanged warn harness.
All 543 strict shared exec fixtures pass in both modes and both harnesses
(2172 explicit passes). Fresh JVM compatibility is 524/543, preserving every
preceding source/oracle/outcome; nine raw errors and ten default diagnostic
cases remain. Ten exact strict diagnostics, scoped vet, identical rebuilds and
actual-checkout focused/new-fixture tests pass. The required wrapper retains
three inherited fingerprint/admission preflight failures.

The broad unit/Go-fixture scopes use source7. Final source8 adds only one
regression file; all production, prior test, fixture and oracle bytes match.
Its alias/Future regression, rebuild, JVM corpus, strict diagnostics, app controls
and actual-checkout checks are fresh. Final completed scopes have no skips;
the initial unconfigured ownership observer and corrected rerun are retained.

Two primitive host-copy variants remain unshipped. Five alternating cohorts
per comparison use 80000 JVM/100 Go excluded warmups and 4000 samples/lane.
All recorded checksums pass. Direct copying is 3.274798x native Go with paired
trial/base interval 0.934050–1.053453. Aggregate validation is a descriptive
3.098717x with interval 0.856813–1.057538 and late IO-poller compilation in
four trial windows. Neither proves a reliable gain or meets 1.02. The latest
clean actual baseline is 3.241999x in its own compiler/workload scope.
All 1343 final application class instances match W13 after only compiler-path
normalization; five checksum smokes/app are unranked, not new qualification.
Handwritten native Go remains the denominator. Full normative v12 and the
application-wide <=1.02x target remain incomplete. JVM tasks remain virtual threads.

Next: shared formatters for recursive/open producer graphs and nominal fallback
rendering; remaining source/oracle, context and native/free-selection work.
Audit actual specialized append/copy loops and kernel effects, including scheduler
polling, before another performance change. Preserve aliases, growth, numeric
and error prefixes, selected callables and progress. Wider void-union coercion,
inferred/top-level propagation and nil/void Error implementations remain open.

Design: `v12/design/graalvm-recursive-array-formatting.md`.
Validation: `v12/docs/graal-array-formatting-2026-11-08.json`.
Performance: `v12/docs/perf-baselines/2026-11-08-graal-host-array-copy-trials.md`.
Workspace: `/var/tmp/able-graal-host-array-copy-08ded_1u`; source8 (6034 pinned inputs,
6032 mapped actual inputs), compiler8 `4a745616a84b12aa3e4c2b24ec7e3c9c8a9155b71a08bc65a6eee94b0187d6d4`.
All heavy jobs use the original serial 3 GiB/zero-swap scope and 8 GiB reserve.
Peak observed memory is 1.201 GiB; no OOM is observed. Owned cache/tmp
cleanup removes 2045497344 allocated bytes; immediate
filesystem-free change is 371245056 bytes. All 26517 preceding
sealed files verify unchanged. Spec, canonical stdlib and archives are untouched.

The full review, raw records, JIT XML and paired intervals are retained in the
workspace. No cohort is removed and no application timing qualification transfers
by artifact identity. The independently implemented formatting feature is unranked.
