# Future helper capture — application controls

Compiler: `39d49b2d4f575c4f73f3f76740888a36eda10e536c06179bc93818e4ce4a3c1d`.
Source: `/var/tmp/able-graal-future-ufcs-h7igh6en/source1.json` (6017 pinned inputs).

This increment corrects inferred Future helper checking and captures in the
reference runtimes. The JVM already executes the program with checking off;
strict source checking now accepts it. No new performance qualification is made.

All three complete application controls pass their five-sample checksum smokes:

| Application | Class instances compared | Added or changed classes |
| --- | ---: | --- |
| Pipe stream | 561 | 0 |
| Channel rendezvous | 391 | 0 |
| Buffered channel | 391 | 0 |

All 1343 class instances match the preceding loop compiler after normalizing
only the compiler executable's literal path. Inputs and canonical stdlib bytes
remain pinned. These are semantic/artifact controls, not new timing measurements.

The preceding loop compiler's Future/counter rows remain unqualified at
1.176866x and 1.692013x equivalent handwritten native Go for 100000 and one million
iterations. The older buffered 0.945192x, rendezvous 1.308910x and pipe 3.343170x
measurements also retain their original compiler and workload scopes. No outcome
is transferred to a different compiler solely from these checksum/class controls.

The acceptance target remains warmed Able elapsed time / equivalent standalone
native Go elapsed time <=1.02 per representative workload, excluding recorded
initial warmup. Able compiled to Go is a semantic oracle, never this baseline.
Full normative v12 and application-wide performance acceptance remain incomplete.

Validation: 297 fresh JVM roots, 262 selected fresh Go interpreter
roots, the full checker suite (332 roots/190 subtests), all 540 strict
fixtures in both Go modes and both harnesses, and fresh JVM compatibility
521/540 with all prior sources/oracles/statuses preserved. One existing unit
root initially failed because its example source was absent from staging;
the byte-pinned supplemental input and corrected retry are recorded separately.
A bytecode inspection also required the unchanged bounded javap wrapper adjacent
to java; that missing-tool setup failure and corrected retry are retained.
Ten exact strict
diagnostics pass. The required wrapper retains three inherited failures.

[Design and remaining work](../../design/graalvm-future-ufcs-captures.md).
