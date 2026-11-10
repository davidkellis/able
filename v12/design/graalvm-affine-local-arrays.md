# Reconstructing proven local integer arrays

This optimization extends the existing Array literal/indexing storage-elision
proof. It applies to primitive integer elements through the same syntax/kernel
boundary, with no nominal container or workload-name rules.

The compiler recognizes literal values of the form `base + offset`, where every
element references the same uncaptured primitive local or is constant, and the
offsets form an arithmetic progression. It keeps every original initializer and
its checked arithmetic in source order. Indexed reads can then reconstruct the
already validated value from the saved first element, stride and checked index.
The reconstruction uses internal bit arithmetic; it cannot introduce an Able
overflow because its result equals an original element of the validated array.
The saved first element is independent of later reassignment to the base local.
Floats, wide integers and characters are not admitted by this proof.

The enclosing storage-elision proof already rejects aliases, escapes, captures,
resizing, replacement, unknown uses and user-defined methods that would change
the meaning of kernel metadata operations. The additional affine proof admits
only direct function-body indexed stores. Conditional, repeated and nested
stores retain the existing scalar representation. Each admitted store retains
its RHS and full-width index in dedicated locals after the original RHS-first
evaluation and bounds check. Later reads check these ordered stores from newest
to oldest before reconstructing an unchanged element. Thus a write to element
zero does not overwrite the saved base, and later stores correctly supersede
earlier stores to the same index.

Initializers with effects, different bases, captures or non-affine offsets use
the previous selection path. Full-width negative and large indexes still raise
the same IndexError. The existing dominated-store forwarding proof remains
valid: it reuses the completed store's RHS, not an obsolete original element.

Focused JVM checks cover positive/zero/negative stride, base reassignment,
dynamic and repeated stores, reads of every element, unsigned results crossing
the signed carrier boundary, initializer overflow, bounds, RHS/index order and
conditional/loop/nested/captured fallbacks. A non-affine 17-element test retains
actual tableswitch coverage; a separate affine test verifies that its generated
method contains neither the selection tree nor Array storage.

Compiler `/var/tmp/ablegraal-v12-affine-array-current` has SHA
`d3120d3201293e6e084aa99236bdf10a19add6f7e82bc4ea8b64a239acb253e9`.
Its independent rebuild matches, vet passes and JVM short tests pass in 80.269 s.
The corrected canonical corpus remains 302/373 with 46 compile failures, all
373 prior inputs and pass sets unchanged, and no compiler panic. This does not
extend the numbered-spec coverage review.

## Measured result

The paired comparison excludes 200 recorded warmups and retains 100 timed
samples in each of five alternating cohorts. The small-array workload takes
0.827176x native Go and 0.771951x the preceding JVM. The wider-array workload
takes 0.499951x native Go and 0.401029x the preceding JVM. Every cohort improves
over the preceding JVM. All 6,000 warmup and 3,000 timed checksums match.

A separate complete 44-workload window passes 26 rows at the <=1.02 native
limit, compared with 24 for the preceding compiler. Every workload compiles and
every checksum matches. The full-window array ratios are 0.838838 and 0.508897;
18 rows still miss. Both full windows use the same benchmark inputs, native
controls and timing harnesses. They retain 192,000 excluded warmup and 186,000
timed checksums; the paired two-row experiment is counted separately.

Regular rows use 200 warmups/100 samples/five cohorts; await uses the previously
justified fixed 1,000/5,000/five window. Launch and source compilation are outside
the score, while normal GC and every timed sample remain included. String is
1.929616x native Go and the weighted float context 1.189175x in the current full
window. Full v12 and the universal performance target remain unmet.

Earlier incomplete 44-row attempts retain their setup failures. The first
omitted the pilot modules; the second supplied module roots without the kernel.
The final runner includes both pilot roots and the canonical bundled kernel,
and short checksum probes verified all six affected workloads before full
measurement resumed. No failed row was silently counted as a pass.
