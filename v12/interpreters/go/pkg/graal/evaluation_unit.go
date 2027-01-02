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

// evaluationEntry is the function of the module that evaluates: it first gives
// the package's variables their values.
func evaluationEntry(module *ast.Module) *ast.FunctionDefinition {
	for _, statement := range module.Body {
		if fn, ok := statement.(*ast.FunctionDefinition); ok && fn.ID != nil && fn.ID.Name == dynamicEvaluationEntry && fn.Body != nil {
			return fn
		}
	}
	return nil
}

// checkShapes compares the functions of the package that the jar calls with
// those of the loaded program, which the calls reach. They are the same since
// the expression decides no type in them (typechecker.EvaluatesExpressions). If
// they are not, the package is compiled anew with the expression.
func (u *unitBuild) checkShapes() error {
	for _, fn := range activeDeadCode.late.lowered {
		if shape, found := activeDeadCode.evaluated.own[fn.jvm]; found && u.called[fn.jvm] && unitFunction(fn) && shape != callerShape(fn) {
			return &linkedClassError{"function " + fn.jvm + " of the package is " + callerShape(fn) + ", not " + shape}
		}
	}
	return nil
}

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
