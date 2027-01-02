package graal

import "able/interpreter-go/pkg/ast"

// The lexical resolver stages the address once. Type specialization decides
// whether that read has the native array representation or an Index outcome.
var indexCompoundReads map[*ast.BlockExpression]bool

type indexState struct {
	indexRHS           map[*ast.IndexExpression]binding
	indexStoredRHS     map[*ast.IndexExpression]binding
	indexCompoundPlans map[*ast.BlockExpression]*ast.BlockExpression
	indexFailures      map[ast.Statement]bool // clauses that give a failed read
	propagatingIndex   *ast.IndexExpression
	unwrappingIndex    bool // `!!`: its bounds Error is raised, not returned
}

func (g *gen) initIndexState() {
	g.indexRHS = map[*ast.IndexExpression]binding{}
	g.indexStoredRHS = map[*ast.IndexExpression]binding{}
	g.indexCompoundPlans = map[*ast.BlockExpression]*ast.BlockExpression{}
	g.indexFailures = map[ast.Statement]bool{}
}

func (g *gen) plannedIndexBlock(block *ast.BlockExpression) *ast.BlockExpression {
	if planned := g.indexCompoundPlans[block]; planned != nil {
		return planned
	}
	return block
}

func (g *gen) scanPlannedBlock(block *ast.BlockExpression) error {
	if plan := g.openIndexCompound(block); plan != nil {
		return g.scanOpenIndexCompound(plan)
	}
	planned, err := g.planIndexCompound(g.orderedCompound(block))
	if err != nil {
		return err
	}
	return g.scanStmts(planned.Body)
}

func (g *gen) emitPlannedBlock(block *ast.BlockExpression) (bool, error) {
	if plan := g.openIndexCompound(block); plan != nil {
		value, err := g.emitOpenIndexCompound(plan)
		if err == nil && value.kind != kindNever {
			err = g.finishOpenWrite()
		}
		return value.kind == kindNever, err
	}
	return g.emitStmtList(g.plannedIndexBlock(block).Body)
}

// indexCompoundParts are the steps of `object[key] OP= operand`; the operand of
// a literal stays in the operation and is nil.
type indexCompoundParts struct {
	object, key, read, operand, operation, write *ast.AssignmentExpression
}

func indexCompoundPartsOf(block *ast.BlockExpression) indexCompoundParts {
	step := func(i int) *ast.AssignmentExpression { return block.Body[i].(*ast.AssignmentExpression) }
	last := len(block.Body) - 1
	parts := indexCompoundParts{object: step(0), key: step(1), read: step(2), operation: step(last - 1), write: step(last)}
	if last == 5 {
		parts.operand = step(3)
	}
	return parts
}

func (g *gen) planIndexCompound(block *ast.BlockExpression) (*ast.BlockExpression, error) {
	if planned := g.indexCompoundPlans[block]; planned != nil {
		return planned, nil
	}
	if !indexCompoundReads[block] {
		return block, nil
	}
	parts := indexCompoundPartsOf(block)
	operand := parts.operand
	if operand != nil {
		// The operator supplies callable context before staging its operand. No
		// receiver/key expression is evaluated by this declaration-time probe.
		getterProbe := ast.NewIndexExpression(parts.object.Right, parts.key.Right)
		if _, payload, protocol, err := g.indexCompoundShape(getterProbe); err == nil && protocol {
			operation := *parts.operation.Right.(*ast.BinaryExpression)
			name := g.fresh("$index_operator_type")
			saved := g.overlay
			g.overlay = g.withOverlay(name, binding{typ: payload})
			operation.Left, operation.Right = ast.ID(name), operand.Right
			candidate, _, _, err := g.protocolBinary(&operation)
			g.overlay = saved
			if err == nil && candidate != nil {
				operand, err = g.typedIndexTemporary(operand, candidate.params[1])
				if err != nil {
					return nil, err
				}
			}
		}
	}
	prefix := []ast.Statement{parts.object}
	first := operand != nil && g.operandFirst(operand.Right, []ast.Expression{parts.object.Right, parts.key.Right}, true)
	if first {
		prefix = []ast.Statement{operand, parts.object}
	}
	if err := g.scanStmts(prefix); err != nil {
		return nil, err
	}
	probe := *parts.read.Right.(*ast.IndexExpression)
	probe.Index = parts.key.Right
	keyType, _, protocol, err := g.indexCompoundShape(&probe)
	if err != nil {
		return nil, err
	}
	if !protocol {
		return block, nil
	}
	stagedKey, err := g.typedIndexTemporary(parts.key, keyType)
	if err != nil {
		return nil, err
	}
	computed := *parts.operation
	operation := *computed.Right.(*ast.BinaryExpression)
	current := ast.ID(g.fresh("$index_current"))
	operation.Left = current
	computed.Right = &operation
	failure := ast.ID(g.fresh("$index_failure"))
	errorType, _ := resolvedTypeExpression(errorType())
	failed := ast.NewMatchClause(ast.NewTypedPattern(failure, errorType), failure, nil)
	// The remaining binding is Value, after excluding the Error alternative.
	// Returning the write retains setter errors and the computed success value.
	// A failed read leaves the operand out as well, as `x[i]!! OP e` does.
	steps := []ast.Statement{&computed, parts.write}
	if operand != nil && !first {
		steps = append([]ast.Statement{operand}, steps...)
	}
	written := ast.NewBlockExpression(steps)
	success := ast.NewMatchClause(current, written, nil)
	matched := ast.NewMatchExpression(parts.read.Left.(ast.Expression), []*ast.MatchClause{failed, success})
	body := append(prefix, stagedKey, parts.read, matched)
	planned := ast.NewBlockExpression(body)
	ast.SetSpan(planned, block.Span())
	for _, node := range []ast.Node{stagedKey, &computed, &operation, failed, written, success, matched} {
		ast.SetSpan(node, block.Span())
		sourceOrigins[node] = sourceFile(block, g.file)
	}
	g.indexCompoundPlans[block] = planned
	g.indexFailures[failure] = true
	return planned, nil
}

func (g *gen) typedIndexTemporary(declaration *ast.AssignmentExpression, typ valType) (*ast.AssignmentExpression, error) {
	annotation, ok := resolvedTypeExpression(typ)
	if !ok {
		annotation, ok = typeExprOf(typ)
	}
	if !ok {
		return nil, g.fail(declaration, "indexed update type cannot be represented")
	}
	staged := *declaration
	staged.Left = ast.NewTypedPattern(declaration.Left.(ast.Pattern), annotation)
	return &staged, nil
}
