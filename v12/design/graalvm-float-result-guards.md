# Floating casts after JIT inlining

The source shape of a floating cast does not predict its optimized producer.
A local identifier can contain a large inlined arithmetic call. The preceding
compiler guarded direct arithmetic's converted integer result but guarded the
floating input for identifiers/calls. The latter can duplicate the producer
around the range guard after inlining.

The new candidate applies the existing converted-result guard uniformly to
signed floating-to-integer conversions. The fast path retains primitive
carriers; endpoint/zero/NaN candidates run the existing full input validation.
Unsigned-64 and wide-integer helpers remain separate. Truncation, NaN/infinity,
range errors, evaluation count and operand side effects are unchanged.

Both frozen experiment builds match, and focused numeric/dynamic/indexed tests
pass. A quiet paired five-cohort pilot uses the unchanged sources/controls,
1,000 excluded warmups, 100 samples and every checksum. Mixed and source-backed
scalar context improve to 0.904988x and 0.911398x Go, about 29%/28% faster than
the preceding compiler in every cohort. Float literal context improves to
0.174321x Go. Float arithmetic's executable payload is identical across the
pair and still misses the target; its 1.56% timing difference is not attributed
to a code change. This pilot is not full 60-workload acceptance.

The selected compiler is `5c156d648b3e03dd902fe57e4f5383d6b9c3dc84de988dcef885c9859a5f59b0`;
both selected/reproduced builds agree. JVM short, vet and all 1,093 Unicode cases
pass. Both complete compatibility matrices preserve all 416 inputs/oracles and
passes at 376/416 current-library and 363/416 older-library. Twenty cancellation
runs per library retain the known failure. The unchanged reference CLI and 3,920
reference/checker/parser/fixture source files bind the reused Go interpreter
checks and inherited broader backend failures/timeouts.

The fresh quiet full 60-workload window passes 56/60 with four misses and no
benchmark failures. All 600,000 excluded warmup and 109,000 sample checksums
match. Every preceding source, native control, harness, flag, cohort, sample,
warmup and oracle is unchanged; all 134 frontier inputs are retained. Mixed and
source-backed scalar context take 0.892982x and 0.903825x Go. Indexed-result
handling remains 0.531503x Go. Float arithmetic misses at 1.073731x, spawn handoff
at 1.194770x, recursive quicksort at 1.213325x, and await at 1.022657x. Await and
canonical Ratio cross the 1.02 boundary between preserved windows; Ratio's new
mean is 1.019316x but several cohorts exceed 1.02. Do not attribute those boundary
changes to the cast optimization or call them universal guarantees. The indexed-propagation checkpoint and both prior cast
strategies remain frozen, including the rejected input-guard experiment.
Do not infer full v12 or the universal 1.02 goal from this increment.
