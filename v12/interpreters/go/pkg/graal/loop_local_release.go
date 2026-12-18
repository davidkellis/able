package graal

import "able/interpreter-go/pkg/ast"

// releaseLoopLocal clears the slot of a reference local declared in a loop
// body before its initializer runs. The JVM interpreter treats every slot as
// live, so until the new value is stored the previous iteration's value stays
// reachable: a loop that builds a large value per iteration (a whole file, a
// big array) would hold two of them while the next is made. Compiled frames
// track liveness themselves and drop the store. The initializer cannot see the
// slot (it does not name the binding, and captured bindings live in cells), so
// clearing it is unobservable; an initializer that leaves early leaves the
// binding out of scope.
func (g *gen) releaseLoopLocal(expr *ast.AssignmentExpression, b binding) {
	if expr.Operator != ast.AssignmentDeclare || len(g.loopStack) == 0 || b.slot < g.paramSlots || b.typ.class == "" {
		return
	}
	switch b.typ.kind {
	case kindString, kindStruct, kindArray, kindUnion, kindOption, kindResult, kindInterface:
	default:
		return
	}
	if _, cell := g.cellSlot(b.slot); cell {
		return
	}
	if g.scalarArrays != nil && g.scalarArrays.elided[b.slot] {
		return
	}
	if _, named := localFunctionDeclaration(expr); named {
		return
	}
	if name, ok := declaredName(expr.Left); !ok || patternNames(expr.Right, name) {
		return
	}
	g.a.aconstNull()
	g.a.checkcast(b.typ.class)
	g.a.astore(b.slot, b.typ.class)
}

func declaredName(left ast.AssignmentTarget) (string, bool) {
	switch target := left.(type) {
	case *ast.Identifier:
		return target.Name, true
	case *ast.TypedPattern:
		if id, ok := target.Pattern.(*ast.Identifier); ok {
			return id.Name, true
		}
	}
	return "", false
}
