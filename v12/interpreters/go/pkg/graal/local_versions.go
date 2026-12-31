package graal

import "able/interpreter-go/pkg/ast"

// A normal JVM frame can keep successive uncaptured local values in distinct
// typed slots. Shared cells and control-flow joins retain their existing path.
type localVersionState struct {
	pending  map[string]bool // declared from an untyped numeric literal, not yet assigned
	eligible map[string]bool
	writes   map[*ast.AssignmentExpression]binding
	initial  map[string]binding
	returns  map[ast.Node]map[string]binding // returns and `!` operands
}

func (g *gen) initLocalVersions(fn *ast.FunctionDefinition) {
	if g.localVersions == nil || fn == nil || fn.Body == nil {
		return
	}
	state := &localVersionState{pending: map[string]bool{}, eligible: map[string]bool{}, writes: map[*ast.AssignmentExpression]binding{}, initial: map[string]binding{}}
	g.localVersions = state
	root := map[*ast.AssignmentExpression]bool{}
	linearLocalAssignments(fn.Body, root, state.eligible)
	blocked := map[string]bool{}
	for _, name := range placeholderFrees(fn.Body, mayRootPlaceholder) {
		blocked[name] = true
	}
	g.walkFactSyntax(fn.Body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral, *ast.SpawnExpression:
			ast.Walk(node, func(child ast.Node) bool {
				if id, ok := child.(*ast.Identifier); ok {
					blocked[id.Name] = true
				}
				return true
			})
			return false
		case *ast.AssignmentExpression:
			if !root[n] || n.Operator != ast.AssignmentDeclare && n.Operator != ast.AssignmentAssign {
				for _, id := range globalPatternNames(n.Left) {
					blocked[id.Name] = true
				}
			}
		}
		return true
	})
	for name := range blocked {
		delete(state.eligible, name)
	}
}

func (g *gen) noteVersionDeclaration(name string, value binding, init ast.Expression) {
	if state := g.localVersions; state != nil && state.eligible[name] {
		state.initial[name] = value
		if untypedNumericLiteral(init) {
			state.pending[name] = true
		}
	}
}

// dynamicCode is set while compiling runtime-defined source, where an
// assignment may retype an unannotated binding. Static code keeps a binding's
// declared type (spec 5.1.3): a write converts to it, and only the first
// numeric write to a binding declared from an untyped literal fixes a new one.
var dynamicCode bool

func compilingDynamicCode() func() {
	previous := dynamicCode
	dynamicCode = true
	return func() { dynamicCode = previous }
}

func untypedNumericLiteral(expr ast.Expression) bool {
	if block, ok := expr.(*ast.BlockExpression); ok && len(block.Body) != 0 {
		tail, _ := block.Body[len(block.Body)-1].(ast.Expression)
		return untypedNumericLiteral(tail)
	}
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		expr = unary.Operand
	}
	switch lit := expr.(type) {
	case *ast.IntegerLiteral:
		return lit.IntegerType == nil
	case *ast.FloatLiteral:
		return lit.FloatType == nil
	}
	return false
}

func (g *gen) scanLocalVersionWrite(expr *ast.AssignmentExpression) error {
	id, plain := expr.Left.(*ast.Identifier)
	state := g.localVersions
	if plain && expr.Operator == ast.AssignmentAssign {
		switch expr.Right.(type) {
		case *ast.Identifier, *ast.MemberAccessExpression:
			// The binding's function type selects an overload.
			saved, hinted := g.hint, g.hinted
			defer func() { g.hint, g.hinted = saved, hinted }()
			if target, bound := g.bindings[id.Name]; bound {
				g.hint, g.hinted = target.typ, true
				if _, callable := g.callableHint(); !callable {
					g.hint, g.hinted = saved, hinted
				}
			}
		}
	}
	if plain && expr.Operator == ast.AssignmentAssign {
		if target, bound := g.bindings[id.Name]; bound && g.literalTakes(expr.Right, target.typ) {
			saved, hinted := g.hint, g.hinted
			defer func() { g.hint, g.hinted = saved, hinted }()
			g.hint, g.hinted = target.typ, true
		}
	}
	if !plain || state == nil || !state.eligible[id.Name] || expr.Operator != ast.AssignmentAssign {
		return g.scanExpr(expr.Right)
	}
	if _, local := state.initial[id.Name]; !local {
		return g.scanExpr(expr.Right) // Parameters and globals have no local declaration.
	}
	previous := g.bindings[id.Name]
	if previous.typ.kind == kindFunc || previous.typ.kind == kindPolyFunc {
		return g.scanExpr(expr.Right) // Reassignment must preserve callable schemes.
	}
	saved, hinted := g.hint, g.hinted
	if storageNumeric(previous.typ) && localIntegerLiteralTail(expr.Right) {
		g.hint, g.hinted = previous.typ, true
	}
	typ, inferErr := g.inferStoredValue(expr.Right)
	g.hint, g.hinted = saved, hinted
	if typ.kind == kindFuture && previous.typ.kind != kindFuture && !g.assignable(typ, previous.typ) {
		typ = typ.futureResult() // A binding of another type takes the task's value (§12.3.1).
	}
	if err := g.scanExpr(expr.Right); err != nil {
		return err
	}
	numericChange := storageNumeric(typ) && storageNumeric(previous.typ) && !untypedInteger(expr.Right)
	unitChange := g.inferredUnitDiscard(typ, previous.typ)
	// A nested RHS can replace this binding. Publish the outer result after
	// those writes even if its type matches the binding before the RHS.
	rhsChanged := g.bindings[id.Name].slot != previous.slot
	if !dynamicCode {
		pending := state.pending[id.Name]
		delete(state.pending, id.Name)
		if rhsChanged && inferErr == nil && typ.kind != kindNever {
			// The outer value converts to the type of the binding the RHS fixed.
			next := g.allocSlot(g.bindings[id.Name].typ)
			state.writes[expr] = next
			g.bindings[id.Name] = next
			return nil
		}
		numericChange = numericChange && pending && !typ.same(previous.typ)
	}
	if inferErr == nil && typ.kind != kindNever && (rhsChanged || unitChange || !typ.same(previous.typ) && (!g.keepsBindingType(typ, previous.typ) || numericChange)) {
		next := g.allocSlot(typ)
		state.writes[expr] = next
		g.bindings[id.Name] = next
	}
	return nil
}

func (g *gen) resetLocalVersions() {
	if state := g.localVersions; state != nil {
		for write := range state.writes {
			name := write.Left.(*ast.Identifier).Name
			g.bindings[name] = state.initial[name]
		}
	}
}

func (g *gen) assignmentBinding(expr *ast.AssignmentExpression, name string) (binding, bool) {
	if state := g.localVersions; state != nil {
		if value, planned := state.writes[expr]; planned {
			return value, true
		}
	}
	return g.lookupBinding(name)
}

func (g *gen) commitLocalVersion(expr *ast.AssignmentExpression, name string, value binding) {
	if state := g.localVersions; state != nil {
		if _, planned := state.writes[expr]; planned {
			g.bindings[name] = value
		}
	}
}
