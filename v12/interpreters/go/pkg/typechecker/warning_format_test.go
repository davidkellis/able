package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

// A warning names its place first and no part of the compiler.
func TestWarningFormat(t *testing.T) {
	for _, test := range []struct {
		severity DiagnosticSeverity
		want     string
	}{
		{SeverityWarning, "warning: main.able:4:3 save is a function"},
		{SeverityError, "typechecker: main.able:4:3 demo.main: typechecker: save is a function"},
	} {
		got := DescribeModuleDiagnostic(ModuleDiagnostic{
			Package:    "demo.main",
			Diagnostic: Diagnostic{Severity: test.severity, Message: "typechecker: save is a function", Node: ast.ID("save")},
			Source:     SourceHint{Path: "main.able", Line: 4, Column: 3},
		})
		if got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
