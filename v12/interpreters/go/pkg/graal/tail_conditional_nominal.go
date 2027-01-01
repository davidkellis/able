package graal

import "able/interpreter-go/pkg/ast"

// Preserve the original scan, join and coercion plans. Only emission of the
// already resolved tail consumer moves before the conditional's merge.
func (g *gen) emitConditionalNominalTail(block *ast.BlockExpression) (bool, error) {
	if len(block.Body) != 2 || g.fn.fn.ReturnType == nil || g.fn.ret.kind == kindVoid || g.fn.ret.kind == kindFuture {
		return false, nil
	}
	declaration, ok := block.Body[0].(*ast.AssignmentExpression)
	if !ok || declaration.Operator != ast.AssignmentDeclare {
		return false, nil
	}
	typed, ok := declaration.Left.(*ast.TypedPattern)
	if !ok || typed.TypeAnnotation == nil {
		return false, nil
	}
	id, ok := typed.Pattern.(*ast.Identifier)
	if !ok {
		return false, nil
	}
	choice, ok := declaration.Right.(*ast.IfExpression)
	if !ok || choice.ElseBody == nil {
		return false, nil
	}
	if containsPlaceholder(choice) {
		return false, nil
	}
	call, ok := block.Body[1].(*ast.FunctionCall)
	if !ok || len(call.Arguments) != 1 {
		return false, nil
	}
	argument, ok := call.Arguments[0].(*ast.Identifier)
	if !ok || argument.Name != id.Name {
		return false, nil
	}
	name, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return false, nil
	}
	if _, local := g.lookupBinding(name.Name); local {
		return false, nil
	}
	bound, ok := g.lookupBinding(id.Name)
	if !ok || (bound.typ.kind != kindStruct && bound.typ.kind != kindInterface && bound.typ.kind != kindUnion) {
		return false, nil
	}
	if bound.slot < g.paramSlots || g.generics[name.Name] != nil {
		return false, nil
	}
	if _, cell := g.cellSlot(bound.slot); cell {
		return false, nil
	}
	sig := g.fns[name.Name]
	if sig == nil || sig.generic || len(sig.overloads) > 1 || len(sig.params) != 1 || len(sig.captureNames) != 0 || !sig.params[0].same(bound.typ) || !sig.ret.same(g.fn.ret) {
		return false, nil
	}
	uses := 0
	ast.Walk(block, func(node ast.Node) bool {
		if used, ok := node.(*ast.Identifier); ok && used.Name == id.Name {
			uses++
		}
		return true
	})
	if uses != 2 {
		return false, nil
	}
	previous, hinted := g.hint, g.hinted
	outerSite := g.a.sourceSite
	g.hint, g.hinted = bound.typ, true
	defer func() { g.hint, g.hinted = previous, hinted }()
	if _, err := g.inferType(choice); err != nil {
		return false, nil
	}
	defer g.source(declaration)()
	declarationSite := g.a.sourceSite
	defer g.source(choice)()
	return g.emitIfContinuation(choice, true, func(value valType) (bool, error) {
		initHint, initHinted := g.hint, g.hinted
		initSite := g.a.sourceSite
		g.hint, g.hinted = previous, hinted
		g.a.setSource(declarationSite)
		defer func() {
			g.hint, g.hinted = initHint, initHinted
			g.a.setSource(initSite)
		}()
		value, err := g.fitUnion(value, bound.typ)
		if err != nil {
			return false, err
		}
		if err := g.coerce(value, bound.typ, declaration.Right); err != nil {
			return false, err
		}
		g.store(bound.slot, bound.typ)
		g.a.setSource(outerSite)
		result, err := g.emitExpected(call, g.fn.ret)
		if err != nil {
			return false, err
		}
		return true, g.adaptReturn(result, call)
	})
}
