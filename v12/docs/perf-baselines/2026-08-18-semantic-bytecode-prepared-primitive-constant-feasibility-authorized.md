# Prepared Primitive Constants Feasibility Authorized

Date: 2026-08-18

Decision: retain only a test-owned model and authorize a narrow live A/B for
per-code prepared immediate primitive constants.

The exact rebuilt CLI hashes to
`9821ba56b74c5da516b6c1922a0d4593259dbd4d72559e78ff91371d38d019a6`
and is 50,810,096 bytes, exactly matching the retained production binary. The
temporary observer was removed. No production executor, ABI, compiler,
stdlib, interpreter, language, dependency, nominal lowering, benchmark, or
WASM path changed.

## Exact dynamic inventory

A temporary `OpLoadConst` observer counted application, encoded code-image
SHA-256, constant index, tag, aux, carrier class, and load count. Each of the
12 qualified semantic-bytecode applications ran in three fresh processes on
CPU 15 with `GOMAXPROCS=1`, `GOMEMLIMIT=2GiB`, and disk-backed `/var/tmp`.

All 36 processes repeated the same per-application output hash, instruction
count, carrier totals, distinct-site rows, and row digest. Every execution had
zero ordinary crossings and zero live host objects.

| Application | Total loads | Immediate | Wide | String |
| --- | ---: | ---: | ---: | ---: |
| Array slice window | 2,462,092 | 2,462,091 | 0 | 1 |
| Audio voices | 1,665,619 | 1,665,590 | 0 | 29 |
| Packet codecs | 858,319 | 858,282 | 0 | 37 |
| Scene tiles | 566,147 | 566,125 | 0 | 22 |
| State machines | 248,366 | 248,353 | 0 | 13 |
| Stateful pipeline | 213,066 | 213,048 | 0 | 18 |
| Tree folds | 438,412 | 438,391 | 0 | 21 |
| Distance field | 24,000,014 | 24,000,012 | 2 | 0 |
| Fixed width 128 | 22,104,819 | 21,104,813 | 4 | 1,000,002 |
| Future await race | 130,287 | 130,285 | 0 | 2 |
| Future pipeline | 2,711,601 | 2,711,596 | 0 | 5 |
| Mutex ledger | 1,269,789 | 1,269,784 | 0 | 5 |
| Total | 56,668,531 | 55,668,370 | 6 | 1,000,155 |

Immediate values are 98.235068% of all dynamic constant loads. Every
application has at least 100,000 immediate loads, so broad material reach is
12/12 rather than merely the required three unlike programs. The 660
application/site rows are retained in the inventory TSV. The three-run table
hashes to `a79b570a…`; the canonical detailed inventory hashes to
`47e4b68a…`.

The only material heap-backed constant population remains the one million
fixed-width string loads. That is still one-program evidence and authorizes no
string preparation. Only six wide loads occur. Both carriers stay on the
existing path.

## Retained test-owned model

The 473-line test file models one table entry per constant. It prepares only
valid immediate bool, nil, void, char, float, and at-most-64-bit integer
values. Strings, 128-bit integers, malformed records, and unsupported tags
remain unknown and invoke the current decoder when loaded.

The guards prove:

- canonical and noncanonical bool bytes, ignored nil/void payloads, UTF-8 and
  invalid-nonempty chars, exact float bit patterns, every integer sign/width/
  aux class, high-byte truncation, and current default aux behavior;
- malformed char, float, integer, and unsupported-tag errors remain the exact
  current fallback errors at load time;
- strings and wide integers remain heap-backed fallback values;
- repeated table construction produces identical copy-only values without
  aliasing source bytes;
- prepared loads allocate zero, add no roots, change no heap state, and remain
  neutral across collection; and
- the test-owned model changes neither `executableCode` nor
  `executableInstruction` size.

A static walk of all 12 prepared programs covers 402 executable code images,
744 constants, and 1,142 `OpLoadConst` sites. It finds 645 preparable
constants and 906 preparable sites (79.334501%). Its 12 rows hash to
`543e4d4b…`.

## Repeated direct model measurement

Five fresh fixed-affinity processes each measured seven alternating samples
of every captured application mix. These measurements isolate decoder work;
they are feasibility evidence, not end-to-end application claims.

| Application | Current mean | Model mean | Speedup |
| --- | ---: | ---: | ---: |
| Array slice window | 5.941800 ns | 2.287000 ns | 2.598800x |
| Audio voices | 7.389200 ns | 2.317400 ns | 3.189000x |
| Packet codecs | 7.048400 ns | 2.308000 ns | 3.054600x |
| Scene tiles | 7.350000 ns | 2.315600 ns | 3.175000x |
| State machines | 7.275800 ns | 2.319200 ns | 3.138200x |
| Stateful pipeline | 7.325600 ns | 2.334800 ns | 3.138800x |
| Tree folds | 6.992400 ns | 2.350200 ns | 2.975200x |
| Distance field | 5.193600 ns | 2.309200 ns | 2.249000x |
| Fixed width 128 | 6.247800 ns | 2.329600 ns | 2.682400x |
| Future await race | 6.995600 ns | 2.236800 ns | 3.128200x |
| Future pipeline | 6.878400 ns | 2.326600 ns | 2.956200x |
| Mutex ledger | 6.932600 ns | 2.337000 ns | 2.967000x |

The unweighted means are 6.797600 and 2.314283 ns/load, a 2.937700x
speedup. Application means range from 2.249000x to 3.189000x. The 60-row
measurement table hashes to `2cd38a8b…`.

## Verification and scope

- focused feasibility guards pass three times in 11.352 seconds;
- the complete semantic-runtime package passes in 97.611 seconds with
  197,700 KiB peak RSS;
- `go test ./cmd/able` passes in 73.978 seconds with 723,008 KiB peak RSS;
- the observer symbol and temporary test are absent;
- the rebuilt production CLI exactly matches retained hash `9821ba56…`; and
- no production or test outside the production-neutral feasibility guard was
  changed.

Raw evidence:

- `2026-08-18-semantic-bytecode-prepared-primitive-constant-feasibility-authorized-raw-runs.tsv`;
- `2026-08-18-semantic-bytecode-prepared-primitive-constant-feasibility-authorized-inventory.tsv`; and
- `2026-08-18-semantic-bytecode-prepared-primitive-constant-feasibility-authorized-model-runs.tsv`.

## Next recommendation

Implement the narrow live per-code prepared-immediate table, then run the full
12-application end-to-end A/B gate before retaining it.

Why: the production-neutral model has exact broad reach, semantic parity,
zero-allocation loads, and a repeatable local speedup, but it does not prove
that table construction, memory footprint, cache behavior, and whole-program
execution improve together.

What it entails: prepare only valid immediate primitive values during private
executable-code construction; leave strings, wide integers, malformed, and
unsupported records on `loadConstant`; keep instruction layout unchanged;
then measure fixed baseline and candidate binaries through at least 20
interleaved verifier-backed pairs for every application. Capture peak RSS,
binary size, cache selection, zero crossings, and causal CPU/allocation
profiles, and refresh equivalent Python/Ruby references if the candidate is
retained.

Why it is important: this is a general move of stable primitive decoding out
of the bytecode execution loop. End-to-end proof is required to ensure that it
actually advances native-carrier performance without trading CPU for excess
memory, changing heap identity, adding boxing, or crossing into the legacy
interpreter.
