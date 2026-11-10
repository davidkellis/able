# Current storage for implicit parameters

The Go references now read and write the current lexical binding for an explicit
first parameter. Previously `first = Box { value: 9 }; #value` still read the
entry argument's value `3`. The JVM already implements the specified behavior.

Implicit receiver frames can now retain the owning environment and binding name.
Lookup uses that exact owner, so a later local shadow does not replace the
parameter referenced by `#member`. Ordinary assignment, field mutation, aliases,
explicit-receiver methods, lambdas and captured writes are covered. Frames clear
their retained value and owner when popped.

The bytecode analyzer conservatively retains environment storage when the named
first parameter can be rebound and its body uses implicit access. Its slotless
inline call path installs the same binding reference. Other slot layouts retain
their existing representation. This changes the Go reference runtimes; the
Graal compiler artifact is byte-for-byte unchanged. No named nominal type gets
a special lowering rule, and the canonical AST structure remains unchanged.

The new shared `07_06_implicit_parameter_rebinding` fixture checks rebinding,
writes through `#member`, preservation of an original alias, a local shadow,
a lambda parameter, an explicit method receiver and a captured assignment.
Both full strict Go interpreter suites exercise it. The existing lazy-state
checks also pass.

## Validation and qualification

- Full strict Go packages pass: tree-walker 158.144s; bytecode 156.327s.
- Complete checker/parser/AST suites and scoped vet pass. Targeted JVM checks
  including the new fixture pass in 0.492s.
- The rebuilt reference CLI returns `9` in the retained independent boundary;
  both preceding reference modes return `3` on exactly the same source.
- The Graal compiler and its closed-overlay rebuild retain SHA-256
  `654c77e797870d84fba5a61ab2a6c46976ef462b52a7b64af87ea58c265ba147`.
  Reference CLI SHA-256 is
  `317de6bf48266e859e45b21d16dd5b221c9782d9deca4aea00eef2064d9c7f5e`.
- JVM compatibility evidence extends to 407/440. This explicitly qualifies the
  preceding 439 executions by identical compiler bytes and unchanged source and
  oracle hashes, then appends the newly executed fixture. The entire matrix was
  not rerun. All 227 normative headings remain marked unverified.
- The preceding full JVM suite (545.929s) and all 73 checksum smokes retain the
  same compiler artifact; every one of their 179 benchmark inputs is unchanged.
  Those checks are qualified by identity, not described as fresh reruns.
- The checked performance selector still passes with all 23 closures invalidated.
  Its underlying snapshots are unchanged. The preceding repository wrapper's
  stale static-boundary census digest remains unresolved; it was not rerun here.

The source closure and exact qualifications are recorded in the dated evidence
manifest. No new timing window was attempted. These checks do not establish all
implicit-member cases, complete v12 or the universal warmed 1.02 target.

## Continue

Review deferred implicit accesses and shorthand receiver storage as part of the
normative audit. Complete captured/conditional heterogeneous locals, generic
first-use dictionaries, nominal conversion and namespace publication. Preserve
the earlier measured float miss and investigate cast guard elimination in the
actually selected argument-specialized JVM body. Keep timing and conformance
claims separate, with no historical score transfer across changed artifacts.
