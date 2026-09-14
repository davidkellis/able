# Bytecode `Pop -> Jump` Six-Application No-Go

Date: 2026-08-03

Decision: reject the candidate, remove it completely, retain evidence only,
and close the current micro-superinstruction route.

## Candidate

The experiment fused an immediately adjacent `Pop` and resolved backward
`Jump` into one general `PopBackedge` bytecode. It used no application,
container, nominal-type, or measured-frequency rule.

The first implementation exposed an important control-flow constraint.
TapeLang failed immediately with a bytecode stack underflow because a prior
conditional could target the `Jump` directly and bypass the adjacent `Pop`.
Adjacency therefore did not prove a single-entry region. The corrected
general rule retained a plain `Jump` side entry whenever an existing branch
targeted it and fused only the fallthrough discard/backedge path. A dedicated
branch-around-pop guard and TapeLang's public verifier passed afterward.

The corrected static audit found local fused sites in all three material
witnesses:

| Application | Role | Static sites |
|---|---|---:|
| K-Nucleotide | material | 1 |
| Sudoku Masks | material | 2 |
| TapeLang Alphabet | material | 2 |
| Binary Trees | negative control | 1 |
| N-Body | negative control | 0 |
| Policy Record Dispatch | negative control | 1 |

The isolated baseline executable was
`c714937c1e3fa4e51cdfa639e346374d69c08ca781b94b581004b9918b49a385`.
The corrected candidate was
`9162c7c29e4d5b94b8b3619c523649cab78c1a3e4c887d8bb6432d3ed24878a2`.

## Repeated gate

The final gate ran five order-balanced baseline/candidate pairs for each
application: 60 serialized processes on CPU 15, all under a 3 GiB memory and
6 GiB swap ceiling with `GOMEMLIMIT=2GiB`, `GOGC=50`, and disk-backed
`/var/tmp`. Busy-CPU availability was deliberately ignored on this active
workstation. All 60 public verifiers passed, and every application produced
one stable output hash.

| Application | Role | Baseline mean | Candidate mean | Candidate change | Pair wins |
|---|---|---:|---:|---:|---:|
| K-Nucleotide | material | 51.832s | 51.034s | -1.54% | 2/5 |
| Sudoku Masks | material | 28.306s | 35.184s | +24.30% | 1/5 |
| TapeLang Alphabet | material | 29.300s | 27.540s | -6.01% | 4/5 |
| Binary Trees | control | 4.556s | 5.044s | +10.71% | 4/5 |
| N-Body | control | 12.236s | 12.596s | +2.94% | 2/5 |
| Policy Record Dispatch | control | 9.770s | 8.734s | -10.60% | 4/5 |

Lower is better. No timing sample was filtered. Larger kill ceilings were
used only after an immutable-baseline Sudoku run exceeded the earlier
60-second safety limit; the ceilings do not alter measured durations.

The candidate failed both halves of the precommitted retention rule. Sudoku
regressed 24.30%, so not all material witnesses improved. Binary Trees and
N-Body regressed 10.71% and 2.94%, so the negative controls were not clean.

## Restoration and verification

Every candidate production/test change was removed. A clean-cache rebuild
produced
`c714937c1e3fa4e51cdfa639e346374d69c08ca781b94b581004b9918b49a385`,
byte-for-byte identical to the isolated baseline.

The candidate's focused stack, error-before-transfer, unresolved-jump,
side-entry, reach, and emission guards passed before removal. After
restoration:

- `go test ./pkg/interpreter -count=1 -timeout=10m` passed in 240.397s;
- `go test ./cmd/able -count=1 -timeout=10m` passed in 52.492s;
- all 60 final application processes passed their public verifiers;
- each application retained one output checksum; and
- `git diff --check` passed.

One superseded full-suite invocation injected `ABLE_STDLIB_ROOT` globally and
correctly tripped the test that constructs a distinct stdlib root. The
authoritative interpreter rerun left that variable unset and passed.

No compiler, runtime, interpreter, bytecode VM, stdlib, language, benchmark,
dependency, or WASM production change is retained.

## Route closure and next recommendation

The deterministic census now has no untested exact shared micro-region:
generic store/discard, primitive store/backedge, and discard/backedge have all
failed broad repeated gates. Close the micro-superinstruction route pending a
new cross-program profile owner.

Next run an evidence-only CPU, allocation, and dynamic-owner refresh on
`fixed_width_128`, `discrete_event_simulation`, and `regex_stream_audit`.

Why: these are unlike sustained bytecode misses outside the completed
six-application cohort. They cover wide numeric nominals, a generic
application-defined event scheduler, and regex/text processing, giving a
different opportunity to find a shared concrete owner.

What it entails: collect repeated verifier-backed profiles under the existing
CPU/memory contract, normalize aggregate dispatcher frames to concrete
children, and retain no implementation unless one general owner is material
in all three. Named-container and non-primitive nominal special cases remain
forbidden.

Why it matters: bytecode is still the sole unmet performance mission, but the
completed census shows that guessing another smaller fusion would repeat a
closed route. Fresh cross-program evidence is now required to make progress
without benchmark-specific code. Do not begin WASM work.
