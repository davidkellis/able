# Scalar and await timing audit — 2026-10-28

This supplementary diagnostic follows the complete compact-division timing
window and its frozen-source capture. It reads only artifacts in the previous
and current captured-file maps; both manifest SHA-256 values are in the JSON.
It does not change a timing, source snapshot or acceptance result.

Mixed scalar context worsens from 1.114102 to 1.317518 times native Go;
source-backed scalar context worsens from 1.222842 to 1.320643. Await changes
from 0.938719 (pass) to 1.028515 (miss). All three remain primary misses.
Environment changes from miss to pass; overall counts remain 50/57.

For each of these three workloads, the parent class set changes only in
`able/prog/WideDivision.class`. After excluding that same helper class, every
dynamic child class multiset matches the preceding checkpoint: 10 versus 10
mixed-scalar children, five versus five source-backed children and five versus
five await children. No parent or child program bytecode change is established
by this audit. The cause of timing changes remains unestablished; do not infer
that the timings are equivalent or replace the primary results.

The adjacent JSON retains every class hash and frozen input location. The
adjacent script and log reproduce the comparison. The first failed setup log
is retained: these adapters omit the optional raw-directory field, and mixed
scalar context installs two child sources per cohort. The corrected audit uses
retained-directory roots and compares whole child multisets.

Primary results and limitations:
[complete baseline](2026-10-28-graal-compact-division.md).
