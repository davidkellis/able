# Kernel imports retain canonical member contracts

Date: 2026-11-04
Status: implemented for the covered imports; full v12 and universal warmed 1.02x open

Canonical Channel/Mutex imports now retain their declarations and use the shared
package and callable pipeline. A free function named send can no longer suppress
a compatible channel.send call merely because its own arity differs. Bound,
safe and spawned members, import aliases and complete-versus-partial selection
retain the declared contracts. Both Go modes and the native Go compiler pass
the new three-line shared fixture.

```able
import able.kernel.{Channel}
fn send(channel: Channel i32) -> void { channel.send(7) }
fn main() -> void {
  channel: Channel i32 := Channel.new(1)
  send(channel)
  print(channel.receive() or { err => raise err })
}
```

The preceding compiler rejected the helper body with “function send expects
1 arguments”. The checker and both Go runtimes accept the isolated source and
print its payload. The source free function is not applicable to the two-argument
receiver call; the canonical inherent method remains available under §9.4.

## Cause and correction

A direct-file shortcut sent Channel/Mutex-only imports to the prototype compiler.
A second path installed a declaration-free kernel pkgScope placeholder and
skipped the real kernel module and import bindings. Both erased information
needed for ordinary method resolution and renamed type imports under §13.4.

Those shortcuts and the obsolete package_kernel helper are removed. Explicit
imports load the actual kernel declarations through the existing package graph,
nominal translation and callable pool. Kernel method exports keep their existing
native carrier delegates; private kernel handles are not interpreted as user
storage. No new type-name fast path, candidate priority, runtime representation,
scheduler or AST rule is added. General tasks use virtual threads; the spawned
unbuffered-send case retains their parking/progress path.

A broader fallback suppression patch was rejected because it weakened existing
diagnostics and did not establish complete native member contracts. Its source
and failing tests remain in the unselected trial. Missing arguments can form a
valid partial; negative tests must not mistake those values for invalid calls.

Nine positive JVM cases cover aliases, colliding send/receive/lock names, bound,
safe and spawned calls, source Array controls and viable UFCS selection. Five
negative sources retain argument/type/generic-arity rejection, unknown methods
and actual ambiguity. The shared fixture prints 7,9,ok across the engines. An
independent dynamic package probe imports Channel as Queue, defines a colliding
send helper and returns 11 through dynimport; successful !void def continues.

Nullable Channel.new result-context inference remains separate: constructing
under ?Channel still lacks element evidence. The safe-member case uses an
explicitly typed concrete channel before nullable wrapping. Legacy Array.get,
String/Future members without declaration-backed lookup still expose wider
fallback/partial collisions. Original failing probes remain; this correction
does not resolve every intrinsic/member context or spec ambiguity.

## Validation and performance

Compiler `8570b57962eeae4231f0cf5836d20220b58061660142d08085a31ffae2289e7d`.

Full JVM coverage: 1303 roots, 3004 terminal passes and two skips,
maximum 29.32s. Both strict Go modes pass 3250 terminal tests
each, three skips; maxima 47.24/46.86s. Frontend/driver/dynamic-package
suites pass 835, including 473 checker tests, one skip. The new shared fixture
also passes the native Go compiler. Scoped vet passes. Terminal counts exclude
every ancestor of nested tests; each selected terminal test is below one minute.

Corpus 486/505 preserves all 504 previous sources/oracles/statuses. Nine compile
errors and ten diagnostic cases remain; invalid legacy examples and host-target
requirements must not be accepted merely to improve the count. Full review of
227 numbered normative sections remains open. All 129 checksum rows pass with
344 benchmark inputs unchanged. All 5582 live/frozen hashes match, and the cold
rebuild is byte-identical. No Go runtime/checker, parser, AST, spec, canonical or
archived stdlib, or frozen v10/v11 source changed.

The repository wrapper passes fixture coverage/target checks, then stops before
its Go phase on three existing bytecode evidence spec-fingerprint failures.
Current spec 085e97b2... differs from the historical evidence's 2dbcd789....
Both full Go modes pass separately; fingerprints were not rebased. The full
native compiler audit and its four historical failures were not rerun. The prior
50 scoped native checks remain in their preceding record; this fixture passes.

5/8 fresh windows qualify. Unqualified rows: index_assignments, dynamic_result_propagation, wrapped_await.
All warmup/sample payloads remain; raw ratios and JIT phase reviews are in the
measurement record. No compiler speed change is established. Normal host
activity is allowed. Full v12 and universal warmed 1.02x remain unestablished.

The initial mixed-reference/long profile candidate passed its semantic and
parking controls but established no indexed gain. Its indexed trial/preceding
interval [0.847920,1.206053] crosses 1. All eight windows, frozen compiler/source,
initial setup failures and diagnostic probes remain sealed separately. Runtime
and argument-profile sources match the preceding selected implementation byte
for byte. Future optimization should target demonstrated surviving transport,
allocation and inlining costs rather than broaden profiling speculatively.

## Remaining work and handoff

Complete fully open spawned targets, remaining generic/placeholder and callback
contexts, unimported legacy helpers and nullable constructor contexts. Continue
operator/union/declaration inference, dynamic generic exports, late slots,
repeated-eval ownership/reuse and section-by-section normative review. Preserve
assignment conversions/results, actual void versus nil, returned Error identity,
caller-prepared spawn and Future handle/value/cancellation contracts.

Profile indexed and propagation misses against equivalent native callers; obtain
a JIT-clean await window and
qualify remaining representative concurrent/IO/host applications on each selected
compiler. General void-union coercion, inferred/top-level propagation, nil/void
implementing Error and qualified dynamic package headers remain explicit questions.

Removed inactive private cache/scratch files totaling 4.41GiB apparent
(4.55GiB allocated) across the selected and unselected workspaces.
Each cleanup records its observed free-space delta; normal host activity continues.
Hashed inventories, source snapshots, compilers, testmains and failures remain.
Duplicate raw stdout is losslessly gzip-archived with original/compressed hashes;
all warmup/sample records also remain in uncompressed primary.json reports. Use fresh scratch and leave both evidence checkpoints sealed.

[Validation](../docs/graal-kernel-import-contracts-2026-11-04.json).
[Measurements](../docs/perf-baselines/2026-11-04-graal-kernel-import-contracts.md).
Raw selected evidence: `/var/tmp/able-graal-kernel-imports-c07yelht`.
