# Dynamic imported declaration headers on GraalVM

Status: integrated and validated on 2026-11-07. All 1,548 JVM roots,
530 strict shared Go fixtures in both modes and all 38 selected warmed native Go
rows pass. Full normative/application acceptance remains open.
Evidence: `/var/tmp/able-graal-imported-declarations-tsbi78rc`.
[Validation](../docs/graal-dynamic-type-imports-2026-11-07.json) and
[measurements](../docs/perf-baselines/2026-11-07-graal-dynamic-type-imports.md).

## Problem and implementation

A dynamic consumer could import a producer's interface and nominal definitions
but could not declare an implementation: header collection reported `unknown
interface Valued` before the ordinary dynamic import binding pass. Both Go
interpreters execute the retained control and print 7/900/11.

The cold definition compiler now receives parser-owned declaration snapshots
from already defined packages. Java transports the snapshots; it does not lex
Able source. The compiler restores type declarations and their retained dynamic
type dependencies in separate scopes before collecting consumer headers.
Original declaration origins and nominal prefixes determine identity. Only
selected public definitions enter the consumer's type maps. Callable imports
continue to use their existing runtime lookup.

The original declaration snapshot remains version 4. A separate
`ABLE-JVM-TYPE-IMPORTS-1` archive records which producer generation each parsed
import binding used, including dependencies. Extending a consumer reuses those
bindings even after the producer replaces its interface and struct. A new
explicit import can acquire a new generation. The retained type import graph
also contributes to the code-context digest. Cold owner capabilities retain
the matching original loader; ordinary nominal identity, class-image and
dependency checks govern reuse. The protocol currently limits wire snapshots
to 32 MiB and nested restoration to 16 owners, failing before publication.

Restoration includes type headers and retained dynamic imports. It does not
recompile producer functions or implementation bodies, copy producer globals,
or run producer initializers. Captured producer dictionaries continue to belong
to their original executable views. Self-contained defaults use their original
interface scope; complete executable default-body dependencies remain work. Unavailable producer
functions, values and static imports keep lexical reservations. Validation of
an actually lowered default body rejects unresolved references, preventing a
private producer name from falling through to a consumer binding or builtin.
Local shadows still work; unused defaults do not block an existing producer
view or a consumer override.

Open member lookup also collects visible concrete interface implementations
as receiver alternatives through the ordinary callable pool. This applies to
nominals generally. Stored fields and captured interface members are probed
first, so a consumer implementation can serve a raw producer Item without
replacing the producer-private view held by a generic closure. Generated calls
keep native JVM signatures and the existing checked call/partial adapters.

## Focused coverage and acceptance

Thirteen new JVM roots cover the original 7/900/11 control, typed/aliased headers,
initialization count, producer replacement with incompatible interface and struct
shapes, parameterized interfaces and self-contained defaults, private-import
failure before publication, inherited retained dependencies, already loaded
source packages, and captured interface views competing with concrete methods.
The shared `exec/13_49_dynamic_imported_interface_headers` fixture and all 529
preceding fixtures pass both strict Go exec/parity harnesses. Existing
open-interface roots also pass.

The new counter workload uses a runtime consumer implementation on an open
producer value. Its baseline is handwritten standalone native Go directly
calling the equivalent concrete counter method. Initial compilation and JIT
warmup are excluded; every result uses an independent wrapping checksum.
The 37 preceding selected rows are freshly qualified with this compiler.
No result here establishes application-wide or universal native Go performance.

## Remaining work

Acquire source-backed type declarations on demand when their package has not
already loaded. Restore complete static dependency and executable default-body
graphs, including producer-private helpers, their original live global cells,
and inherited/anchored recursive owners. Keep valid unsupported controls
explicit; do not substitute a consumer helper or replay initialization.
Generic open interface method values, definition-target and caller-private
foreign proofs, and runtime-only receiver specialization also remain open.

Complete normative v12 coverage and representative concurrent/IO applications
against native Go remain separate acceptance requirements. General tasks still
use JDK virtual threads, with only previously proven bounded pure tasks elided.
This change chooses no broader void/union coercion, propagation, field collision,
or interface Error policy. Frozen workspaces and archived stdlib are unchanged.

## Validation and process record

The original control is retained unchanged; JVM and both Go modes print
7/900/11. A producer-private default/helper control still reports its missing
producer binding on JVM; both Go modes print `owner`. It remains a valid
unsupported program, not a changed negative oracle. Keep mixed retained
declaration generations and complete owner graphs explicit as well.

The first unaccepted compiler passed 38 timing rows, but an additional scope
control exposed a private producer print falling through to the builtin. It was
never promoted. The corrected compiler reserves producer names and rejects an
actual imported default body when its executable scope is unavailable. Global
callbacks and static imports are covered too. Locals still shadow normally;
unused defaults do not block captured producer views or consumer overrides.
Every final JVM and performance run uses the corrected compiler.

Cold rebuilding with an empty cache yields the same compiler bytes. All
5955 live/frozen inputs and every preceding sealed file verify.
The wrapper's three fingerprint failures are unchanged. Owned cache cleanup
reclaims 11.702 GiB allocated. Superseded prototype qualification data
is compressed with every byte/hash verified before removing its live temporary
directory; accepted measurements remain live. No shared/global caches are removed.

Module imports move into the generated initializer during global preparation;
header restoration must inspect that module-owned body without eagerly walking
imports inside arbitrary functions. New Java runtime files must join
`runtimeJavaSources` as well as the embedded source inventory. Stored/captured
member probing must remain ahead of concrete implementation alternatives.
