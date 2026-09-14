# Bytecode primitive store/backedge six-application no-go

Date: 2026-08-03

Decision: reject the fused store/backedge candidate and retain evidence only.

The experiment fused the exact statically closed primitive block
`StoreSlotBinaryIntSlotConst -> Jump` into one operator-general bytecode. It
preserved the existing checked integer operation, slot carrier, source node,
and backward target while removing one dispatcher round trip.

All 60 precommitted timing processes passed their application verifier.
Policy Record Dispatch improved 2.20% and K-Nucleotide improved 0.41%, but
Sudoku Masks regressed 3.04%. Binary Trees, a negative control, regressed
0.47% on its arithmetic mean. The candidate therefore failed the broad
retention gate and was removed completely.

The machine-readable companion
`2026-08-03-bytecode-store-backedge-six-application-no-go.json` contains every
promoted timing sample, pair delta, output checksum, shape check, and build
identity.

## Candidate

The lowering rule recognized only:

- an existing discarded `StoreSlotBinaryIntSlotConst`;
- an immediately following statically known backward `Jump`; and
- an already-lowered primitive operator and immediate.

It did not inspect an application, source family, named container,
non-primitive nominal type, or measured frequency. The fused instruction
called the existing checked store handler and transferred control only after a
successful store. Overflow retained the original slot value and instruction
pointer.

Focused guards covered successful store/control transfer, overflow without
control transfer, refusal to fuse a forward jump, emitted loop shape, result
discard, and tree-walker/bytecode parity.

The candidate appeared in five of six local application sources:

| Application | Static fused instructions |
| --- | ---: |
| K-Nucleotide | 9 |
| Sudoku Masks | 12 |
| TapeLang Alphabet | 1 |
| Binary Trees | 1 |
| N-Body | 8 |
| Policy Record Dispatch | 0 |

The local-source audit does not include imported program bodies. A complete
verified Policy diagnostic execution counted 3,554,777 dynamic fused
instructions, confirming material imported-program reach despite its zero
local-source count.

## Measurement contract

The isolated baseline was built before the candidate. The candidate was then
built from the same source state plus only the general fusion. The six
applications ran in five adjacent, order-balanced pairs:

- odd pairs used application-forward and baseline-then-candidate order;
- even pairs used application-reverse and candidate-then-baseline order;
- every process was serialized on CPU 15 with one logical CPU;
- the workspace and Go temporary/cache paths were disk-backed under
  `/var/tmp`;
- `GOMEMLIMIT=2GiB`, `GOGC=50`, `MemoryMax=3G`, and `MemorySwapMax=6G`;
- no busy-CPU preflight was used, per the active-workstation direction; and
- every sample was admitted only after its public output verifier passed.

The 60-process cohort completed in 22m31s with a 189.8 MiB peak and zero swap.
All ten outputs for each application have one identical SHA-256.

## Results

Negative delta means the candidate is faster.

| Application | Role | Baseline mean | Candidate mean | Delta | Pair wins |
| --- | --- | ---: | ---: | ---: | ---: |
| K-Nucleotide | material | 52.036 s | 51.824 s | -0.41% | 2/5 |
| Sudoku Masks | material | 26.808 s | 27.622 s | **+3.04%** | 1/5 |
| Policy Record Dispatch | material | 8.188 s | 8.008 s | -2.20% | 4/5 |
| TapeLang Alphabet | control | 24.120 s | 23.118 s | -4.15% | 3/5 |
| Binary Trees | control | 13.604 s | 13.668 s | **+0.47%** | 4/5 |
| N-Body | control | 10.194 s | 10.178 s | -0.16% | 2/5 |

The material applications did not move together. The opcode with the largest
static presence, Sudoku, was slower in four of five pairs. Policy improved in
four of five, while K-Nucleotide's small mean improvement had only two pair
wins. Removing a complete arithmetic/store/backedge dispatch did not clear
the three-unlike-program wall-time bar.

No sample was removed as an outlier. The deliberately balanced order and full
five-pair averages absorb the normal noise of the active workstation.

## Retained state

No compiler, runtime, interpreter, bytecode VM, stdlib, language, benchmark,
dependency, frozen-workspace, or WASM production change is retained.

Every touched tracked source and test file matches its pre-tranche Git state,
and both new candidate files are absent. A restored build has SHA-256
`c714937c...a385`, exactly matching the isolated baseline; the candidate was
`e335dba6...959`. This proves the experimental implementation was removed
rather than disabled.

Verification passed:

- focused slot-constant assignment, loop-discard, and checked-store tests;
- full `go test ./pkg/interpreter ./cmd/able` in 4m29s with a 2.6 GiB
  peak and zero swap;
- performance evidence-ledger and frontier unit tests;
- checked evidence ledger: 23 current closures, zero invalidated;
- checked performance frontier: 132 rows, zero actionable groups;
- exact source-delta checks for all candidate-touched files;
- restored binary identity against the isolated baseline;
- all 60 application verifiers and output-checksum checks; and
- `git diff --check`.

The exact 851,320 KiB disk-backed task workspace and the 41 MiB inactive
`/tmp/able-v12-extern-go` test cache were removed after publication. No active
process held the cache, and no task-owned Go build directory remains under
RAM-backed `/tmp`. These disposable artifacts are not recoverable.

## Next recommendation

Prototype the remaining exact statically closed `Pop -> Jump` block as one
general discard/backedge instruction, using K-Nucleotide, Sudoku Masks, and
TapeLang Alphabet as its material witnesses and Binary Trees, N-Body, and
Policy Record Dispatch as negative controls.

Why: it is the only remaining exact closed block from the deterministic
six-application census that reaches at least 1% in three unlike applications:
1.14% in K-Nucleotide, 1.79% in Sudoku, and 1.53% in TapeLang. It exercises a
different mechanism from both rejected store candidates because it combines
an already-produced value discard with control transfer rather than changing
a store handler.

What it entails: add one shape-only fused opcode, prove stack-depth and
backedge/error semantics, confirm exact emission, then run the same five-pair
six-application verifier-backed gate. Retain it only if all three material
witnesses improve without a negative-control regression.

Why it matters: this is the last currently evidenced micro-region that can
test whether dispatch fusion has broad value. If it fails, the complete
deterministic region census offers no remaining exact shared micro-region,
which is a clear signal to close this route and require a newly profiled
cross-program owner before further VM changes. Do not begin WASM work.
