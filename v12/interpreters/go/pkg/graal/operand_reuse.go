package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// operandFrame keeps the types of a binary operator's operands while its own
// type is inferred. Each of the operator rules (open values, operator
// interfaces, numbers) asks for them, and `a + b + c` nests in its left
// operand: without the frame the work grew threefold with each term.
// ABLE_GRAAL_RECEIVER_REUSE (member_receiver_reuse.go) also governs it.
type operandFrame struct {
	owner       *gen
	left, right ast.Expression
	answers     []operandAnswer
}

type operandAnswer struct {
	operand ast.Expression
	context string
	wanted  int // wantedChanges when it was asked: a part may have a new type since
	typ     valType
}

// operandFrame opens the frame of one inferType call; the returned function
// closes it. The right side of && and || is read under what the left proves,
// so those keep nothing.
func (g *gen) operandFrame(expr ast.Expression) func() {
	binary, ok := expr.(*ast.BinaryExpression)
	if !ok || receiverReuse == "off" || binary.Operator == "&&" || binary.Operator == "||" {
		return func() {}
	}
	depth := len(g.operandFrames)
	g.operandFrames = append(g.operandFrames[:depth:depth], &operandFrame{owner: g, left: binary.Left, right: binary.Right})
	return func() { g.operandFrames = g.operandFrames[:depth] }
}

func (g *gen) topOperandFrame(operand ast.Expression) *operandFrame {
	if n := len(g.operandFrames); n > 0 {
		if top := g.operandFrames[n-1]; top.owner == g && (top.left == operand || top.right == operand) {
			return top
		}
	}
	return nil
}

// inferType is the type of an expression in the current context.
func (g *gen) inferType(expr ast.Expression) (valType, error) {
	frame := g.topOperandFrame(expr)
	if frame == nil {
		return g.inferTypeOnce(expr)
	}
	context := g.valueContextKey()
	for _, answer := range frame.answers {
		if answer.operand == expr && answer.context == context && answer.wanted == g.wantedChanges {
			if receiverReuse == "verify" {
				if typ, err := g.inferTypeOnce(expr); receiverAnswer(typ, err) != receiverAnswer(answer.typ, nil) {
					panic(fmt.Sprintf("ablegraal: reused operand type differs: %s vs %s", receiverAnswer(answer.typ, nil), receiverAnswer(typ, err)))
				}
			}
			return answer.typ, nil
		}
	}
	typ, err := g.inferTypeOnce(expr)
	if err == nil {
		frame.answers = append(frame.answers, operandAnswer{operand: expr, context: context, wanted: g.wantedChanges, typ: typ})
	}
	return typ, err
}
