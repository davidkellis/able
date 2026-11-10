# Native indexed propagation and nested bytecode return context

The v12 rule in §11.2.2 makes `items[key]!` return an Error from a compatible
containing function. A surrounding `rescue` handles raised exceptions, so it
must not intercept that return. The native JVM array lane previously treated
`!` as a no-op because its bounds check already raised `IndexError`. The Go
bytecode runtime also lost the declared callable return type when executing
rescue/match/ensure/or-else/breakpoint expression subprograms. The tree-walker
returned the Error correctly in the reproducer.

The JVM compiler now directs the bounds failure of that exact indexed read to
the ordinary return/ensure machinery when the callable accepts Error. Heap
array reads evaluate receiver and key once, check full-width bounds, and load
the typed backing storage directly on success. Scalar, affine and packed-bool
arrays retain their existing representations and use the same failure return.
No success Outcome or primitive box is added to the indexed read. Exceptions
raised while evaluating receiver/key retain their raising behavior. Successful
payloads containing nil/Error receive ordinary propagation handling as well.
The representation is the existing Array syntax/kernel boundary, not a new
rule for an arbitrary nominal container.

Bytecode expression VMs inherit the enclosing callable's propagation return
type as VM-owned state. Function metadata takes precedence, including an
explicitly unannotated nested callable; cached expression programs stay
immutable. VM pooling clears the context. Match and breakpoint subprogram
returns use the same inline-call unwinding route as rescue/ensure/or-else.
The fused floating array update path uses the same lexical return context.

Focused JVM tests cover primitive/generic heap reads, scalar/affine storage,
packed booleans, full-width negative/outside keys, operand exceptions, live
operand stack prefixes, ensure cleanup, optional elements and Error payloads.
A new shared fixture covers ordinary and scalar arrays plus every nested
expression boundary. Checked tree-walker, bytecode and JVM CLI outputs agree
for that fixture. JVM short, both full strict Go interpreter packages, checker/vet and all 1,093
Unicode cases pass. Compatibility is 376/416 on the current library and 363/416
on the older library, preserving all 415 preceding inputs/oracles/passes. The
cancellation fixture remains a failure over twenty fresh runs for each library;
a single lucky canonical run is retained separately rather than promoted.

The broader Go package check failed in older AOT/runtime/ledger/stdlib tests and
hit the 600-second package deadline in the Go compiler and semantic runtime.
All 881 older-backend source files are unchanged. Four representative failure
categories reproduce against the freshly closed preceding snapshot. These
failures/timeouts remain recorded; the broad check is not reported as passing.

All 59 preceding main and 325 recorded dynamic JARs have byte-identical entry
payloads under the new compiler, so their measured 53/59 result is retained.
The additional runtime-generated indexed-result workload exercises four valid
reads and one bounds Error in each five inputs. Its independent closed-form
oracle is `10*q*q + q + 5*q*t + t*(t-1)` for `count = 5*q+t`. The equivalent Go
control uses a slice plus a value/error result. A quiet fresh five-cohort window
with 1,000 excluded warmups and 100 samples per implementation/cohort measures
0.564168 times Go, passing all cohorts. The combined retained/supplemental scope
is 54/60 with six misses, all 600,000 warmup and 109,000 timed checksums valid.
This is not a fresh combined 60-row timing window.

This increment does not complete indexed outcomes. Native array reads without
`!`, native indexed write results, and compound updates still have paths that
raise immediately instead of yielding the inspectable Error required by
§14.1.1. Existing plain-return/void propagation extensions also need normative
review; this change preserves them. Keep those gaps and every legacy input
visible rather than claiming full v12 coverage.

An isolated floating input-guard experiment remains unselected. Its boundary
checks passed, but the retained single-workload diagnostic measured about
1.83 times the preceding compiler's runtime. The controller then failed while
validating an install record that has no checksum; a separate corrective
validation checked all 15,000 warmup and 1,500 timed checksums without rerunning
measurements. Its quiet-monitor result was not persisted, so it is not an
accepted performance window. The production cast implementation is unchanged.

Process lesson: first distinguish propagation returns from raised exceptions,
and test through rescue/ensure and expression VMs. Preserve each failed recipe
and its evidence; correct postprocessing independently rather than rerunning a
measurement until it happens to pass.
