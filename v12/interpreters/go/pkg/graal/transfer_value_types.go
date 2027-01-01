package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// transferredValues are the values that a loop or breakpoint may give: their
// types, the expressions that produce them (nil if none here does), and the
// empty literals that the others may type.
type transferredValues struct {
	types   []valType
	results []ast.Expression
	open    []ast.Expression
}

func (v *transferredValues) add(typ valType, result ast.Expression) {
	v.types, v.results = append(v.types, typ), append(v.results, result)
}

// transferValueTypes returns the values that breaks carry out of body.
func (g *gen) transferValueTypes(body *ast.BlockExpression, label string) (transferredValues, error) {
	g.noteBreakContext(body, label)
	var values transferredValues
	var failure error
	g.walkFlowSyntax(body, func(node ast.Node) bool {
		if failure != nil {
			return false
		}
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		case *ast.LoopExpression, *ast.WhileLoop, *ast.ForLoop:
			return label != ""
		case *ast.BreakpointExpression:
			return n.Label == nil || n.Label.Name != label
		case *ast.BreakStatement:
			if label == "" && n.Label != nil || label != "" && (n.Label == nil || n.Label.Name != label) {
				return false
			}
			if n.Value == nil {
				values.add(nilType(), nil)
				return false
			}
			typ, ok := g.breakTypes[n]
			if result := resultExpression(n.Value); !ok && g.untypedEmptyLiteral(result) {
				if g.hinted {
					if failure = g.adoptSiblingType(result, siblingTypes{g.hint}); failure != nil {
						return false
					}
				}
				values.open = append(values.open, result)
				return false
			}
			if !ok {
				leave := g.inBreakContext(n)
				typ, failure = g.inferType(n.Value)
				leave()
			}
			values.add(typ, resultExpression(n.Value))
			return false
		}
		return true
	})
	return values, failure
}

// noteBreakContext gives the values that breaks leave body with the type that
// is expected of the loop or breakpoint.
func (g *gen) noteBreakContext(body *ast.BlockExpression, label string) {
	if !g.hinted || g.hint.kind == kindVoid {
		return
	}
	want := g.hint
	g.walkFlowSyntax(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		case *ast.LoopExpression, *ast.WhileLoop, *ast.ForLoop:
			return label != ""
		case *ast.BreakpointExpression:
			return n.Label == nil || n.Label.Name != label
		case *ast.BreakStatement:
			ours := n.Label == nil && label == "" || n.Label != nil && n.Label.Name == label
			if ours {
				g.openBreakContext(n, want)
			}
			return false
		}
		return true
	})
}

// noteNonlocalBreakContext does the same for a break in a nested function.
func (g *gen) noteNonlocalBreakContext(stmt *ast.BreakStatement) {
	if target, ok := g.lookupBinding(stmt.Target.Name); ok && target.typ.elem != nil && target.typ.elem.kind != 0 {
		g.openBreakContext(stmt, *target.typ.elem)
	}
}

func (g *gen) openBreakContext(stmt *ast.BreakStatement, want valType) {
	if stmt.Value == nil {
		return
	}
	if typechecker.UntypedNumericExpression(stmt.Value) {
		number, ok := contextualNumericLiteralType(want)
		if !ok || !g.openLiteralFits(stmt.Value, number) {
			return
		}
		want = number
	}
	if g.breakContexts == nil {
		g.breakContexts = map[*ast.BreakStatement]valType{}
	}
	g.breakContexts[stmt] = want
}

func (g *gen) inBreakContext(stmt *ast.BreakStatement) func() {
	want, ok := g.breakContexts[stmt]
	if !ok {
		return func() {}
	}
	hint, hinted := g.hint, g.hinted
	g.hint, g.hinted = want, true
	return func() { g.hint, g.hinted = hint, hinted }
}

// joinTransferred gives the literals among the values the type of their siblings and joins
// the types.
func (g *gen) joinTransferred(values transferredValues) (valType, error) {
	g.adoptLiteralSiblings(values.results, values.types)
	types := values.types
	siblings := siblingTypes(types)
	for _, literal := range values.open {
		if err := g.adoptSiblingType(literal, siblings); err != nil {
			return valType{}, err
		}
		typ, err := g.inferType(literal)
		if err != nil {
			return valType{}, err
		}
		types = append(types, typ)
	}
	if len(types) == 0 {
		return valType{kind: kindNever}, nil
	}
	return g.joinFlowTypes(types)
}
