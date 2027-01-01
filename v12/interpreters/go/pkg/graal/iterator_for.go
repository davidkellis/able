package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) iteratorValueElement(typ valType) (valType, bool) {
	if elem, ok := iteratorElement(typ); ok {
		return elem, true
	}
	if layout := implementationLayout(typ, g.structs); layout != nil {
		for _, method := range layout.methodImpls {
			if base := iteratorBaseLayout(method.iface, map[*ifaceLayout]bool{}); base != nil && dictionaryAllows(typ, method.iface) {
				return base.args[0], true
			}
		}
	}
	return valType{}, false
}

func (g *gen) iteratorEndType(typ valType) (valType, error) {
	if family := generatorFamilyFor(typ); family != nil {
		return family.end, nil
	}
	owner := iteratorInterfaceLayout(typ)
	if owner == nil {
		if layout := implementationLayout(typ, g.structs); layout != nil {
			for _, method := range layout.methodImpls {
				if base := iteratorBaseLayout(method.iface, map[*ifaceLayout]bool{}); base != nil && dictionaryAllows(typ, method.iface) {
					owner = base
					break
				}
			}
		}
	}
	structs, ifaces, leave := enterInterfaceTypes(owner, g.structs, g.ifaces)
	defer leave()
	return resolveTypeEnv(ast.Ty("IteratorEnd"), structs, ifaces, nil)
}

// Express protocol iteration using the same loops, patterns and cleanup as
// ordinary source. The iterator expression and next result each evaluate once.
func (g *gen) scanProtocolFor(loop *ast.ForLoop, typ valType) error {
	if fused, err := g.scanFusedGeneratorFor(loop); fused || err != nil {
		return err
	}
	source := loop.Iterable
	if g.openFieldReceiver(typ) {
		return g.scanOpenFor(loop)
	}
	if _, iterator := g.iteratorValueElement(typ); !iterator {
		call := ast.NewFunctionCall(constructMember(source, "Iterable", "iterator"), nil, nil, false)
		produced, err := g.inferHandleType(call)
		if err != nil && g.inDynamicRealm() {
			return g.scanOpenFor(loop) // unchecked code fails when the loop runs
		}
		if err != nil {
			return g.fail(loop.Iterable, "for requires an Iterator or Iterable: %v", err)
		}
		if g.openFieldReceiver(produced) {
			return g.scanOpenFor(loop)
		}
		if _, iterator := g.iteratorValueElement(produced); !iterator {
			return g.fail(loop.Iterable, "iterator() must return an Iterator")
		}
		source = call
		typ = produced
	}
	name := g.loopIteratorName()
	g.forLoops[loop] = forState{}
	iterator := ast.ID(name)
	step := ast.ID(name + "_step")
	endType, err := g.iteratorEndType(typ)
	if err != nil {
		return err
	}
	annotation, ok := resolvedTypeExpression(endType)
	if !ok {
		return g.fail(loop, "iterator end type is not available")
	}
	end := ast.NewTypedPattern(ast.NewWildcardPattern(), annotation)
	finish := ast.NewBlockExpression([]ast.Statement{ast.NewBreakStatement(nil, ast.ID("void"))})
	clauses := []*ast.MatchClause{
		ast.NewMatchClause(end, finish, nil),
		ast.NewMatchClause(loop.Pattern, loop.Body, nil),
	}
	clauses = g.appendLoopMismatch(clauses, loop, name)
	stepDecl := ast.NewAssignmentExpression(ast.AssignmentDeclare, step, ast.NewFunctionCall(constructMember(iterator, "Iterator", "next"), nil, nil, false))
	stepMatch := ast.NewMatchExpression(step, clauses)
	body := ast.NewLoopExpression(ast.NewBlockExpression([]ast.Statement{stepDecl, stepMatch}))
	protected := ast.NewEnsureExpression(body, ast.NewBlockExpression([]ast.Statement{ast.NewFunctionCall(constructMember(iterator, "Iterator", "close"), nil, nil, false)}))
	block := ast.NewBlockExpression([]ast.Statement{ast.NewAssignmentExpression(ast.AssignmentDeclare, iterator, source), protected})
	ast.SetSpan(block, loop.Span())
	if err := g.scanStmt(block.Body[0]); err != nil {
		return err
	}
	if err := g.keepFutureElements(typ, iterator, stepDecl, stepMatch); err != nil {
		return err
	}
	if err := g.scanStmts(body.Body.Body); err != nil {
		return err
	}
	return g.finishProtocolFor(loop, block, body, protected)
}

// An inference probe rescans a later loop in a fresh frame whose loop count
// restarts while the outer loops' iterators stay bound.
func (g *gen) loopIteratorName() string {
	for index := len(g.forLoops); ; index++ {
		name := fmt.Sprintf("$iterator_for_%d", index)
		if _, taken := g.lookupBinding(name); !taken {
			return name
		}
	}
}

// An element the loop pattern rejects raises MatchError (spec 6.10).
func (g *gen) appendLoopMismatch(clauses []*ast.MatchClause, loop *ast.ForLoop, name string) []*ast.MatchClause {
	if _, _, err := forPatternName(loop.Pattern); err == nil {
		return clauses
	}
	element := ast.ID(name + "_mismatch")
	g.forPatternMismatches[element] = loop.Pattern
	return append(clauses, ast.NewMatchClause(element, ast.NewBlockExpression([]ast.Statement{ast.NewRaiseStatement(element)}), nil))
}

func (g *gen) finishProtocolFor(loop *ast.ForLoop, block *ast.BlockExpression, body *ast.LoopExpression, protected ast.Expression) error {
	types := append([]valType{unitType()}, g.sequenceBreakTypes(loop.Body)...)
	loopResult, err := g.unifyTypes(types, loop)
	if err != nil {
		return err
	}
	// A for loop permits an unvalued break. Preserve its result rules instead
	// of applying the stricter source-level valued-loop requirement.
	g.loops[body] = loopInfo{valued: true, result: g.allocSlot(loopResult)}
	if err := g.scanExpr(protected); err != nil {
		return err
	}
	result, err := g.inferHandleType(block)
	if err != nil {
		return err
	}
	g.forLoops[loop] = forState{protocol: block, result: g.allocSlot(result)}
	return nil
}

// Spec 12.3.2: an element of type `Future T` is a handle wherever the loop
// binds it; only a later use that requires `T` evaluates it. The internal
// step variable and its match must therefore not force the future.
func (g *gen) keepFutureElements(iteratorType valType, iterator *ast.Identifier, stepDecl *ast.AssignmentExpression, stepMatch *ast.MatchExpression) error {
	elem, ok := g.iteratorValueElement(iteratorType)
	if !ok || !carriesFuture(elem) {
		return nil
	}
	stepType, err := g.inferHandleType(ast.NewFunctionCall(constructMember(iterator, "Iterator", "next"), nil, nil, false))
	if err != nil {
		return err
	}
	annotation, ok := resolvedTypeExpression(stepType)
	if !ok {
		return nil
	}
	stepDecl.Left = ast.NewTypedPattern(stepDecl.Left.(*ast.Identifier), annotation)
	g.handleMatches[stepMatch] = true
	return nil
}

func carriesFuture(typ valType) bool {
	for _, alternative := range patternAlternatives(typ) {
		if alternative.kind == kindFuture {
			return true
		}
	}
	return false
}
