# Semantic Static-Array Association Feasibility Finds a Latent String Bridge No-Go

Date: 2026-08-18

Decision: do not authorize a live frozen-call association, structured
filesystem service, or primitive String/char bridge. The general static-Array
association is feasible and advances both previously blocked executors, but
the complete composition still prepares only five of seven unlike
applications. The other two next reject `__able_String_to_builtin/1` inside
canonical `String.split`, leaving the cohort below the required six.

The temporary association model, inventory, and admission-only primitive
recognizers were removed. This tranche retains no production or test code and
changes no semantic ABI, compiler, stdlib, legacy runtime, language,
dependency, nominal rule, benchmark rule, or WASM path.

## Exact frozen mismatch

The self-contained `String.split` flow image freezes its line-244 constructor
as an imported `able.kernel` call with owner `Array`, name `new`, arity zero,
and exact source identity. The whole-program call record preserves that same
source, package, owner, name, and arity, but remains an unresolved builtin
placeholder with no selected function.

The existing immutable nominal index independently resolves the generic alias
chain `Array<String> -> Array -> KernelArray` to the unique kernel method
`Array<T>.new/0`. That function returns `Array<T>` and invokes the existing
`__able_array_new` native semantic carrier. At least four unrelated `new/0`
functions are present in the same program, so name-only selection would be
ambiguous; the exact frozen owner/package/member relation selects function 86.

## Temporary general model

The test-owned model considered only an unselected whole-program builtin
placeholder paired with an imported self-contained call target. It required:

- exact source, package, normalized concrete owner, name, and arity agreement;
- zero image/call flags, no dynamic disposition, no capability, and no prior
  target;
- one unique frozen nominal member after generic-base and alias
  normalization; and
- an exact selected-function package, name, and parameter-count match.

It failed closed for absent source, dynamic or flagged calls, a non-imported
image target, an already selected record, missing package/owner, wrong arity,
a capability path, and conflicting nominal members. Static same-name
shadowing did not affect the selected owner. The rule contained no application
or `String.split` identity and no non-primitive named-container branch.

One representative lowered program contained exactly seven eligible records,
all for primitive/static Array construction in canonical stdlib code:

| Source | Member | Selected function |
| --- | --- | --- |
| `text/string.able:70` | `Array.with_capacity/1` | `Array<T>.with_capacity` |
| `text/string.able:244` | `Array.new/0` | `Array<T>.new` |
| `text/string.able:458` | `Array.with_capacity/1` | `Array<T>.with_capacity` |
| `text/string.able:461` | `Array.with_capacity/1` | `Array<T>.with_capacity` |
| `io.able:508` | `Array.new/0` | `Array<T>.new` |
| `io.able:527` | `Array.new/0` | `Array<T>.new` |
| `io.able:564` | `Array.new/0` | `Array<T>.new` |

No HashMap, user container, or other non-primitive nominal type was selected.

## Composed breadth gate

Admission composed the static-Array model with temporary support for:

- `fs_read_lines_prefix_text_fast`;
- `fs_split_lines_fast`;
- `__able_String_from_builtin/1`; and
- `__able_char_from_codepoint/1`.

Every row received the same seven static-Array associations. The canonical
1,008-byte result repeated at SHA-256
`d5afc72d788337830b8ade3cd8feefeb2e5b3e394528e7868d3a749a8be2e348`:

| Result | Applications | Count |
| --- | --- | ---: |
| Executor prepared | channel rollup, concurrent document pipeline, concurrent signal dispatch, concurrent stencil reduction, concurrent transform chain | 5 |
| Rejected on `String.split -> __able_String_to_builtin/1` | concurrent policy callbacks, sensor calibration | 2 |

The Array model therefore advances both missing rows past `Array.new/0`, but a
new shared primitive bridge appears before either executor can finish
preparation. No modeled application was executed, so this record makes no
verifier or performance claim.

## Verification and cleanup

- Three admission repetitions completed in 10.618 test seconds and 11.25
  command seconds at 193,452 KiB peak RSS, with the exact repeated digest.
- Three model, ambiguity, native-carrier, and seven-site inventory repetitions
  passed in 4.456 test seconds and 8.42 command seconds at 269,300 KiB peak
  RSS.
- Existing nominal/static-call guards passed three times in 9.193 test seconds
  and 9.81 command seconds at 196,556 KiB peak RSS.
- Canonical compiler String split and primitive String carrier guards passed
  in 20.203 test seconds and 20.90 command seconds at 929,852 KiB peak RSS.
- Legacy String/char bridge guards passed three times in 0.060 test seconds and
  0.77 command seconds at 231,208 KiB peak RSS.
- After removal, the governing four-program semantic parity and zero-ordinary-
  crossing guard passed in 20.599 test seconds and 21.21 command seconds at
  196,708 KiB peak RSS.
- The final 50,810,824-byte CLI built in 1.85 seconds at 424,112 KiB peak RSS
  and reproduced retained SHA-256
  `8a2781d2db076963645cbec11f677159b3840e044738d4ecf4e2aa290be83a1b`.
- All work used CPU 15, `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed
  `/var/tmp`; the exact disposable workspace was removed.

## Why no code remains

Five prepared applications do not satisfy the six-application breadth gate.
Landing the association before the complete native-input dependency chain is
known to prepare a broad cohort would expose partial executor support without
authorizing semantic execution or profiling. The temporary model and
recognizers were therefore removed exactly as required.

## Next recommendation

Build a production-neutral semantic model for the primitive
`__able_String_to_builtin/1` bridge and compose it with the filesystem,
String-from-builtin, char, and frozen static-Array models across all seven
applications.

Why: five applications already prepare, while the same reverse String bridge
now blocks the remaining two after the Array association succeeds. Its
composed ceiling is seven and can finally clear the six-application gate if no
later shared pre-start owner appears.

What it entails: accept only the statically declared native semantic
`Array<u8>` carrier; borrow or read its initialized byte elements without a
legacy runtime value; validate every element and UTF-8 sequence; produce a
fresh semantic String with ownership isolation; preserve empty, ASCII,
Unicode, invalid-byte, wrong-element, stale/malformed/cyclic-interface, and
collection behavior; prove zero ordinary and host crossings; add only
removable admission recognition; and repeat all seven preparations three
times. Remove everything if fewer than six prepare.

Why it is important: canonical `String.split` cannot keep filesystem input on
the native String/Array/char path until byte Arrays can become semantic Strings
without boxing through the legacy interpreter. This is a primitive language
bridge, not a nominal-container rule, and it is the first shared missing layer
after exact static Array construction.
