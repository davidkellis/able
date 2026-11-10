# Future cancellation with channel barriers

The new `12_04_future_cancel_barriers` fixture checks cancellation without
assuming an executor's task order. It supplements the older scheduling fixtures;
their sources and expected outputs are unchanged.

A rendezvous channel proves that the worker has entered before the coordinator
requests cancellation. A separate buffered channel releases its protected block.
An `ensure` block publishes `future_cancelled()` with a non-blocking send, so the
observation remains available if cancellation interrupts a blocking receive.
The observation channel supplies synchronization. Cancellation status does not
serve as a join (§12.1.1).

Repeated `value()` observations must agree with the terminal status. Because
cancellation is best effort, the test accepts the applicable Cancelled, Resolved
or Failed outcome rather than prescribing when cancellation becomes terminal.
It separately verifies that cancelling an already resolved Future preserves its
value and Resolved status, including repeated cancellation calls.

The coordinator itself runs in a spawned context. This lets the serial Go
executor suspend channel operations normally; root synchronous kernel calls can
otherwise report that a receive would block outside asynchronous context.

## Verification

- Both complete strict Go interpreter suites pass: 130.392s and 129.619s.
- The focused test exercises both modes with serial and goroutine executors,
  five repetitions each (0.747s). Its race run passes (4.253s).
- The JVM test repeats the fixture five times (0.459s), and the conformance
  harness records 20 independent fresh JVM executions. Scoped vet and the
  executable coverage index pass.
- The compiler rebuild is identical to the preceding selected compiler,
  SHA-256 `abee152d0b2cc8be8106f1e52d6068d3012ae89e7c3c3e4e4701c971fb935bc9`.
  Its full JVM suite (502.597s) and 73 checksum smokes retain that artifact.
  All 179 benchmark inputs are unchanged; those checks were not rerun in full.
- Compatibility extends from 407/440 to 408/441 by verifying every preceding
  source/oracle hash and executing the new fixture 20 times. This is explicitly
  qualified evidence, not a fresh complete matrix rerun.

The initial full Go runs omitted `ABLE_EXTERN_CACHE_DIR` and failed when shared
extern images had incompatible Go plugin identities. The raw failures are
retained. Restoring the established isolated cache fixed both runs. Always carry
that environment setting into broad Go tests; do not clear shared caches or
suppress extern checks to obtain a pass.

## Performance attempt and continuation

After the preceding compiler checkpoint was archived, a fresh 73-workload
native comparison failed quiet admission with zero rows measured. It required
60 uninterrupted quiet seconds within a 120-second admission bound, retaining
whole-window monitoring if admitted. Other Go build/test and service-test
processes remained active. No unrelated process was changed. The plan,
controller and failed status are retained; no timings or scores transfer.

The repository wrapper retains its later historical native hot tier design spec
fingerprint failure. The repaired historical census input and complete opcode
inventory remain valid. The selector retains all 23 closures as invalidated.
Full v12 conformance and universal warmed 1.02 remain unmet.

The isolated result-context probes identify the next reference-checker gap:
`Future.value()` has type `T | FutureError`, but the strict Go checker rejects
it as a `!T` argument and an inferred/tail `!T` return. It also rejects a concrete
Error implementation as a `!T` argument. The JVM accepts these valid cases.
An annotated local binding already works in all runtimes; an incompatible
success type remains rejected in all runtimes. Preserve these positive and
negative controls while fixing general value-context assignability. Do not
infer Error implementation from a nominal type's spelling.

Other open work includes captured/conditional heterogeneous storage, first-use
generic interface slots/proofs, nominal representation conversion and namespace
publication/lifetime. The 227-heading normative review remains open.

The [dated record](../docs/perf-baselines/2026-10-30-graal-future-cancellation-barriers.md)
links the source/evidence supplement to the preceding immutable compiler record.
