# Graal portable concurrency — 2026-11-07

38/41 selected warmed workloads qualify against equivalent
handwritten standalone native Go. Every selected row was rerun with compiler7;
all preceding workload/source/oracle sets are preserved. Initial compilation
and recorded JIT warmup are excluded. All five cohorts are retained.

Buffered channels measure 0.931607x native Go,
rendezvous channels 1.389887x and pipe streaming
3.349749x. A timed JIT event or compilation span makes a
row unqualified even when its descriptive mean is below 1.02. Rendezvous and
pipe streaming also miss the runtime target. Full application acceptance is open.

The three new programs use real spawned producers, joins, channel operations,
pipe allocation, complete IO and EOF draining. Native Go uses direct goroutines,
channels, os.Pipe and io.ReadAll. Its source is built directly with native go
build, with no Able-to-Go generation or Able runtime imports. Both channel
oracles are n(n-1)/2; the pipe oracle is sum(i mod 251), modulo 2^64. Every
warmup and sample checksum is independently verified. Creation and work remain
inside the timed function. JVM apps receive 20,000 excluded warmups, native Go
100; each has 1,000 samples in each of five alternating cohorts. Earlier rows
retain their original counts. Normal host activity is permitted and recorded.

Qualification requires every cohort ratio, the ratio of means and the upper
descriptive paired t interval to be <=1.02, with no timed JIT event or overlapping
compilation span (2ms margin). These intervals describe the retained cohorts.
No failed cohort is discarded. The table retains every miss.

| Workload | Graal / native Go | Upper paired descriptive 95% interval | Clean JIT window | Qualified |
|---|---:|---:|---|---|
| scoped_generic_bound | 0.581518244 | 0.672553505 | yes | yes |
| polymorphic_field | 0.372242834 | 0.379597632 | yes | yes |
| polymorphic_profile | 0.023876570 | 0.024459215 | yes | yes |
| uncontextualized_results | 0.204316746 | 0.208885739 | yes | yes |
| eager_operator_returns | 0.080391359 | 0.085233529 | yes | yes |
| call_operand_returns | 0.078860657 | 0.080482215 | yes | yes |
| open_callable_spawn | 0.055178622 | 0.058740430 | yes | yes |
| foreign_provider | 0.201814126 | 0.206556027 | yes | yes |
| foreign_mixed | 0.165964741 | 0.167545074 | yes | yes |
| dynamic_generic_exports | 0.206320431 | 0.208801689 | yes | yes |
| dynamic_generic_open | 0.219383427 | 0.221839357 | yes | yes |
| imported_spawn_call | 0.000659239 | 0.000700052 | yes | yes |
| imported_spawn_generic | 0.144784776 | 0.148228000 | yes | yes |
| imported_spawn_open | 0.146445891 | 0.152737376 | yes | yes |
| dynamic_concrete_overloads | 0.206873840 | 0.211806691 | yes | yes |
| dynamic_concrete_open | 0.220878201 | 0.222681085 | yes | yes |
| dynamic_concrete_spawn | 0.000643687 | 0.000707549 | yes | yes |
| retained_generic_call | 0.225146134 | 0.233964021 | yes | yes |
| retained_overloaded_call | 0.217894537 | 0.229529913 | yes | yes |
| retained_spawn_call | 0.000685062 | 0.000806663 | yes | yes |
| generic_member_spawn | 0.006101600 | 0.006333886 | yes | yes |
| generic_member_typed | 0.006314204 | 0.006610602 | yes | yes |
| generic_member_worker | 0.145218798 | 0.146940240 | yes | yes |
| dynamic_method_call | 0.215262246 | 0.230232714 | yes | yes |
| dynamic_method_bound | 0.203555396 | 0.206423131 | yes | yes |
| dynamic_method_worker | 0.232161577 | 0.237643449 | yes | yes |
| dynamic_array_call | 0.779746027 | 0.792504413 | yes | yes |
| dynamic_array_bound | 0.805832024 | 0.833215214 | yes | yes |
| definition_factory | 0.119646170 | 0.121805265 | yes | yes |
| canonical_array_completion | 0.089569086 | 0.092432655 | yes | yes |
| scoped_generic_call | 0.645372228 | 0.650947584 | yes | yes |
| nullable_tail_call | 0.134153609 | 0.137080409 | yes | yes |
| explicit_nullable_tail_call | 0.176438686 | 0.223154402 | yes | yes |
| generic_completion_error | 0.601575992 | 0.713825283 | yes | yes |
| lexical_generic_member | 0.126956562 | 0.130099838 | yes | yes |
| captured_dictionary | 0.380043671 | 0.380958991 | yes | yes |
| open_interface_member | 0.726107135 | 0.851689128 | yes | yes |
| imported_interface_header | 0.761664855 | 0.767124666 | yes | yes |
| channel_buffered | 0.931606758 | 0.946774086 | no | no |
| channel_rendezvous | 1.389887154 | 1.716680829 | no | no |
| pipe_stream | 3.349748585 | 3.395230369 | no | no |

Compiler SHA256: `1aee6edeb8c9d091b0f0a6c0bdc8c7da82a8d204d6d4ef6d506349a529ca48cd`. Frozen semantic inputs: 5965.
Workspace: `/var/tmp/able-graal-concurrency-vlhl8ed6`. All 410 streams and
33,620,500 warmup / 850,000
sample values verify. See [validation](../graal-portable-concurrency-2026-11-07.json).

Array growth and bulk-append prototypes were withdrawn after an unranked
controlled comparison regressed pipe streaming from 3.553x to 5.135x. Their
source, compilers and timing streams remain archived. The final array lowering
and canonical stdlib match the preceding checkpoint exactly. Next work is
general handoff, array/host-bridge cost and scheduler optimization, followed by
fresh clean-JIT application comparisons. Full normative v12 remains open too.
