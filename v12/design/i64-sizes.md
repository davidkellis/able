# 64-bit sizes and indexes

Maintainer decision, 2026-12-23: array lengths and indexes are `i64`; for now an
array may hold no more elements than one Java array.

## Rule

A size, count, capacity, index or offset of something held in memory is an
`i64`: `Array`, `String` (bytes, chars, graphemes), maps, sets, lists, queues,
`Span`, group numbers, `Iterator.count`, `enumerate`. This replaces the `u64` in
spec 4, 6.8, 6.12 and 14 and the `i32` in the kernel and stdlib.

- `i64`, not `u64`: an `i32` or `u32` widens to it, so `i := 0; xs[i]` works, and
  `i - 1` at 0 is -1, which a bounds check reports, rather than an overflow.
- Values that are not sizes keep their type: years, ports, exit codes, digits,
  a radix, bit counts and shift amounts, code points, hash values.
- File sizes and positions are already `i64`.

A program that stores a length in an `i32` converts it: `xs.len().to_i32()!`.
There is no implicit narrowing.

## Limit

An array holds at most 2^31 - 8 elements on the JVM. Growing past that raises an
error that names the size asked for and the limit. It is never a wrapped `int`
or a `NegativeArraySizeException`. An index outside `i32` is just out of
bounds: `get` gives nil, `xs[i]` an `IndexError` whose fields are `i64`. Lifting
the limit later (segmented storage) changes no signature.

## Compiler

Storage and the length field stay `int`; `len()` widens. An index is checked as a
`long` against the length once and then narrowed. When the index is known to be
an `i32` (a widened one, or a loop variable whose range is), the `int` form is
used and no `long` arithmetic appears. `for i in 0..xs.len()` gives an `i64`
variable; its loop should count in an `int` when both bounds fit, because the JIT
removes bounds checks from `int` loops more reliably. This is a rule about
ranges, not about particular loops or containers.

Accept when no benchmark in the warmed suite gets slower beyond its noise.

## Order

1. Spec text; kernel and stdlib signatures; `Index i64 T`.
2. Compiler and runtime, dynamic code included.
3. stdlib bodies and tests, fixtures, examples and benchmarks.
4. Cycle comparison against the commit before it.
