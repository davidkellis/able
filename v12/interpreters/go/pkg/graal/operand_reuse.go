package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// operandFrame keeps the types inside one tree of binary operators (`a + b * c
// + d`) or one chain of member calls (`xs.map(f).filter(g).len()`) while it is
// inferred, scanned or emitted. Each rule for an operator (open values, operator
// interfaces, numbers) or a call asks for the operands or the receiver, at every
// level and in every phase: without the frame the work grew with the third
// power of the length.
//
// An answer holds for the same context, and until a literal or an open call
// gets another type. ABLE_GRAAL_RECEIVER_REUSE (member_receiver_reuse.go) also
// governs it.
type operandFrame struct {
	owner   *gen
	parts   map[ast.Expression]bool // the operators and calls, their operands and receivers
	answers map[ast.Expression][]operandAnswer
	open    map[ast.Expression]openOperandAnswer // possibleOpenValue
}

type operandKey struct {
	values  string
	changes int // typeChanges
	region  any
}

type operandAnswer struct {
	operandKey
	typ valType
}

type openOperandAnswer struct {
	operandKey
	open bool
}

// operandsOf lists the parts of an operator, an index, a cast or an unwrap,
// which are typed independently, and the receiver and the arguments of a call;
// what a call expects of an argument is part of the question. The right side of
// && and || is read under what the left proves, and a pipe is a call.
func operandsOf(expr ast.Expression) []ast.Expression {
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		switch n.Operator {
		case "&&", "||", "|>", "|>>":
			return nil
		}
		return []ast.Expression{n.Left, n.Right}
	case *ast.FunctionCall:
		var parts []ast.Expression
		if member, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			parts = append(parts, member.Object)
		}
		for _, argument := range n.Arguments {
			if _, lambda := argument.(*ast.LambdaExpression); !lambda { // lambda_body_reuse.go
				parts = append(parts, argument)
			}
		}
		return parts
	case *ast.MemberAccessExpression:
		return []ast.Expression{n.Object}
	case *ast.UnaryExpression:
		return []ast.Expression{n.Operand}
	case *ast.IndexExpression:
		return []ast.Expression{n.Object, n.Index}
	case *ast.PropagationExpression:
		return []ast.Expression{n.Expression}
	case *ast.UnwrapExpression:
		return []ast.Expression{n.Expression}
	case *ast.TypeCastExpression:
		return []ast.Expression{n.Expression}
	}
	return nil
}

// operandFrame opens the frame of a tree, unless expr is a part of the
// innermost one; the returned function closes it. The receiver of a single
// call needs none (receiverFrame).
func (g *gen) operandFrame(expr ast.Expression) func() {
	operands := operandsOf(expr)
	if len(operands) == 0 || receiverReuse == "off" || g.topOperandFrame(expr) != nil {
		return func() {}
	}
	if len(operands) == 1 && operandsOf(operands[0]) == nil {
		return func() {}
	}
	frame := &operandFrame{owner: g, parts: map[ast.Expression]bool{expr: true}}
	frame.add(operands)
	depth := len(g.operandFrames)
	g.operandFrames = append(g.operandFrames[:depth:depth], frame)
	return func() { g.operandFrames = g.operandFrames[:depth] }
}

func (f *operandFrame) add(operands []ast.Expression) {
	for _, operand := range operands {
		if _, name := operand.(*ast.Identifier); name {
			continue // cheap to ask, and a type's name is a value only inside its own call
		}
		f.parts[operand] = true
		f.add(operandsOf(operand))
	}
}

func (g *gen) topOperandFrame(expr ast.Expression) *operandFrame {
	if n := len(g.operandFrames); n > 0 {
		if top := g.operandFrames[n-1]; top.owner == g && top.parts[expr] {
			return top
		}
	}
	return nil
}

func (g *gen) operandKey() operandKey {
	return operandKey{values: g.valueContextKey(), changes: g.typeChanges, region: g.region}
}

// inferType is the type of an expression in the current context.
func (g *gen) inferType(expr ast.Expression) (valType, error) {
	frame := g.topOperandFrame(expr)
	if frame == nil {
		return g.inferTypeOnce(expr)
	}
	context := g.operandKey()
	for _, answer := range frame.answers[expr] {
		if answer.operandKey == context {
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
		if frame.answers == nil {
			frame.answers = map[ast.Expression][]operandAnswer{}
		}
		context.changes = g.typeChanges // what this request itself decided
		frame.answers[expr] = append(frame.answers[expr], operandAnswer{operandKey: context, typ: typ})
	}
	return typ, err
}

// possibleOpenValue keeps the answers of possibleOpenValueOnce in the same way.
func (g *gen) possibleOpenValue(expr ast.Expression) (bool, error) {
	frame := g.topOperandFrame(expr)
	if frame == nil {
		return g.possibleOpenValueOnce(expr)
	}
	context := g.operandKey()
	if answer, ok := frame.open[expr]; ok && answer.operandKey == context {
		return answer.open, nil
	}
	open, err := g.possibleOpenValueOnce(expr)
	if err == nil {
		if frame.open == nil {
			frame.open = map[ast.Expression]openOperandAnswer{}
		}
		context.changes = g.typeChanges
		frame.open[expr] = openOperandAnswer{operandKey: context, open: open}
	}
	return open, err
}
