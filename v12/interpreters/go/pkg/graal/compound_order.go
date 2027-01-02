package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// The order of `x OP= e` is that of `x = x OP e` (spec 5.3.1): the parts of the
// target, the old value, e, the operator, the store. Where nobody can tell the
// difference e comes first, which leaves the old value on top for the operator.

// writtenByOperand reports whether evaluating e can change the local name: e
// assigns it, or a closure of the same function does, which e could call.
func (r *bindingResolver) writtenByOperand(name string, e ast.Expression) bool {
	if r.closureWrites == nil {
		r.closureWrites = map[string]bool{}
		if r.root != nil {
			noteWrites(r.root, false, r.closureWrites)
		}
	}
	if r.closureWrites[name] {
		return true
	}
	direct := map[string]bool{}
	noteWrites(e, true, direct)
	return direct[name]
}

// enterRoot starts a function that is not part of another one.
func (r *bindingResolver) enterRoot(body *ast.BlockExpression) func() {
	if r.root != nil {
		return func() {}
	}
	r.root, r.closureWrites = body, nil
	return func() { r.root, r.closureWrites = nil, nil }
}

// noteWrites collects the names assigned below root; unless all is set, only
// those assigned in a part that runs apart from its surroundings.
func noteWrites(root ast.Node, all bool, names map[string]bool) {
	ast.Walk(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
			if !all && node != root {
				noteWrites(node, true, names)
				return false
			}
		case *ast.AssignmentExpression:
			if all || n.Right != nil && ast.ContainsPlaceholder(n.Right) {
				for _, id := range ast.PatternNames(n.Left) {
					names[lexicalSourceName(id.Name)] = true
				}
			}
		}
		return true
	})
}

// operandFirst reports whether the operand e of a compound assignment may be
// evaluated before the parts of its target and the read of the old value: all
// of them only read and calculate with primitives, and no more than one of e
// and the rest can fail.
func (g *gen) operandFirst(e ast.Expression, target []ast.Expression, readFails bool) bool {
	for _, part := range target {
		if pureOperand(part) || typechecker.UntypedNumericExpression(part) {
			continue
		}
		if !g.onlyReads(part, false) {
			return false
		}
		readFails = true
	}
	return g.onlyReads(e, readFails)
}

func (g *gen) onlyReads(e ast.Expression, mustSucceed bool) bool {
	primitive := func(e ast.Expression) bool {
		typ, err := g.inferUnhinted(e)
		return err == nil && (typ.numeric() || typ.kind == kindBool || typ.kind == kindString)
	}
	switch n := e.(type) {
	case *ast.Identifier, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.StringLiteral, *ast.BooleanLiteral, *ast.CharLiteral, *ast.NilLiteral:
		return true
	case *ast.MemberAccessExpression:
		if !g.onlyReads(n.Object, mustSucceed) {
			return false
		}
		owner, err := g.inferUnhinted(n.Object)
		if err != nil || owner.kind != kindStruct {
			return false
		}
		layout := g.layoutByClass(owner.class)
		if layout == nil {
			return false
		}
		_, err = g.memberValueField(owner, layout, n.Member)
		return err == nil
	case *ast.UnaryExpression:
		return primitive(n.Operand) && g.onlyReads(n.Operand, mustSucceed) && (!mustSucceed || g.floatingValue(n.Operand))
	case *ast.BinaryExpression:
		switch n.Operator {
		case "|>", "|>>":
			return false
		}
		return primitive(n.Left) && primitive(n.Right) && g.onlyReads(n.Left, mustSucceed) && g.onlyReads(n.Right, mustSucceed) &&
			(!mustSucceed || g.floatingValue(n.Left) || g.floatingValue(n.Right))
	case *ast.TypeCastExpression:
		return !mustSucceed && primitive(n.Expression) && primitive(n) && g.onlyReads(n.Expression, false)
	case *ast.UnwrapExpression:
		return !mustSucceed && g.onlyReads(n.Expression, false)
	case *ast.IndexExpression:
		if mustSucceed {
			return false
		}
		owner, err := g.inferUnhinted(n.Object)
		return err == nil && owner.kind == kindArray && primitive(n.Index) && g.onlyReads(n.Object, false) && g.onlyReads(n.Index, false)
	}
	return false
}

func (g *gen) floatingValue(e ast.Expression) bool {
	typ, err := g.inferUnhinted(e)
	return err == nil && typ.floating()
}

// orderedCompound puts the operand of a field or package variable first where
// that makes no difference.
func (g *gen) orderedCompound(block *ast.BlockExpression) *ast.BlockExpression {
	at, known := compoundOperandAt[block]
	if !known {
		return block
	}
	if planned := g.indexCompoundPlans[block]; planned != nil {
		return planned
	}
	planned := block
	if g.operandFirst(block.Body[at].(*ast.AssignmentExpression).Right, compoundTarget(block.Body[:at-1]), false) {
		planned = operandAheadOf(block, at)
	}
	g.indexCompoundPlans[block] = planned
	return planned
}

func compoundTarget(staged []ast.Statement) []ast.Expression {
	parts := make([]ast.Expression, 0, len(staged))
	for _, stmt := range staged {
		parts = append(parts, stmt.(*ast.AssignmentExpression).Right)
	}
	return parts
}

// operandAheadOf is block with its operand, the statement at, in front.
func operandAheadOf(block *ast.BlockExpression, at int) *ast.BlockExpression {
	body := append([]ast.Statement{block.Body[at]}, block.Body[:at]...)
	ordered := ast.NewBlockExpression(append(body, block.Body[at+1:]...))
	ast.SetSpan(ordered, block.Span())
	return ordered
}
