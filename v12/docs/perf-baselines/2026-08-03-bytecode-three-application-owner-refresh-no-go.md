# Bytecode Three-Application Owner Refresh No-Go

Date: 2026-08-03

Decision: retain evidence only. No compiler, runtime, interpreter, bytecode
VM, canonical-stdlib, language, benchmark, dependency, or WASM change is
admitted.

## Scope and execution contract

This refresh used three unlike sustained bytecode misses outside the completed
six-application cohort:

| Application | Family | Current source SHA-256 |
|---|---|---|
| Fixed Width 128 | wide numeric nominals | `330ce59771b6dc41a1c147c53d82bb65b43d9a09c018d11ee527c1431a829f0e` |
| Discrete Event Simulation | generic event scheduling | `f4229da6b02e7e79c49b81f266a08efb87476edade1255277a55fda77f10f22f` |
| Regex Stream Audit | regex/text/file processing | `ed58e3975b12776a03ace5bd7e066b570e7538f303f631db9c1704d3a1eaa999` |

The frozen executable SHA-256 was
`c714937c1e3fa4e51cdfa639e346374d69c08ca781b94b581004b9918b49a385`,
exactly matching the restored executable from the preceding
discard/backedge no-go.

Each application received two CPU-profile processes and two separate
cumulative-allocation-profile processes. Collection order was reversed in the
second round. All 12 processes were serialized on CPU 15 under a 3 GiB memory
and 6 GiB swap ceiling with `GOMEMLIMIT=2GiB`, `GOGC=50`, the serial executor,
the canonical external stdlib, and disk-backed `/var/tmp`. Busy-CPU
availability was deliberately ignored on this active workstation.

Every process passed its public Ruby verifier and each application produced
one stable output SHA-256 across all four processes.

| Application | CPU-profile durations | Mean | Allocation-profile durations | Mean |
|---|---:|---:|---:|---:|
| Fixed Width 128 | 7.11s, 6.38s | 6.745s | 6.73s, 6.18s | 6.455s |
| Discrete Event Simulation | 5.03s, 4.70s | 4.865s | 5.23s, 4.92s | 5.075s |
| Regex Stream Audit | 4.34s, 3.90s | 4.120s | 3.55s, 3.67s | 3.610s |

These durations contextualize attribution only. They are not a replacement
for the five-run external scorecard.

## Exact CPU intersection

The two CPU profiles were merged per application. An exact flat symbol had to
own at least 1% in every merged profile.

| Exact symbol | Fixed Width | Discrete Event | Regex Stream | Disposition |
|---|---:|---:|---:|---|
| `runtime.tryDeferToSpanScan` | 9.48% | 1.09% | 1.85% | Go GC symptom over different allocations |
| `internal/runtime/maps.ctrlGroup.matchH2` | 5.85% | 2.49% | 2.60% | Go map parent with different Able maps and key purposes |
| `(*bytecodeVM).runResumable` | 3.16% | 7.26% | 11.00% | aggregate opcode dispatcher |
| `bytecodeRawIntegerValueInfo` | 2.21% | 1.09% | 1.11% | exact Able leaf in a completed representation family |

Caller trees split the map matcher below the Go leaf. Fixed Width is led by
wide-integer boxing/materialization, named-struct construction, slot
snapshots, and type metadata. Discrete Event mixes Error/interface matching,
type aliases, member planning, and ordinary runtime maps. Regex Stream mixes
Array tracking, call/member caches, type matching, and environment/frame
state. No exact Able-owned map operation is material in all three.

The raw-integer helper also has different consumers. Fixed Width is led by
direct/generic integer extraction and checked `UInt128` member operations.
Discrete Event divides among binary arithmetic, casts, Array indices, and
Array read/write paths. Regex Stream divides among coercion checks, generic
integer values, Array indices, comparisons, and named-struct/Array
materialization.

