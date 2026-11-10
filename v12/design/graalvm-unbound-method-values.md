# Unbound method values and inference boundaries

Status: selected language fixes and full validation are recorded in the dated
baseline. The first full-suite candidate is rejected. Full v12 and universal
warmed 1.02 remain unmet.

## Typed method values

V12 methods are ordinary first-class functions (7.4.3 and 9.3). A single generic
inherent export can now be stored and invoked at multiple receiver/method types.
Its signature view alpha-renames owner and method parameters separately and
substitutes Self with the receiver pattern. Header and dependent requirements
remain in the invariant callable scheme. Whole-receiver requirements retain
canonical subject/interface shapes. The original source AST/body is not rewritten.

Concrete demands call the existing bindMethodTarget. It owns visibility,
receiver reconstruction, caller evidence, body names and method emission. Family
bridges directly invoke those queued methods. Repeated direct and held calls do
not emit duplicate method bodies. Mono/overloaded exports use complete callable
contexts; unresolved overload families without a context remain open.

Receiver evidence can originate in an enclosing constrained method rather than
its declaration package. Retain the actual argument's metadata and the caller
scope through demand closure. Reconstructing a plain nominal type loses private
Self evidence. Tests exercise forwarded calls and both private first-use orders.

Callable families share their runtime JVM interface. Static types separately
retain their source binder rules, so registering an implicit-owner method cannot
change another function's explicit generic arity. Adapters belong to the common
ABI family and are cached by the concrete projection plus bound/proof identities.
Per-source adapter counters previously collided on identical family class names;
proof-free keys could reuse the wrong private implementation. Typed bridges keep
those distinctions at compile time without a runtime reflection layer.

## Probe isolation and contexts

The Go lambda probe has no imported declaration environment. It can infer a
foreign nominal name as a free parameter and attach a wildcard type argument to
an ordinary call. Restore all original call TypeArguments when the probe exits,
including original explicit arguments. Only requested lambda annotations escape.
Defer ordinary contextual lambdas until concrete inputs and expected results have
bound generic parameters. The preceding eager pass depended on leaked checker
arguments for narrow callback results and their array classes.

Identifier-shaped field::_ nodes are canonical AST discards. The match overlay
must ignore them just as normal wildcard nodes do. Keep duplicate-name checks
for actual bindings. These fixes use shared mechanisms, without stdlib names.

The testing-library fixture now compiles and produces its unchanged expected
output, after advancing through assertions_to, speculative-call pollution and
repeated discards. Its checked Go and verified JVM runs are recorded.

## Normative/reference distinction

A wrapper named empty around value.empty() joins the unified callable pool.
Sections 7.7 and 9.4 select a matching non-generic free function over a generic
interface method. One old test unintentionally depended on speculative type
arguments removing that free candidate. Its wrapper is now named absent, with
the same expected output and intended contextual method call. A new test checks
precedence separately. The 408 other preceding execution-fixture inputs remain intact. Retain the
original shared source and both failing complete matrices; the corrected wrapper
keeps the same oracle and gains a permanent shared-source JVM regression.

Both checked Go runtimes still select the generic interface in the explicit-u8
probe (0 versus the specified 1). The unsuffixed version separately exposes Go
array-literal result-context checking. Preserve both as reference gaps, without
calling either checked parity. Do not change the normative resolution rule or
weaken explicit generic-argument validation.

## Evidence and next work

Compatibility is 370/410 with the current frozen canonical library and 357/410 with
the older library. Of 409 preceding execution-fixture inputs, 408 are unchanged; one
wrapper is corrected with its original source and failing complete matrices
retained. Every unchanged preceding pass is preserved. No fresh full timing window
is accepted. No continuous idle admission on the shared host; no measurement
started. The last accepted preceding window remains 50/57, with seven misses.
Current 59-workload performance is unverified. Full v12 and universal warmed
execution within 1.02 times native Go remain unmet.

Selected diagnostic method-values ratio: 1.62652746 times Go,
with all 400 excluded warmup and 10 sample checksums valid. It is not acceptance.
The new comparison is appended to the 58 previous workloads, whose 127 source
hashes remain intact. Profile the seven preceding misses and both new callable
rows under admitted whole-window conditions. Preserve the rejected c3a candidate
and all initial diagnostics, including the invalid callback setup and Go raw-string
insertion. Append tests beyond complete raw strings and match the actual old
failure names when choosing focused regressions; a prefix regex ending in an
exact-name anchor can silently omit the intended tests.

Continue generic overload values, dynamic/nominal ABI, erased evidence, remaining
compile/output/diagnostic/setup gaps, public String iterator size and all 227
headings. The preceding checkpoint is [empty generic values](graalvm-empty-generic-values.md).
Exact artifacts and reconstruction: [dated baseline](../docs/perf-baselines/2026-10-28-graal-unbound-method-values.md)
and its adjacent manifest. Existing Go production, canonical stdlib and v10/v11
remain unchanged.
