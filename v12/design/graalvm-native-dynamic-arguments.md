# Native arguments to named dynamic functions

Date: 2026-11-01

Named late-bound functions now receive checked native arguments through
declaration-owned decoders. This closes the retained nullable-Future input
failure and admits tested nominal, Array, callback, optional and result inputs.
The implementation uses the shared semantic representation and conversion
machinery. It adds no container-name or application-name lowering rules.

## Linking and execution

`META-INF/able-jvm-arguments` associates an exported JVM function with its
original method descriptor, Able declaration and generated decoder class.
Each decoder method accepts one FieldValue and returns the declaration's
native parameter carrier. It uses the same checked semantic projection and
literal adoption as callable-field bridges. Conversion failures become Able
Errors; they do not enter the function body.

The runtime validates the metadata against the currently published target,
loads the helper through that target's owner, and installs exact native
MethodHandle filters. Scalar and semantic filters share one reverse composition
pass, so conversions and Future observations run left to right. Every argument
expression has already evaluated before that pass executes. Reflection and
metadata parsing occur during linking. Stable execution uses the installed
typed call target without an argument array or symbol-map lookup.

Ordinary typed scalars retain primitive call-site carriers. Unsuffixed integer
constants retain their literal status until the producer supplies context;
stored or explicitly suffixed integers retain their concrete widths. Other
tested values cross through the existing semantic encoding, including Future
handles. Mutable values retain their aliases and callback signatures remain
invariant. Symbol replacement builds a new complete target, including its
decoders, before publication. Incompatible replacements install throwing
targets; they do not keep the earlier valid implementation.

## Required types and Future views

Semantic projection tries the raw value against the required type first.
That preserves handles accepted by a Future, optional Future or interface
alternative. If no alternative accepts the handle, projection observes one
Future layer and retries. A required optional/result value can therefore await
its task, while a nested task can expose an inner handle that still matches
the expected type. Failed tasks keep their ordinary raised-error behavior.
Returned Errors remain returned values; this change does not make `or` catch
exceptions.

The retained probe originally rejected `finish(holder?.task)` when `finish`
accepted `?Future i64`. It now prints `pending` before the body releases the
task, then prints `7`. Separate tests cover Future inputs required as `?i64`
and `!i64`, and a `Future (Future i64)` input whose inner task must remain
pending until the callee releases it.

## Evidence and limitations

Fourteen exact programs check aliases, nullable handles, nested results,
optional/result values, contextual constants, width/shape rejection, complete
callback signatures, argument effects, observation order and redefinition.
Eight agree across all three runtimes. A separate source-backed package test
checks native nominal results/arguments, literal ranges and raised errors.
The earlier unsupported-boundary assertion is replaced with executable
128-bit Array and nominal success/rejection cases.

The shared fixture combines six common programs and checks twelve output lines.
The additional Future cases also agree across both Go runtimes as separate
exact programs. Keep the Go conversion, callback-signature and diagnostic
recovery differences in the remaining probes visible.

A Java oracle checks mixed semantic/native filter order and malformed filter
descriptors. Ten artifact checks cover valid metadata and absent, malformed,
duplicate or incompatible metadata/helpers. Nine built source mutations check
the native argument route, literal adoption, conversion order, relinking,
nested results, handle preservation, required Future values and single-layer
observation. Cold class comparisons concern root artifacts; runtime-generated
units still use the selected compiler and do not prove cold dynamic compilation
reproducibility.

Named-call partial application, omitted trailing nullable arguments across
general late-bound shapes, runtime overload selection, generic exports,
retired nominal generations, relative namespaces, unknown-receiver method
selection and general simple indexed writes remain open. Full v12 coverage and
universal warmed execution within 1.02 times native Go remain unmet.

The dated performance record supplies final validation and timing results:
`v12/docs/perf-baselines/2026-11-01-graal-native-dynamic-arguments.md`.

## Process notes

Keep runtime source fixed throughout a full JVM run. Its test executable embeds
the Java runtime while dynamic compilation launches a separately built compiler;
editing shared runtime classes between them creates an invalid mixed-ABI run.
Retain those diagnostic failures without attributing them to one coherent final
compiler. Set the aggregate package timeout explicitly; the JVM suite exceeds
Go's default ten-minute package limit. Continue checking that individual leaf
tests stay below one minute.


## Indexed-loop experiment

Profile the argument-specialized `$profileBody$total` method: the public entry
only dispatches. The selected compiler's steady loop already performs native
array updates. Its generated assembly retains checked addition and strip-mined
induction/address arithmetic. Do not infer the cost of either from assembly alone.

A separate Go overlay duplicates four checked indexed operations, exposing known
low induction bits while retaining each original condition, increment and poll.
It relies on the existing private unit-step proof and shared Index machinery,
with no nominal-type special case. Direct specialization forces both variants:
78 checksum checks cover thirteen counts, and 328 semantic checks cover negative/
unaligned starts, an extreme signed bound, operand prefixes, loop results,
short arrays, overflow state, nominal getter/setter errors and captured counters.
The final trial still misses 1.02 in every qualified cohort (1.081230x mean;
1.041974–1.122087 descriptive interval). Direct forced-variant timings are
unranked; the duplicated variant is much slower. Leave this experiment out of
the selected compiler and investigate inlining/code growth before revisiting it.

Verify that an optimization actually emitted before benchmarking it: compound
increments have already become ordered blocks. Initialize new scratch locals
before all branches so the ordinary fallback and early loop exit verify too.
Force every adaptive variant during correctness checks; short runs can exercise
only the ordinary loop. The rejected overlays, verification failure, complete
qualified window and diagnostic output are retained with the evidence.
