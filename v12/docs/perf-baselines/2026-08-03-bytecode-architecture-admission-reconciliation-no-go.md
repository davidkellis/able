# Bytecode Architecture Admission Reconciliation No-Go

Date: 2026-08-03

Decision: retain the source-current architecture evidence and no production
code. No compiler, runtime, interpreter, bytecode VM, canonical-stdlib,
language, benchmark, dependency, or WASM implementation is admitted.

## Immediate question

The bytecode mission remains open, but current local-owner and
micro-superinstruction routes are closed. This tranche therefore asked whether
a larger general architecture can materially reduce the gap in at least three
unlike applications while:

- preserving one authoritative semantic runtime;
- defining a bounded execution unit;
- avoiding repeated compiled/interpreted boundary crossings;
- selecting an executable backend rather than a proxy; and
- avoiding application, benchmark, named-container, and non-primitive nominal
  rules.

The answer on current source and evidence is no.

## Source-current frontier

The checked frontier contains 66 bytecode and 66 compiled rows. Thirteen meet
their targets and 119 miss. Bytecode contributes 238.689 seconds, or 98.501%,
of the total 242.321 seconds of target excess. Four bytecode rows meet both
interpreter targets and 62 miss. The frontier selects zero actionable groups.

The source-current dynamic evidence now spans nine unlike bytecode
applications. It selects no shared concrete local owner. The deterministic
region census produced three exact shared candidates, but verifier-backed
repeated A/B gates rejected all three:

| General candidate | Causal reach | Broad result |
|---|---|---|
| Store then discard | 52,334,421 instructions removed, 6.97% | rejected; all five timed pairs regressed |
| Primitive store then backedge | three material applications plus controls | rejected; Sudoku and one control regressed |
| Discard then backedge | three material applications plus controls | rejected; Sudoku and two controls regressed |

The independent Fixed Width, Discrete Event, and Regex Stream refresh then
intersected only at aggregate Go/VM parents, a completed raw-integer leaf, and
one-time small-integer-cache initialization. It admitted no candidate.

## Architecture admission matrix

| Architecture class | Source-current result | Admission blocker |
|---|---|---|
| Typed/register representation | no-go | Transport is 36.205% of 246,759,975 modeled operations. Even free transport gives at most 1.796x and leaves at least 10.201x still required; all three empirical gates were rejected. |
| Go semantic-region tier | no-go | Zero current semantic candidates, zero modeled target closures, and all three executable prototype applications regressed. |
| Native hot tier | no-go | The compiled/native proxy removes a promising 93.742% of bytecode excess, but still leaves 25 target misses and identifies zero eligible hot-function classes, zero contract-eligible functions, and zero selected backends. |
| Portable foreign backend | closed | The longest static primitive span is seven operations; there is no contract-eligible bounded function or selected executable backend. |
| Shared-runtime closed region | closed | Five modeled rows are material, but only one bounded adapter-free row and one unlike family qualify. The other four require wholesale interpreter-runtime ownership. |

The native proxy is useful evidence that native execution could be
performance-capable. It is not an implementation plan: compiled whole-program
timings do not identify which bytecode unit can safely cross once, how it
preserves VM semantics, or which backend executes it. Implementing from that
proxy would implicitly authorize either a second semantic runtime or a broad
interpreter-runtime migration, both outside this tranche.

The shared semantic ABI remains a feasible codec/layout research result, not
production authorization. Its bounded closed-cut follow-up reaches only one
of the three required unlike families; four of five material opportunities
would replace interpreter ownership wholesale.

## Admission decision

No architecture satisfies the complete gate. The retained result is:

- refresh and preserve the checked architecture dependency chain;
- attach current dynamic and scorecard evidence to the existing bytecode
  architecture closure;
- retain no source or runtime implementation; and
- do not manufacture an A/B candidate without a bounded general mechanism.

This conclusion does not weaken the bytecode performance goal. It identifies
the exact missing input: an authorized, executable, semantics-preserving
architecture with a bounded crossing unit, or new checked evidence that
invalidates a current closure.

## Next recommendation

Next place bytecode implementation performance work on an evidence-triggered
hold and request an explicit maintainer architecture decision before expanding
scope.

Why: current local, micro-region, register, semantic-region, native-tier,
portable-backend, and bounded shared-runtime routes admit no implementation
under the governing constraints. Repeating another helper, opcode cohort, or
proxy study would cycle through completed causal routes.

What it entails: keep the closure ledger source-current and resume
implementation if a spec, stdlib, runtime, or newly profiled source change
invalidates a tracked closure. Otherwise a maintainer must explicitly choose
and scope a meaningful expansion: a concrete executable foreign backend, a
broader interpreter-instance runtime migration, or a revised performance
target. Any chosen architecture still needs verifier-backed, repeated,
three-unlike-application A/B evidence and must minimize boundary crossings.

Why it matters: this prevents endless no-go tranches and unapproved
second-runtime or boundary-heavy work while making the remaining product-level
decision visible. Compiled performance remains closed and WASM remains
deferred.
