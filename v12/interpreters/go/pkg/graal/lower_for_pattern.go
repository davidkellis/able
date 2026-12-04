package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanForBody(loop *ast.ForLoop, state forState, elem valType) error {
	name, named, err := forPatternName(loop.Pattern)
	if err != nil {
		state.pattern, named = loop.Pattern, true
	}
	state.name, state.named = name, named
	if named {
		state.elem = g.allocSlot(elem)
		if state.pattern != nil {
			if err := g.scanPattern(state.pattern, elem); err != nil {
				return err
			}
		} else {
			g.bindings[name] = state.elem
		}
	}
	saved := g.overlay
	defer func() { g.overlay = saved }()
	if state.pattern != nil {
		g.overlay, err = g.overlayOf(state.pattern)
		if err != nil {
			return err
		}
	} else if named {
		g.overlay = g.withOverlay(name, state.elem)
	}
	if err := g.scanStmts(loop.Body.Body); err != nil {
		return err
	}
	types := append([]valType{unitType()}, g.sequenceBreakTypes(loop.Body)...)
	result, err := g.unifyTypes(types, loop)
	if err != nil {
		return err
	}
	state.result = g.allocSlot(result)
	g.forLoops[loop] = state
	return nil
}

func (g *gen) sequenceBreakTypes(body *ast.BlockExpression) []valType {
	var types []valType
	g.walkFlowSyntax(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral,
			*ast.ForLoop, *ast.WhileLoop, *ast.LoopExpression:
			return false
		case *ast.BreakStatement:
			if n.Label == nil {
				if n.Value == nil {
					types = append(types, nilType())
				} else if typ, ok := g.breakTypes[n]; ok {
					types = append(types, typ)
				}
			}
			return false
		}
		return true
	})
	return types
}

func (g *gen) patternErrorType() valType {
	return valType{kind: kindStruct, class: g.structs["PatternMismatchError"].className}
}

func (g *gen) renewLocalCell(bound binding) {
	if cell, ok := g.cellSlot(bound.slot); ok {
		g.pushCell(bound.typ)
		g.a.astore(cell, cellClass(bound.typ))
	}
}

func (g *gen) storeForElement(state forState, elem valType) {
	if state.named {
		if state.pattern == nil {
			g.renewLocalCell(state.elem)
		}
		g.store(state.elem.slot, elem)
	} else {
		g.discard(elem)
	}
}

func (g *gen) beginForLoop(state forState, cont, end string) {
	g.loopStack = append(g.loopStack, loopTarget{cont: cont, brk: end, valued: true, result: state.result, depth: len(g.ensureStack), prefix: state.prefix})
}

func (g *gen) emitForPattern(state forState) error {
	g.renewPatternCells(state.pattern)
	failed, matched := g.fresh("for_mismatch"), g.fresh("for_matched")
	if err := g.emitPattern(state.pattern, state.elem, failed); err != nil {
		return err
	}
	g.a.gotoLabel(matched)
	g.a.setStack(state.prefix)
	g.a.label(failed)
	// An element the loop pattern rejects raises MatchError (spec 6.10); a
	// checked loop pattern is irrefutable, so only dynamic code reaches this.
	if err := g.emitForPatternMismatchOf(state.pattern, state.elem); err != nil {
		return err
	}
	g.a.setStack(state.prefix)
	g.a.label(matched)
	return nil
}

func (g *gen) emitForPatternMismatch(pattern ast.Pattern, element ast.Expression) error {
	id, _ := element.(*ast.Identifier)
	if id == nil {
		return g.fail(element, "for pattern mismatch requires its element binding")
	}
	subject, ok := g.lookupBinding(id.Name)
	if !ok {
		return g.fail(element, "for pattern mismatch element is not bound")
	}
	return g.emitForPatternMismatchOf(pattern, subject)
}

// The message matches a failed declaration of the same pattern.
func (g *gen) emitForPatternMismatchOf(pattern ast.Pattern, subject binding) error {
	if typed, ok := pattern.(*ast.TypedPattern); ok {
		if converted, ok := g.typedConversions[typed]; ok {
			return g.emitTypedMatchError(patternTypeLabel(converted.typ), subject)
		}
	}
	return g.emitPatternMatchError(ast.PatternShape(pattern), subject)
}

func (g *gen) renewPatternCells(pattern ast.Pattern) {
	ast.Walk(pattern, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok {
			if bound, ok := g.patBind[id]; ok {
				g.renewLocalCell(bound)
			}
		}
		return true
	})
}
