package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// An evaluated expression decides no type of a literal that is loaded already,
// and does decide those of its own literals. In a module that is loaded as a
// whole the use decides.
func TestEvaluatedExpressionsLeaveLoadedLiteralsOpen(t *testing.T) {
	source := `fn make() { { x => x } }
double := { y => y * 2 }
make()(1)
double(2)
{ z => z }(3)
`
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	parameters := func(evaluation bool) map[string]bool {
		module, err := p.ParseModule([]byte(source))
		if err != nil {
			t.Fatal(err)
		}
		checker := New()
		if evaluation {
			statements := EvaluatedStatements(module.Body)
			if len(statements) != 3 {
				t.Fatalf("%d evaluated statements, want 3", len(statements))
			}
			checker.EvaluatesExpressions(module, statements)
		}
		if _, err := checker.CheckModule(module); err != nil {
			t.Fatal(err)
		}
		facts, known := checker.Inference(), map[string]bool{}
		ast.Walk(module, func(node ast.Node) bool {
			if lambda, ok := node.(*ast.LambdaExpression); ok {
				shape, _ := facts[lambda].(FunctionType)
				name := lambda.Params[0].Name.(*ast.Identifier).Name
				known[name] = len(shape.Params) == 1 && !containsUnknownType(shape.Params[0])
			}
			return true
		})
		return known
	}
	if loaded := parameters(false); !loaded["x"] || !loaded["y"] || !loaded["z"] {
		t.Errorf("types known in a module: %v", loaded)
	}
	if evaluated := parameters(true); evaluated["x"] || evaluated["y"] || !evaluated["z"] {
		t.Errorf("types known in an evaluation: %v", evaluated)
	}
}
