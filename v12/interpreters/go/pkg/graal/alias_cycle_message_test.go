package graal

import (
	"strings"
	"testing"
)

// Spec 4.7.5 names this diagnostic.
func TestAliasCycleReportsNontermination(t *testing.T) {
	for _, source := range []string{
		"type A = B\ntype B = A\nfn f(x: A) -> i32 { 1 }\nfn main() { print(1) }",
		"type L T = L T\nfn f(x: L i32) -> i32 { 1 }\nfn main() { print(1) }",
	} {
		_, err := compileSource("alias_cycle.able", []byte(source))
		if err == nil || !strings.Contains(err.Error(), "Type alias expansion does not terminate") {
			t.Fatalf("alias cycle: %v", err)
		}
	}
}
