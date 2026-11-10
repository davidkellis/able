# JVM module/declaration tranche: warmed comparison

Date: 2026-10-23T23:25:21.451475+00:00

Five independent alternating process cohorts per kernel; ten warmups and ten timed samples per process. Every returned checksum was checked. Measurements cover only the warmed run method; compilation, launch, and first definition are excluded from its timing and retained separately in the JSON.

Verified 1,800 warmup and 1,800 timed results, plus 135 installation records, across nine kernels, native Go, the preceding compiler, a cast-only control, and the current compiler.

| Kernel | Current / native Go time | Cast control / current speedup | Previous / current speedup | <= 1.02 Go |
| --- | ---: | ---: | ---: | :---: |
| arithmetic | 0.9714 | 1.0018x | 1.0004x | pass |
| array | 1.5779 | 1.0051x | 0.9999x | miss |
| bool_array | 0.8097 | 0.9995x | 1.0008x | pass |
| text_array | 1.1608 | 0.9976x | 1.0035x | miss |
| wide_array | 1.5559 | 1.0013x | 1.0045x | miss |
| wide_bool_array | 0.6765 | 1.0081x | 0.9994x | pass |
| wide_text_array | 1.2930 | 1.0023x | 1.0000x | miss |
| text | 0.3341 | 1.0024x | 0.9995x | pass |
| float_arithmetic | 1.3998 | 1.0498x | 1.0476x | miss |

Five rows still miss: array, text_array, wide_array, wide_text_array, float_arithmetic. Neither the <=1.02 goal nor representative application parity is established. Eight current/control rows report zero timed allocation; text reports 12,000,000 bytes per 500,000-iteration run. These observations exclude allocation outside the timed method.

The float cast change is the only difference between current and cast_control. It improves that kernel in every paired cohort, by 1.0498x overall (about 4.7% less elapsed time). The float kernel still takes 1.3998 times native Go time. Changes below 1% in other rows are not credited as improvements.

CPU affinity: 0. JVM flags: `-Xbatch -XX:ActiveProcessorCount=1 -Xms128m -Xmx512m`. The JSON retains toolchain versions, artifact/source identities, raw cohort records, allocation observations, and cold costs.

Conformance: 93/286 fixtures, with no preceding-pass regressions and no compiler panics. There remain 177 compile errors, one output mismatch, ten unverified diagnostic cases, and five unverified setup cases. All 227 spec headings still require integrated normative review. The ensure-error manifest continues to omit stderr that spec 15.3 requires.

Builds: `/var/tmp/ablegraal-v12-modules-final-verified`, `/var/tmp/ablegraal-v12-modules-final-control`, and the unchanged preceding `/var/tmp/ablegraal-v12-lexical-values-verified`. Source snapshot: `/var/tmp/able-graal-modules-final-source`. The adjacent `source-manifest.json` matches the current/control binary hashes in this benchmark and the final conformance report. `float-control.patch` reproduces the control from current source.