This recurrence does not invalidate the completed raw-integer route. The
unified type switch beat the rejected hot/cold split in direct benchmarks;
common carrier-interface, producer, store, and raw-cell variants already
failed unlike-program wall-time guards.

## Allocation reconciliation

The complete-process allocation intersection contains only one exact flat
site at or above 1% in all three:

| Exact allocation site | Fixed Width | Discrete Event | Regex Stream | Disposition |
|---|---:|---:|---:|---|
| `initBytecodeSmallIntBoxCache` | 2.04% | 18.71% | 26.39% | one-time package initialization |

It allocated roughly 57-60 MiB in each merged profile. It is product-visible
startup work, but not sustained application work. The existing lazy-cache
candidate reduced startup and then slowed warmed split/join, iterator, and
numeric bytecode guards by 1.13%-4.35%, so this occurrence does not reopen it.

To ensure setup did not hide a sustained intersection, allocation profiles
were also focused through `runResumable`. The focused sampled totals were
2,826,746,924 bytes, 201,872,470 bytes, and 45,086,988 bytes. Only
`NewStructInstancePositionalSized` reached 1% of all three focused
denominators:

| Application | Sampled bytes | VM-focused share | Full-profile share |
|---|---:|---:|---:|
| Fixed Width 128 | 499,183,104 | 17.66% | 16.95% |
| Discrete Event Simulation | 21,498,432 | 10.65% | 6.79% |
| Regex Stream Audit | 524,352 | 1.16% | 0.22% |

Regex therefore fails full-process materiality and contributes only 0.50 MiB.
The larger callers also have different semantic lifetimes: Fixed Width
returns fresh wide-numeric nominal results, while Discrete Event and Regex
construct ordinary application/stdlib nominal values. The completed identity
census found return, pattern, call, collection, mutation, and alias escapes
and closed generic pooling, frame ownership, and scalar replacement. A named
wide type, event, regex record, or other nominal exception is forbidden.

Discrete Event separately assigns 48.98% of sampled allocation space to
`errorInterfaceNames`. It is material in only one member of this cohort, and
the exact immutable-name-array candidate previously removed allocations in
four unlike applications but failed when Binary Event Log's complete
eight-process mean regressed 2.66%.

## Admission result

No shared owner is both concrete, material in all three full application
profiles, general, and open:

- dispatcher, map, allocator, and GC symbols are aggregate or Go-owned;
- raw-integer extraction, positional nominal lifetime, Error-name arrays, and
  small-integer cache initialization are completed causal routes;
- concrete descendants and value lifetimes divide by application; and
- no new source, semantic, stdlib, or artifact fact invalidates those
  closures.

No candidate was implemented and no A/B timing cohort was manufactured.
Compact top reports, intersections, and caller trees are retained under
`2026-08-03-bytecode-three-application-owner-refresh-profiles/`.
The exact 278,000 KiB disk-backed task workspace was removed after durable
promotion. No direct `/tmp/able-*` directory remains in RAM-backed `/tmp`.

## Next recommendation

Next perform a source-current bytecode architecture admission reconciliation,
not another local helper or opcode experiment.

Why: the current nine-application profiles, deterministic region census, and
three rejected region implementations now close both conventional local-owner
selection and micro-superinstructions. Repeating another narrow cohort would
cycle through the same dispatcher, carrier, allocation, and GC parents.

What it entails: reconcile the current 66-row bytecode scorecard and the latest
dynamic reach evidence against the retained native-hot-tier, semantic-region,
and closed-runtime-cut budgets. Recompute which architecture classes, if any,
can explain a material target reduction in at least three unlike applications
without a second semantic runtime, broad interpreter boundary, executable
backend prototype, named-container rule, or non-primitive nominal exception.
Implement nothing unless that checked reconciliation admits one bounded
general mechanism.

Why it matters: bytecode remains the sole unmet performance mission. The next
useful decision is whether a larger semantics-preserving mechanism can clear
the product gap under the project constraints, rather than spending more work
on exact local costs whose causal variants have already failed. Continue to
defer WASM.
