# Typed dynamic integer and character calls

The JVM backend now carries Able scalar type tags on dynamic call sites.
Arguments and typed results support i8/i16/i32/i64, u8/u16/u32/u64 and char,
alongside the existing String/bool/f32/f64 lanes. This extends the previous
formatting/discard implementation; wide integers, general dynamic values and
the full v12 implementation remain unfinished.

## Linking and semantic checks

All these integer types and char use primitive JVM long carriers. A long
descriptor alone cannot establish assignability. The invokedynamic name now
records the source argument types, consumer mode and expected result type.
Declaration metadata supplies the corresponding exported function types.
The bootstrap descriptor is unchanged; older scalar callers still use their
descriptor-derived lanes.

`DynScalars` validates both semantic vectors against their physical method
types, then checks arguments from source to parameter and results from return
type to expected type. Integer widening mirrors the compiler's existing
`integerWidening`: equal-signedness widths may increase, and unsigned values
may widen to a larger signed width that represents their complete range.
Signed-to-unsigned changes and narrowing are rejected even if one observed
value would fit. Char only matches char. Floating lanes retain their existing
exact-type behavior.

Formatting and discard share parameter validation with typed calls.
Formatting selects the actual result formatter, including unsigned u64 and
Unicode scalars; discard preserves function body effects. Neither claims an
unrelated static result type. Unsupported nominal parameters remain errors;
discard retains the existing ability to ignore an otherwise opaque result.

Checks, tag parsing and adapter construction run only on linking/redefinition.
Successful stable targets are primitive MethodHandles. No new reflection,
argument array, type lookup, boxing or per-call semantic guard enters the hot
path. Symbol updates continue to publish the target and declaration together
under the symbol lock and retarget all MutableCallSites with syncAll.

## Tests and reference differences

Focused tests exercise all nine integer/character lanes at their limits,
typed results, formatting, interpolation, discard, safe widening, invalid
conversions with small values, argument effects, and same-carrier redefinition.
The cross-thread publication oracle now checks typed i32/u64/char targets in
addition to String/i64 and formatting/discard. It retains the exact 40,000
void-effect count and rejection of unsafe signed/unsigned/character calls.
The former i32-to-i64 rejection assertion now expects valid widening. Its
initial failure is retained as evidence of that intentional change.

Both checked Go modes agree on all nine positive exact-type examples and
signed/unsigned widening. Negative probes expose pre-existing reference gaps:
they accept some numeric narrowing/sign changes when the value fits, and
some type mismatches bypass Able rescue as fatal host diagnostics. The JVM
keeps the explicit boundary requirement in spec section 6.10: numeric
narrowing/sign mismatches raise Error at that boundary. These negative Go
probes are recorded as differences, not reported as successful parity checks.
No Go runtime, parser, AST, shared fixture or normative spec change is made.

## Performance scope and remaining work

The new pilot defines an ordinary `value(u32)->u32` function at runtime and
uses it from another runtime-defined function. A wrapping i64-to-u32 argument
conversion and widening u32-to-i64 result conversion surround the primitive dynamic
call. Native Go performs the equivalent bit-pattern conversion and typed call.
A closed-form sum independently validates every warmup and sample result.
The preceding 53 workload sources and harnesses remain. Review exposed a
redundant Go range check in the earlier integer-formatting control; section
6.3.5 N2 defines integer casts as wrapping, so that control and the new pilot
control now use native bit-pattern casts without the unrelated check. Original
sources and all preceding trials remain retained. Comparison input audits
identify that intentional control correction. The one-warmup diagnostic run
used the earlier incorrect control and is not acceptance evidence.

Wide/nominal/erased dynamic values, nil/unit and arbitrary dynamic inference,
dynamic overload completeness, untyped rebinding, concurrency observables,
remaining conformance failures and the normative heading review remain open.
The indexed-write result decision is still pending. No universal 1.02x native
Go result or complete v12 implementation follows from scalar boundary support.

Final validation and the frozen source/artifact evidence are recorded in
`../docs/perf-baselines/2026-10-28-graal-typed-dynamic-integers.md`.

## Final checkpoint

Final conformance remains 349/394 ported and 341/394 compiler-only, with all
preceding inputs/passes preserved and no compiler panics. JVM short (202.662s),
focused checks (13.691s) and vet pass. The fresh wrapper retains its existing
ledger failure; checked reference/library sources and native inputs are
unchanged. Compiler SHA-256: `d559f26748c068715d5fb0327388bda8488bf87ae388f7585774cd61e535bb97`.

The quiet 54-workload window passes 33 means, with 21 misses and all
116,000 warmup / 103,000 timed checksums valid. The typed pilot is 1.250060x Go;
the corrected formatting control yields 0.455944x. All
previous workloads and 52 identical comparison input sets remain; the input
audit records the intentional cast-control correction and 0
classification changes. Full v12 and universal warmed 1.02 remain unmet.

The diagnostic JIT trace shows Graal/JVMCI inlining the dynamic step/value and
integer wrapping helpers. Generated bytecode retains checked accumulation and
a cooperative polling site. Early C1 inlining failures are followed by Graal
inlining, so they do not establish a persistent call barrier. This unpinned,
instrumented diagnostic is not an acceptance comparison and replaces no
primary sample. An assembly-level, affinity-matched root cause remains open.
