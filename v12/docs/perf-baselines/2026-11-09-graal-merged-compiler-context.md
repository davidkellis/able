# Retained generic contexts versus native Go

Date: 2026-11-09. Compiler `aa5a36bb1fa5c95259f940f188e42eab5c2c7a6768f9f82e03689c8378a6f71b`.

| Case | Native Go ns | Graal ns | Graal / Go | Qualified |
|---|---:|---:|---:|---|
| captured_override | 1562.279 | 484.094 | 0.309864 | yes, this workload/artifact |
| merged_override | 1498.843 | 495.158 | 0.330360 | yes, this workload/artifact |

Merged `dyn.def` generations now retain the compiler inputs needed for late
captured generic slots: declaration origins, nominal prefixes, prior globals,
callable bindings, imported declaration snapshots and evaluation context.
Old views preserve their captured dictionary; fresh views can instantiate the
selected generic override/default after publication. Private helpers use their
original namespace, observe compatible replacement and share live root cells.

Fresh validation: 95 JVM roots pass without skips (maximum 13.52s).
The new fixture passes both official Go harnesses in both execution modes.
JVM corpus: 539/558 pass, preserving all 557 preceding sources/oracles/outcomes.
Nine raw compile failures and ten default unverified diagnostics retain their
previous disposition; all ten exact strict diagnostics pass separately.
Thirteen actual-checkout roots, scoped vet and an identical compiler rebuild pass.
The original wrapper retains the same three inherited admission/budget failures.
No Go runtime/checker, AST, spec semantics or canonical stdlib implementation changed.

Fresh warmed comparisons against standalone handwritten native Go both qualify:
original source path 0.309864x (484.094 vs 1562.279 ns),
merged-definition path 0.330360x (495.158 vs 1498.843 ns).
Each call resets state and executes the full 1000-step accumulation loop.
All ten cohorts and upper descriptive intervals meet 1.02, and all ten timed
windows are JIT-clean with active regular-entry level-4 JVMCI guest code.
JVMs receive 320000 excluded warmups per cohort; Go receives 100. All 3201000
warmup and 80000 timed payload rows are checked. Each exact timed JAR also passes
320000 warm calls and 18 changed inputs, including wrapping overflow.
No older qualification transfers to this compiler or to an untimed actual binary.

Full v12 and application-wide <=1.02x remain unmet. Consumer constraint/dependent
dictionaries, nominal slots, nested ownership graphs and other performance misses
remain. Previous pipe/cleanup windows keep their original compiler scopes.
Tasks retain virtual threads and caller-side spawn preparation. Heavy jobs remain
serial under the original 3 GiB cap, 2 GiB high, zero swap, 128 pids and 8 GiB
host reserve. Observed peak: 1.485 GiB; no OOM observed.

A separate non-generic compiled-backed dependency control prints 8/51/9 in both
the frozen and candidate Graal compilers. Both Go CLI modes stop after 8 with an
undefined Item error. Those failures remain separate evidence for dependency-state
and compiled-backed namespace investigation; no replacement oracle was selected.
General void-union coercion, inferred/top-level propagation and nil/void Error
implementation questions remain explicit. Frozen workspaces and archives stay
read-only; the canonical external stdlib is unchanged.

Raw phase reviews, XML, payload rows, artifact inventory and source hashes:
/var/tmp/able-graal-generation-context-1f0zso6w/qualification-{captured_override,merged_override}.

See `../../design/graalvm-merged-compiler-context.md` and `../graal-merged-compiler-context-2026-11-09.json`.
