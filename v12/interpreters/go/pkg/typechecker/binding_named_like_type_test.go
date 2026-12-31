package typechecker

import (
	"strings"
	"testing"
)

func TestBindingNamedLikeTypeWarns(t *testing.T) {
	for field, want := range map[string]bool{"item::Leaf": true, "item::Other": false, "item::leaf": false, "item: Leaf": false} {
		diagnostics := checkLiteralSource(t, "package main\nstruct Leaf { n: i64 }\nstruct Box { item: Leaf }\nfn f(box: Box) { { "+field+" } := box }\n")
		found := false
		for _, diagnostic := range diagnostics {
			found = found || diagnostic.Severity == SeverityWarning && strings.Contains(diagnostic.Message, "write `item: Leaf`")
		}
		if found != want {
			t.Errorf("%s: warned %v: %v", field, found, diagnostics)
		}
	}
}
