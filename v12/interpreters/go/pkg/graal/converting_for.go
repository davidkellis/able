package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// A name with a type in the head of a loop converts each element, as a
// declaration does (spec 8.2.2): `for n: i64 in xs { ... }` over an Array i32
// is `for e in xs { n: i64 := e; ... }`. A loop over elements of that type
// needs no such step and stays as it is.
func (g *gen) convertingLoop(loop *ast.ForLoop) *ast.ForLoop {
	if loop == nil || loop.Body == nil {
		return loop
	}
	if converted := g.convertedLoops[loop]; converted != nil {
		return converted
	}
	typed, ok := loop.Pattern.(*ast.TypedPattern)
	if !ok || g.convertedFrom[loop] || g.inDynamicRealm() {
		return loop
	}
	if name, ok := typed.Pattern.(*ast.Identifier); !ok || name.Name == "_" {
		return loop
	}
	declared, err := g.testedType(typed.TypeAnnotation)
	if err != nil {
		return loop
	}
	declared = valueType(declared)
	converted := *loop
	at := fmt.Sprintf("_%d_%d", typed.Span().Start.Line, typed.Span().Start.Column)
	if literal, ok := loop.Iterable.(*ast.ArrayLiteral); ok && typechecker.OpenLiteral(literal) && (declared.kind == kindLong || declared.kind == kindWide || declared.floating()) {
		// Numbers without a suffix take the type, as in `xs: Array T := [...]`.
		name := ast.ID("$loop_elements" + at)
		annotation := ast.NewGenericTypeExpression(ast.Ty("Array"), []ast.TypeExpression{typed.TypeAnnotation})
		declaration := ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.NewTypedPattern(name, annotation), literal)
		ast.SetSpan(declaration, literal.Span())
		converted.Iterable = ast.NewBlockExpression([]ast.Statement{declaration, name})
		ast.SetSpan(converted.Iterable, literal.Span())
	} else {
		element, known := g.loopElement(loop.Iterable)
		if !known || valueType(element).same(declared) || !g.assignable(valueType(element), declared) {
			return loop
		}
		name := ast.ID("$loop_element" + at)
		declaration := ast.NewAssignmentExpression(ast.AssignmentDeclare, typed, name)
		ast.SetSpan(declaration, typed.Span())
		body := *loop.Body
		body.Body = append([]ast.Statement{declaration}, loop.Body.Body...)
		converted.Pattern, converted.Body = name, &body
	}
	if g.convertedLoops == nil {
		g.convertedLoops, g.convertedFrom = map[*ast.ForLoop]*ast.ForLoop{}, map[*ast.ForLoop]bool{}
	}
	g.convertedFrom[&converted] = true
	g.convertedLoops[loop] = &converted
	return &converted
}

// loopElement is the type of the elements that a loop over iterable takes.
func (g *gen) loopElement(iterable ast.Expression) (valType, bool) {
	if element, known := g.forProbeElement(iterable); known {
		return element, true
	}
	typ, err := g.inferType(iterable)
	if err != nil {
		return valType{}, false
	}
	if element, iterator := g.iteratorValueElement(typ); iterator {
		return element, true
	}
	produced, err := g.inferType(ast.NewFunctionCall(constructMember(iterable, "Iterable", "iterator"), nil, nil, false))
	if err != nil {
		return valType{}, false
	}
	return g.iteratorValueElement(produced)
}
