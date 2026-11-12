package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

type indexRangeLoop struct {
	update                *openIndexCompound
	step                  ast.Statement
	counter, receiver     binding
	bound                 *binding
	storage, data, length binding
	key32                 binding
	term                  binding
	keyUpper              *int64
}

func (g *gen) scanIndexRangeLoop(loop *ast.WhileLoop) {
	if _, _, _, _, ok := g.indexRangeLoopProof(loop); !ok {
		return
	}
	g.whileIndexRanges[loop] = &indexRangeLoop{
		storage: g.allocSlot(valType{kind: kindInterface, class: indexRangesClass}),
		data:    g.allocSlot(valType{kind: kindInterface, class: "[J"}),
		length:  g.allocSlot(boolType()), key32: g.allocSlot(boolType()), term: g.allocSlot(longType()),
	}
}

func (g *gen) indexRangeLoopProof(loop *ast.WhileLoop) (*openIndexCompound, ast.Statement, binding, *binding, bool) {
	if !g.inDynamicRealm() || loop.Body == nil || len(loop.Body.Body) != 2 {
		return nil, nil, binding{}, nil, false
	}
	block, ok := loop.Body.Body[0].(*ast.BlockExpression)
	if !ok {
		return nil, nil, binding{}, nil, false
	}
	update := g.openIndexCompound(block)
	if update == nil || update.op != "+" {
		return nil, nil, binding{}, nil, false
	}
	counter, bound, writes, ok := g.boundedAdditionLoop(loop)
	if !ok || g.undefinedSlots[counter.slot] != "" || bound != nil && g.undefinedSlots[bound.slot] != "" {
		return nil, nil, binding{}, nil, false
	}
	id, ok := update.target.Object.(*ast.Identifier)
	if !ok || writes[id.Name] != 0 {
		return nil, nil, binding{}, nil, false
	}
	receiver, ok := g.privateIndexRangeLocal(id.Name)
	if !ok || receiver.typ.kind != kindFieldValue {
		return nil, nil, binding{}, nil, false
	}
	if id, variable := update.rhs.(*ast.Identifier); variable {
		value, exists := g.privateIndexRangeLocal(id.Name)
		if !exists || value.slot != counter.slot || !value.typ.same(longType()) {
			return nil, nil, binding{}, nil, false
		}
	} else {
		value := integerLiteralValue(update.rhs)
		if value == nil || !value.IsInt64() || value.Int64() < reductionTermMin || value.Int64() > reductionTermMax || !g.signedIndexLiteral(update.rhs) {
			return nil, nil, binding{}, nil, false
		}
	}
	if !g.pureIndexRangeKey(update.target.Index) || indexRangeKeyUpper(update.target.Index) == nil {
		return nil, nil, binding{}, nil, false
	}
	step := loop.Body.Body[1]
	name, _, _ := linearAssignmentBinary(step)
	if name == nil || !plainIndexRangeStep(step) {
		return nil, nil, binding{}, nil, false
	}
	value, ok := g.lookupBinding(name.Name)
	if !ok || value.slot != counter.slot {
		return nil, nil, binding{}, nil, false
	}
	return update, step, counter, bound, true
}

// Only the ordinary unit write or resolver-created scalar temporaries can be
// part of the step. Arbitrary source blocks may contain calls or extra writes.
func plainIndexRangeStep(step ast.Statement) bool {
	block, ok := step.(*ast.BlockExpression)
	if !ok {
		_, assignment := step.(*ast.AssignmentExpression)
		return assignment
	}
	if len(block.Body) != 3 && len(block.Body) != 4 {
		return false
	}
	for _, statement := range block.Body[:len(block.Body)-1] {
		write, ok := statement.(*ast.AssignmentExpression)
		if !ok || write.Operator != ast.AssignmentDeclare {
			return false
		}
		name, ok := write.Left.(*ast.Identifier)
		if !ok || !strings.HasPrefix(name.Name, "$address") {
			return false
		}
	}
	return true
}

func (g *gen) privateIndexRangeLocal(name string) (binding, bool) {
	value, ok := g.lookupBinding(name)
	if !ok || value.slot < 0 || g.undefinedSlots[value.slot] != "" {
		return binding{}, false
	}
	_, captured := g.cellSlot(value.slot)
	return value, !captured
}

func (g *gen) signedIndexLiteral(expr ast.Expression) bool {
	if untypedInteger(expr) {
		return true
	}
	typ, err := g.inferType(expr)
	return err == nil && typ.kind == kindLong && !typ.unsigned && !typ.character
}

func (g *gen) pureIndexRangeKey(expr ast.Expression) bool {
	if value := integerLiteralValue(expr); value != nil {
		return value.IsInt64() && g.signedIndexLiteral(expr)
	}
	if id, ok := expr.(*ast.Identifier); ok {
		value, found := g.privateIndexRangeLocal(id.Name)
		return found && value.typ.same(longType())
	}
	switch node := expr.(type) {
	case *ast.UnaryExpression:
		return (node.Operator == "-" || node.Operator == ".~") && g.pureIndexRangeKey(node.Operand)
	case *ast.BinaryExpression:
		switch node.Operator {
		case "+", "-", "*", "%", "//", ".&", ".|", ".^", ".<<", ".>>":
			return g.pureIndexRangeKey(node.Left) && g.pureIndexRangeKey(node.Right)
		}
	}
	return false
}

// A nonnegative constant mask bounds either operand without suppressing its
// checked evaluation. The entry guard proves these keys fit both array bounds.
func indexRangeKeyUpper(expr ast.Expression) *int64 {
	constant := func(expr ast.Expression) *int64 {
		value := integerLiteralValue(expr)
		if value == nil || !value.IsInt64() || value.Sign() < 0 || value.Int64() > 1<<31-1 {
			return nil
		}
		upper := value.Int64()
		return &upper
	}
	if upper := constant(expr); upper != nil {
		return upper
	}
	if binary, ok := expr.(*ast.BinaryExpression); ok && binary.Operator == ".&" {
		if upper := constant(binary.Left); upper != nil {
			return upper
		}
		return constant(binary.Right)
	}
	return nil
}
