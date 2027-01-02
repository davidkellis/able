package graal

import "able/interpreter-go/pkg/ast"

// An evaluation that declares nothing leaves its package as it is: no name of
// the package stands for anything else afterwards. The runtime passes the
// program that the package is now (-evaluated-program). The unit then has the
// expression and what that reaches, and the runtime publishes nothing of it
// (Dyn.java). Other evaluations are compiled as definitions are.

// evaluationPath marks the jar of such a unit.
const evaluationPath = "META-INF/able-jvm-evaluation"

var (
	evaluatedProgram *linkedLibrary
	plainEvaluation  bool
)

func declaresNothing(module *ast.Module) bool {
	if len(module.Imports) != 0 || len(module.Exports) != 0 {
		return false
	}
	for _, statement := range module.Body {
		switch statement.(type) {
		case *ast.AssignmentExpression:
			return false
		case ast.Expression:
		default:
			return false
		}
	}
	return true
}
