package typechecker

import "able/interpreter-go/pkg/ast"

// An evaluation that declares nothing is checked together with what its package
// has: the expression stands beside declarations that are loaded already. They
// keep the types with which they were loaded (spec 6.10). A parameter that
// nothing described then can be anything, also where the first use that
// anybody sees of it is the evaluated expression:
//
//	p.def("fn make() { { x, y => x + y } }")
//	p.eval("make()(2, 4)")
//	p.eval("make()(\"a\", \"b\")")
//
// The literals of a function without parameter types belong to one call of it
// and its types (spec 7.1.1), so there the expression still decides.

// evaluatedExpressions tells the two apart in the module of an evaluation.
type evaluatedExpressions struct {
	statements map[ast.Node]bool // the evaluated expressions
	loaded     map[ast.Node]bool // what everything else in the module consists of
	now        bool              // one of the statements is being checked
}

// EvaluatesExpressions says that the module to check is such an evaluation:
// these statements of it are evaluated, and the others are loaded.
func (c *Checker) EvaluatesExpressions(module *ast.Module, statements []ast.Statement) {
	e := &evaluatedExpressions{statements: map[ast.Node]bool{}, loaded: map[ast.Node]bool{}}
	for _, statement := range statements {
		e.statements[statement] = true
	}
	ast.Walk(module, func(node ast.Node) bool {
		if e.statements[node] {
			return false
		}
		e.loaded[node] = true
		return true
	})
	c.evaluated = e
}

// EvaluatedStatements are the statements that only have a value: they declare
// nothing and set no variable.
func EvaluatedStatements(statements []ast.Statement) []ast.Statement {
	var evaluated []ast.Statement
	for _, statement := range statements {
		_, assigns := statement.(*ast.AssignmentExpression)
		if _, value := statement.(ast.Expression); value && !assigns {
			evaluated = append(evaluated, statement)
		}
	}
	return evaluated
}

// beginTop notes that a statement of the module is checked now, and begin that
// one in a block is. Where the evaluated expressions stand in a function, they
// end it.
func (e *evaluatedExpressions) beginTop(statement ast.Statement) {
	if e != nil {
		e.now = e.statements[statement]
	}
}

func (e *evaluatedExpressions) begin(statement ast.Statement) {
	if e != nil && e.statements[statement] {
		e.now = true
	}
}

// keepsLoadedTypes reports a literal that an evaluated expression is
// using and whose types it does not decide. context is that of openSource.
func (c *Checker) keepsLoadedTypes(node ast.Node, context string) bool {
	return c.evaluated != nil && c.evaluated.now && context == "" && c.evaluated.loaded[node]
}
