# Nullable dynamic field profiling

Date: 2026-10-31. All three trials are rejected. Full v12 and warmed execution
within 1.02 of matched native Go remain incomplete.

The baseline is assignment-conversion compiler
`b03b26486a04a41565796af89aa3b7b7d4bf278bb78b8b5cde79d84db227953b`.
The existing nullable-field source, native algorithm and checksum remain unchanged.
The hot methods are the generated `Program$ArgumentProfile` bodies, rather than
the public forwarding method. Delayed JFR and compiled machine code confirm that
the baseline loop samples field projection and its surrounding branches, with
no sampled FieldValue or Long allocation after warmup. Absence of allocation
samples is not an exact zero-allocation proof.

Three independent paired comparisons use five alternating cohorts, 5,000
excluded calls and 100 samples per implementation per cohort. Read-only monitors
admit each window after 60 seconds without build/test work and observe no such
interference throughout measurement. All warmup and timed checksums pass.

| Trial | Trial / baseline | Trial / native Go | Disposition |
| --- | ---: | ---: | --- |
| Checked receiver cast | 0.992260 | 1.416401 | Mixed cohorts; no reliable gain |
| Flatten nil/open-value join | 1.002586 | 1.433471 | No gain |
| Cache immutable receiver capability | 1.419983 | 2.067578 | Consistent regression |

The cast keeps invalid receivers as Able FieldError values. The join uses the
existing semantic leaf for nil. The capability cache records the immutable
NominalFields receiver, while each projection still reads live contents. These
are general mechanisms; none branches on a benchmark or nominal type name.
Their semantic controls pass. Their performance does not justify selection.
All production source changes from these trials are restored byte for byte.

The cache regression has 416 JFR Long-allocation samples in the specialized
loop; the corresponding baseline recording has none. It therefore damages
scalar replacement on the sampled path. Allocation weights cannot be used as
an exact rate here: the first recording events include bytes accrued before
recording begins and charge them to profiling startup allocations.

Both 1,000 and 5,000 fixed warmup counts leave some Able channel/forwarding
helpers compiling during the following diagnostic recording. At 5,000 calls,
examples include RawSync.channelReceive, Program.run, Chan.close and channel
buffer helpers. The loop body has reached Graal's top tier, but the complete
call still needs phase verification. These paired means remain diagnostic;
no full warmed-performance qualification is claimed, even for the quiet windows.

Raw sources, executables, samples, monitors and the first profile are under
`/var/tmp/able-graal-nullable-profile1`; the paired post-5,000-call JFR,
compilation logs and machine code are under
`/var/tmp/able-graal-nullable-profile2`. The final evidence manifest retains
their hashes and replay commands. All preceding benchmark inputs remain intact.

Next inspect the observed receiver/type checks with finer instruction profiling
and retain the baseline's virtualized snapshots. Establish warmup from actual
compilation activity before another performance acceptance run. Caching an
immutable property or removing a wrapper does not guarantee better generated
machine code. Keep the slower trials as counterexamples.
