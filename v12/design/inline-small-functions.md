# Expanding small functions at compile time

Status: done 2026-12-30 (commits 2dc33006, cb6728b1, 5d89b631).

## Problem

`xs.get(i)!` is the ordinary way to read a list. Compiled, it is a call of the
kernel's `Array.get`, which makes an `Outcome` with a boxed number, whose flag the
caller tests and whose number it takes out again. Graal removes all of it when it
inlines everything, but the calls first count as large: in nbody the step function
is then not worth merging into its caller, which costs 13% (measured: with
`read_slot` instead of `get(...)!` the program is as fast as Go;
`v12/docs/performance-floor.md`). Code that is not yet warm pays for every object.

## Proposal

The compiler expands calls of small functions where they stand, by a rule that
looks only at the function, never at its name or its type (AGENTS.md):

- the callee is known statically (a free function, inherent method, or an
  implementation chosen at compile time), is not recursive, and its body is small:
  a few expressions, `if` and `match`, no loop, `spawn`, `ensure`, `rescue` or
  closure that captures;
- arguments are evaluated once, in order, into fresh local variables; `return`
  becomes a jump to the end of the expansion;
- generated names and lines keep errors and stack traces as they are: a failure
  inside still names the function and its line.

The gain comes from the second part, *results by branch*. The expansion is given
what the caller does with a result `?T` or `!T`: for `call!`, `call or { ... }`,
`match` on nil, and `if x: T = call`. Each place where the callee ends with a
plain value then jumps straight to the code for the value, with the number still a
number, and each that ends with nil or an error to the other code. No `Outcome` is
made. A result that is stored or passed on is built as today.

`xs.get(i)!` becomes: compare `i` with the length, read the slot, go on, or
return nil.

## Order of work

1. Results by branch for expressions the compiler already has in place (`if` and
   `match` whose value is consumed by `!` or `or`).
2. Expansion of small non-generic callees, then of specialised generic ones.
3. Measure each of: all benchmarks (cycles), size of the generated code, time to
   compile, and time until warm. Keep the limit on size where the total is best.

## Risks

- Methods over the JVM's size limits (8000 bytes for the JIT, 64 KiB at all): stop
  expanding as a function grows.
- Functions that run-time code may redefine must not be expanded into code that
  has to see the new definition; the existing rules for specialisation apply.
- Coverage and profiles count the expanded function under its caller.
