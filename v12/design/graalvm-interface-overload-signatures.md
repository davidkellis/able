# Interface overload fixture versus v12

The earlier preparation note incorrectly called the legacy Formatter fixture
valid v12 code. Sections 7.7 and 10.2.5 explicitly forbid overloading an interface
method name. Section 7.7 permits free functions and inherent methods to overload;
each interface method name still has exactly one signature. The existing Go
checker test that rejects differing arities in one interface is correct.

`10_17_interface_overload_dispatch` exercises an extension supported by the Go
runtimes, while the checked Go CLI and selected Graal compiler reject it. Keep
its source and expected runtime output unchanged. Its raw runtime compatibility
result remains a compile error; record the verified static rejection separately
when reviewing normative conformance. A failing legacy fixture alone does not
establish missing language implementation.

Two isolated compiler experiments implement part of that extension. Neither is
selected or copied into the workspace compiler. Preserve their unique sources,
overlays, byte-identical rebuilds and logs. Candidate 1 passes its focused tests
but regresses 94 full JVM tests: raw signature keys fail to recognize Self and a
bound parent parameter as the same inherited slot. Candidate 2 compares resolved
parameters for that decision and passes the full JVM short suite. Its success
does not authorize the language extension. Generic, erased and qualified
extension overloads remain incomplete in those unselected experiments.

The normative check instead exposed a real gap: the selected compiler deferred
method-name checks for generic interfaces until instantiation. An unused generic
interface could therefore declare duplicate names without a diagnostic. Check
signature names at declaration time for every interface, before deferring generic
type resolution. This does not change method dispatch, type resolution, the AST
or emitted code for valid programs. Negative tests cover different argument
types, arities, instantiated generics and unused generics; existing free and
inherent overload tests must continue to pass.

Before changing another compatibility failure, read its exact normative rule,
inspect the complete fixture and compare checked CLI behavior with execution.
Preserve static rejection when the spec requires it. Some negative fixtures
expect runtime errors from source that a compiler may reject statically; for
example, `11_01_return_statement_type_enforcement` contains a bare return in an
i32 function. Foreign-host fixtures also require checking the selected host
implementation before treating a missing function as language lowering work.

Next inspect valid async/result ABI, generic hash-key inference and regex result
or nominal metadata cases, alongside the six remaining warmed performance misses.
Local function and inherent-method overload work remains permitted by section
7.7. Full v12 normative review and universal native Go speed remain incomplete.

The production and timing evidence before this declaration check remain in
[the recursive-results checkpoint](../docs/perf-baselines/2026-10-29-graal-recursive-results.md)
and [the warmup supplement](../docs/perf-baselines/2026-10-29-graal-steady-warmup.md).
The latter retains all 59 comparisons with 1,000 excluded warmup calls and passes
53 means; the 200-call comparison remains preserved at 49/59. Neither timing
window includes either interface-overload extension experiment.
