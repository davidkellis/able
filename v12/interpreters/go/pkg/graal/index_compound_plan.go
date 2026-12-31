package graal

import "able/interpreter-go/pkg/ast"

// The lexical resolver stages the address once. Type specialization decides
// whether that read has the native array representation or an Index outcome.
var indexCompoundReads map[*ast.BlockExpression]int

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
	planned, err := g.planIndexCompound(block)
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

func (g *gen) planIndexCompound(block *ast.BlockExpression) (*ast.BlockExpression, error) {
	if planned := g.indexCompoundPlans[block]; planned != nil {
		return planned, nil
	}
	readIndex, indexed := indexCompoundReads[block]
	if !indexed {
		return block, nil
	}
	object := block.Body[readIndex-2].(*ast.AssignmentExpression)
	prefix := append([]ast.Statement(nil), block.Body[:readIndex-1]...)
	key := block.Body[readIndex-1].(*ast.AssignmentExpression)
	read := block.Body[readIndex].(*ast.AssignmentExpression)
	if readIndex == 3 {
		// The operator supplies callable context before staging its RHS. No
		// receiver/key expression is evaluated by this declaration-time probe.
		getterProbe := ast.NewIndexExpression(object.Right, key.Right)
		if _, payload, protocol, err := g.indexCompoundShape(getterProbe); err == nil && protocol {
			rhs := prefix[0].(*ast.AssignmentExpression)
			operation := *block.Body[readIndex+1].(*ast.AssignmentExpression).Right.(*ast.BinaryExpression)
			name := g.fresh("$index_operator_type")
			saved := g.overlay
			g.overlay = g.withOverlay(name, binding{typ: payload})
			operation.Left, operation.Right = ast.ID(name), rhs.Right
			candidate, _, _, err := g.protocolBinary(&operation)
			g.overlay = saved
			if err == nil && candidate != nil {
				staged, err := g.typedIndexTemporary(rhs, candidate.params[1])
				if err != nil {
					return nil, err
				}
				prefix[0] = staged
			}
		}
	}
	if err := g.scanStmts(prefix); err != nil {
		return nil, err
	}
	probe := *read.Right.(*ast.IndexExpression)
	probe.Index = key.Right
	keyType, _, protocol, err := g.indexCompoundShape(&probe)
	if err != nil {
		return nil, err
	}
	if !protocol {
		return block, nil
	}
	stagedKey, err := g.typedIndexTemporary(key, keyType)
	if err != nil {
		return nil, err
	}
	computed := *block.Body[readIndex+1].(*ast.AssignmentExpression)
	operation := *computed.Right.(*ast.BinaryExpression)
	current := ast.ID(g.fresh("$index_current"))
	operation.Left = current
	computed.Right = &operation
	failure := ast.ID(g.fresh("$index_failure"))
	errorType, _ := resolvedTypeExpression(errorType())
	failed := ast.NewMatchClause(ast.NewTypedPattern(failure, errorType), failure, nil)
	// The remaining binding is Value, after excluding the Error alternative.
	// Returning the write retains setter errors and the computed success value.
	written := ast.NewBlockExpression([]ast.Statement{&computed, block.Body[readIndex+2]})
	success := ast.NewMatchClause(current, written, nil)
	matched := ast.NewMatchExpression(read.Left.(ast.Expression), []*ast.MatchClause{failed, success})
	body := append(prefix, stagedKey, read, matched)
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
