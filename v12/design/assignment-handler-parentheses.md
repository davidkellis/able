# Assignment handlers and parentheses

The grammar already distinguishes `value = source or { fallback }` from
`(value = source) or { fallback }`. The first handles the RHS before assigning;
the second handles the assignment's result. That distinction matters for
indexed writes: the RHS can succeed while the setter returns an Error.

The canonical AST mapper previously pulled every assignment out of a handling
expression and attached the handler to its RHS, including parenthesized
assignments. Repeated parentheses did not avoid it. This also hid several
otherwise valid explicit-handler JVM migration cases. Preserve the original
failed migration probes; the issue was shared parsing, not three independent
JVM result-lowering failures.

Four new grammar corpus cases establish the existing parse trees before the
mapping fix. The mapper now wraps the complete parsed handler subject without
reassociating assignments. AST tests cover unparenthesized assignment, one and
two parenthesis levels, storing a handled result in a declaration, and chained
handlers. New shared fixture `05_03_assignment_handler_grouping` exercises nil
assignment results, simple and compound indexed Error results and RHS effects.
The preceding 417 fixture inputs and expectations are unchanged; the corpus
now has 418 cases.

Validation: grammar corpus 45/45 parses; full Go parser package 0.153 seconds;
strict fixture execution and tree-walker/bytecode parity pass; full interpreter
packages pass in tree-walker mode (131.606 seconds) and bytecode mode (130.357
seconds); parser/interpreter vet passes. Individual new tests are below one
minute. The root wrapper's dated performance-ledger closure check remains open.

Frozen reference builds with the parser correction reproduce SHA-256
`8258be5582208bb1b3433d23e8d496cb058568631801c2d742698833dd419843`.
The isolated JVM outcome/scalar candidate4 reproduces
`7497e3517cc7730ec0a82e8a336f51d717b33759093101fa162734d9af025249`.
Its expanded outcome/fixture tests pass in 1.476 seconds. It runs fourteen of
the sixteen separately prepared handler examples with their original expected
outputs. The remaining examples need a nil-preserving generic match and
handled Future receiver work; this is not full conformance or promotion.

Artifacts: `/var/tmp/able-graal-assignment-or-*` and
`/var/tmp/able-graal-native-read-outcomes-candidate4-*`. Preserve published
earlier manifests and their spec/source hashes as historical evidence. Source
reuse proofs predating this shared parser edit cannot validate current builds.

Process: when an `or` handler appears to be ignored, inspect the canonical AST
and grammar boundary before changing backend result inference. Handlers on
fallible assignments must be tested with an actual failing setter, not only a
successful assignment.
