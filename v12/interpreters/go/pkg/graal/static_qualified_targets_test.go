package graal

import "testing"

const staticQualifiedDelegationSource = `interface Factory {fn zero()->Self}
struct Counter {value:i32}
methods Counter {fn zero()->Counter {Counter {value:1}}}
impl Factory for Counter {fn zero()->Self {Counter {value:2}}}
struct Other {value:i32}
methods Other {fn zero()->Other {Other {value:3}}}
impl Factory for Other {fn zero()->Self {Other.zero()}}
fn constrained<T:Factory>()->T {T.zero()}
type Alias = Counter
fn main() {
 print(Counter.zero().value);print(constrained<Counter>().value)
 print(Alias.zero().value);copied:=Counter;print(copied.zero().value)
 print(Other.zero().value);print(constrained<Other>().value)
}`

func TestStaticQualifiedDeclarationsAndConstraintDictionaries(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "static_qualified_delegation.able", staticQualifiedDelegationSource)); got != "1\n2\n1\n1\n3\n3\n" {
		t.Fatalf("type-qualified functions: %q", got)
	}
}
