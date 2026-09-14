# Concurrency shared-data contract and native identity retained

Date: 2026-08-01

## Decision

Retain the v12 shared-data contract and the general native nominal identity
bridge.

`spawn`, `Channel`, and `Future` synchronization preserve Able's ordinary
alias semantics. They do not implicitly clone, freeze, move, transfer, or box
a value. Able v12 has no enforced ownership or borrow system. Unordered
conflicting accesses are programming errors with unspecified behavior, while
data-race-free programs receive a sequentially consistent happens-before
guarantee.

This keeps compiled tasks on Go goroutines with native Go carriers and
references. It adds no defensive copy, runtime ownership layer, named nominal
rule, interpreter fallback, canonical-stdlib change, or WASM work.

## Correctness defect found and fixed

The new
`v12/fixtures/exec/12_10_shared_reference_happens_before`
fixture sends a mutable `Box` through a `Channel`, mutates it again, joins the
worker through its `Future`, then mutates the received alias.

Tree-walker and bytecode preserved the shared identity. The initial strict
compiled program did not: nominal-to-runtime conversion copied fields into a
semantic struct view and receive conversion constructed a new native pointer.
The parent therefore observed a stale, disconnected object.

The retained compiler rule gives every eligible generated native nominal type
three general bridge methods: return its native carrier, load one live field
into a semantic view, and store one semantic field back into the live carrier.
Runtime and interpreter member operations use that protocol. Kernel service
structs keep their existing specialized lifecycle, while every ordinary
nominal follows the same generated rule.

An initial implementation stored two closures per semantic view. It was
removed after the first A/B gate showed roughly 5% regressions in two short
applications. The retained method-based design creates no per-instance bridge
closure and cuts the generated binary increase roughly in half.

The final fixture prints:

```text
received 42
shared 43
```

It passes tree-walker, bytecode, parity, and strict compiled execution. The
strict dependency graph has no interpreter fallback.

## Repeated timing

Fresh baseline and candidate strict binaries were built for three unlike
current concurrency applications. Equivalent Go references and every
baseline/candidate output passed the public verifier. Processes used CPUs
12–15, `GOMAXPROCS=4`, `GOGC=50`, and `GOMEMLIMIT=1GiB`.

The final drift-resistant gate alternated every baseline/candidate pair:

| Application | Pairs | Baseline mean | Candidate mean | Change |
| --- | ---: | ---: | ---: | ---: |
| Concurrent Event Routing | 500 | 13.987 ms | 13.361 ms | -4.47% |
| Concurrent Graph Visitors | 500 | 7.083 ms | 7.066 ms | -0.24% |
| Concurrent Packet Codecs | 1,000 | 6.690 ms | 6.797 ms | +1.60% |

The geometric candidate/baseline change is -1.07%. The opposite Event Routing
and Packet Codecs movements are smaller than one process-startup millisecond;
the broad aggregate establishes no runtime regression.

## Allocation and size gate

Ten main-phase `runtime.MemStats` samples per application show no recurring
allocation tax:

| Application | Allocated bytes | Allocations |
| --- | ---: | ---: |
| Concurrent Event Routing | -1.54% | -5.79% |
| Concurrent Graph Visitors | +0.0006% | 0.000% |
| Concurrent Packet Codecs | +0.008% | +0.002% |

Packet Codecs differs by 48 bytes and 0.3 allocation over a roughly 567 KB,
16,620-allocation run. The retained bridge therefore does not add a
per-instance allocation.

Generated method support increases binary size by 0.62–0.63%, with a 0.628%
geometric change. That small static cost is accepted for correct live identity
at the semantic ABI; it did not produce a broad timing or allocation
regression.

## Verification and evidence

Passed:

- tree-walker, bytecode, parity, and strict compiled execution of the new
  fixture;
- focused compiler source guards for native carrier identity and absence of a
  compiled/interpreter member bridge;
- tree-walker and planned-bytecode native bridge member read/write tests;
- generated named-field and kernel-service compatibility guards;
- `go test ./pkg/runtime`;
- `go test ./cmd/ablec`; and
- the complete interpreter package in 88.651 seconds;
- the default v12 gate with 284 seeded fixtures, 285 fixture directories, all
  interpreter/parity shards, and 87 compiler short batches; and
- the full compiler release lane before the final kernel-value exemption
  narrowing: 34 core batches, all outliers, and 128
  shards each for fallback, compiled execution, strict dispatch, interface
  lookup, and boundary markers; and
- the final narrowed code through the default v12 gate plus executable,
  fallback, strict-dispatch, interface-lookup, and boundary-marker audits for
  every fixture using `Ratio`, `Range`, or kernel hashing.

The final default gate's slowest compiler batch was 48.453 seconds. The
earlier full release lane had two aggregates above one minute at 76.948 and
69.735 seconds; their 50 constituents passed independently in at most 21.30
and 15.63 seconds. No individual test exceeded one minute.

The evidence ledger finishes with 23 current closures and zero invalidations.
All five architecture nodes are current. Three exact owned disk-backed
build/profile/cache workspaces totaling 30,133,748 KiB, plus the first
workspace's inventory file, were removed after the recorded evidence was
copied into the repository.

The machine-readable companion preserves exact samples, hashes, allocation
means, binary sizes, and settings.

## Next

Refresh interpreter-free CPU and exact-allocation profiles for at least three
unlike current target-miss applications, then select only the largest exact
generated-code or runtime owner that repeats in all three.

Why: the identity bridge closes a correctness boundary and changes generated
nominal/runtime visibility, but it does not close the large overall Able/Go
gap. Fresh profiles must identify the next real shared lowering cost rather
than infer one from aggregate labels.

What it entails: build strict binaries without `pkg/interpreter`, run balanced
verifier-backed Able/candidate/Go cohorts, capture main-phase CPU and
allocation profiles, intersect exact owners, and prototype only a general
compiler/runtime rule. Reject any owner whose legal breadth is under three or
whose broad A/B result regresses unlike controls.

Why it matters: this resumes the immediate mission—keep more Able execution on
equivalent native Go carriers and operations while crossing the semantic
runtime boundary only when the language requires it.
