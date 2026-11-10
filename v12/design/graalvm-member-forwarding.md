# Callback inputs through members and complete function parameter lists

Callback input discovery now follows checked receiver/UFCS, inherent,
concrete type-qualified, lexical and interface call paths. Plain function fields
supply their declared contract before methods. Every remaining viable candidate
must agree on complete semantic input types, including captured dictionaries.
Known other arguments filter candidates; input discovery never selects the final
overload or erases a stored function's signature. The ordinary matcher still
checks bodies, results, specificity, conversions and invariance.

Method owner requirements are checked at the caller using declaration-owned
names. Method binders shadow owner binders without overwriting their obligations.
Only method source parameters accept explicit arguments; synthesized parameters
and the bound receiver remain internal. Temporary templates retain the original
method AST identity so cyclic body inference shares the active bounded probe.
Simple concrete constructor aliases follow the existing definition-value route.
Generic interface slots contribute declaration templates without treating cached
specializations as additional source overloads. Fully closed slots check known
other arguments before contributing their callback inputs. Optional/result
callback parameters supply payload input types; Future parameters remain handles.

The shared Go parser had a separate higher-order type bug: fn(i64, String)->i64
and nested fn-prefixed annotations lost all but their first parameter. The
existing grammar already emits a full parenthesized parameter list. A new corpus
case records that tree before the mapper change. Mapping now visits the list
rather than mapping it as one grouped generic argument. Canonical AST structures
are unchanged. Empty, pair, nested and nullable/result inputs have parser tests;
the full grammar corpus, parser and typechecker suites pass. Both Go interpreters
and Graal use the correction. No grammar or generated parser asset changed.

A full initial JVM run passed, but an additional field-priority probe exposed a
regression in the first candidate. An Apply-valued field was ignored while a
same-named inherent method contributed incompatible callback inputs. The parent
executes 341; the candidate rejects the callback. Input discovery now treats other
field kinds as a barrier rather than consulting shadowed methods. Other uses may
still supply a valid context, restoring the parent's behavior. A built mutant
restores the faulty branch and is detected by the same positive source. The full
selected JVM suite is rerun. New inference directly through wrapped/Apply-valued
fields remains open; this correction does not invent their input contracts.

The five original member-category reproducers are independently checked against
both Go interpreters. The parent rejects their unannotated callbacks; the selected
compiler executes each expected output three times under JVM verification.
Focused tests also cover overload filtering, mutable captures, generic/native and
nominal results, owner/method shadowing, nullable tails, private implementation
choices, lexical names, copied definitions and field priority. Negative cases
retain explicit signatures, ambiguity, monomorphic storage and private visibility.
The new seven-line static fixture agrees across both Go runtimes and Graal.

An early authored alias example conflated a singleton value and a copied
constructor definition. Both Go modes permit its singleton form; the original
source and JVM difference remain retained. The positive uses the existing
named-field constructor alias route. The full singleton/namespace policy is
outside this scoped review; no new static-through-instance rule is added.
An early minified benchmark also exposed the existing compact-less-than parsing
gap. Its exact failed source is retained; the new, unpublished benchmark uses
ordinary spaced comparisons. Broader whitespace/generic-argument disambiguation
remains open. Neither probe becomes a normative rejection rule.

The new program is introduced at runtime and reduces one million calls through
an inferred member helper. A receiver contributes 3 and a captured record adds
4, giving n*(n-1)/2+7*n. Native Go uses ordinary generic helpers, a stored closure
and the same records/loop without inlining barriers. Generated bodies and
callbacks retain primitive long signatures. Shared nominal translation handles
the records; no program or container name selects a lowering rule.

Initial selected windows use 50000 excluded JVM workload calls, a 200ms carrier
hold after 40000, then 10000 final warmups. The first worker cohort still contains
VM collection/scheduler compilation; all original samples remain unqualified.
The complete five-cohort repeat uses 100000 excluded JVM calls, with its hold
after 90000. Native Go retains 100 cache/scheduler warmups. Raw checksums, clocks,
process stdout, JIT queue/nmethod/trap/invalidation/task-span review and confidence
intervals remain bound to compiler identity. An unselected worker process also
hit the old 60-second overall launcher limit. The selected benchmark-process
limit is 180 seconds; timed operations, inputs and samples are unchanged. The
position within that failed warmup/sample process cannot be recovered from its
unretained partial stdout. Test leaves and conformance limits remain unchanged.

JFR diagnostics on the immutable parent's actual worker retain 1041 sample-phase
CPU observations, including 371 stacks with its native worker frame, 68 with
Futures.poll and 94 with Chan.receive. Estimated allocation samples highlight
StackChunk, virtual-thread scheduling actions and condition nodes. These are
sampling diagnostics, not qualified timings or exact allocation totals. They
identify remaining concurrency costs beyond scalar lowering. Java scheduler,
channel, IO and await implementation bytes are unchanged in this tranche;
general tasks continue to use virtual threads.

Remaining work includes arbitrary local flow, nested qualified paths, constrained
interface static contexts, wrapped/Apply field inference, unknown dynamic
receivers, retired executable/proof graphs, full host/concurrency coverage and
all remaining normative reviews. Complete callable/name-resolution semantics and
the non-callable field collision question remain unaudited. Full v12 and universal
warmed execution within 1.02x native Go are not established.

Process lessons: probe category priority independently of full-suite success;
retain native field barriers during input inference; preserve owner and method
scopes separately; inspect parse trees before changing AST mapping; retain failed
authored examples rather than weakening the spec; record every miss and repeat
whole cohorts when additional initial compilation is observed. Do not infer an
application-wide speed guarantee from one native callback workload.
