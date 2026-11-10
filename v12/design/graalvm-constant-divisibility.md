# Constant divisibility and checked Euclidean pairs

The remaining nominal/union pilots were inspected after Graal compilation.
Their hot loops contain neither dynamic calls nor temporary union allocation.
They still compute full remainders for divisibility tests. The matching native
Go controls instead use a modular inverse and an unsigned interval comparison.
This is a concrete optimization opportunity in primitive arithmetic.

## Lowering and proof

For a constant positive odd divisor d greater than one, let M = 2^64 and let
v be the inverse of d modulo M. Multiplication by v is a bijection on the
64-bit carrier. If x is divisible by d, x*v modulo M is its quotient modulo M.
Conversely, a product in the interval of possible quotients identifies a
representable multiple of d, so the test is exact.

For unsigned inputs, that interval is [0, floor((M-1)/d)]. For signed inputs,
it is [-floor(2^63/d), floor((2^63-1)/d)]. Add floor(2^63/d) to the inverse
product, then compare it unsigned against the interval width. The internal
multiply and bias intentionally wrap; they implement the proof rather than
unchecked source multiplication. Smaller integer values already occupy a
correctly extended carrier, so the same identity applies without changing
their source widths.

Recognize only integer `x % d == 0` and `x % d != 0`, including a literal zero
on the left. Evaluate x once, preserve the literal emissions and their range
diagnostics, and retain enclosing operand-stack entries. Keep ordinary
lowering for zero, one, negative/even divisors, wide carriers and nominal
operator implementations. There is no function, module or nominal-type name
test. Existing dynamic target lookup still obtains the actual operand value.

Independent Go remainder calculations check exhaustive small domains,
randomized full-width carriers, constructed multiples and neighboring values.
JVM tests cover signed minima, unsigned maxima, explicit narrow suffixes,
operand effects, boolean branches, nested arithmetic and invalid literals.

## Reference runtime repairs

The shared fixture exposed an existing Go interpreter discrepancy for
`i64_min % -1`. Go's host division wraps its quotient before the Able fast
path checks it. Section 6.3.2 requires the Euclidean quotient and remainder to
fit, including the quotient discarded by remainder syntax. The existing
big-integer implementation already checks both values.

Return an explicit carrier-fit result from the small Euclidean helper.
Ordinary evaluation, shared pair computation and fast evaluation fall back to
the wide path on the carrier boundary. This preserves a valid i128 quotient
of 2^63 from i64-sized input storage. Bytecode immediate, raw-slot and fused
remainder paths check the discarded quotient as well as the returned value.

The fused multiply/remainder audit also found unchecked i32 products and an
early zero-divisor error that could hide an earlier multiplication overflow.
Check the product width before reduction; defer a zero divisor to ordinary
evaluation so multiplication remains first. The multiplication helper now
detects the commuted `-1 * i64_min` overflow, whose own host division check
would otherwise wrap. Focused tests exercise these boundaries directly.

The new shared source fixture passes both checked Go modes and GraalVM. The
initial frozen Go reference run and the earlier broad Go run failed that
fixture; retain them as evidence. The final reference executable is rebuilt
from the repaired source. Existing fixture inputs and output oracles remain
unchanged. These fixes change no specification policy.

## Machine code and performance evidence

The initial paired trial retains all five process cohorts and the existing
sources, native controls, flags, excluded warmups and checksums. UFCS/pattern
and outcome-union means improve in every cohort, to approximately 0.171x and
0.202x native Go respectively. Instrumented diagnostics show vector integer
operations and reductions in their final Graal methods after the change.
The same evidence shows scalar loops before it. Identity work elimination
and vectorization are allowed for these concrete sources; these ratios do
not establish general nominal/union throughput or portable speed.

The float arithmetic diagnostic still contains the checked float-to-integer
cast and accumulator fallback/overflow paths. It does not establish that cast
checks alone explain the entire miss. Mixed-scalar diagnostics are retained
separately. Source-backed diagnostic setup failures are retained rather than
treated as successful execution profiles. Recursive and scheduler costs need
their own profiles. No further optimization is selected from bytecode size.

The complete fresh performance window and source binding are recorded in
`../docs/perf-baselines/2026-10-28-graal-constant-divisibility.md`.
Full v12 conformance and universal warmed 1.02x native Go remain unestablished.
The public String iterator-size API and indexed-write language decisions are
still pending; this work changes neither.
