package graal

import (
	"able/interpreter-go/pkg/ast"
	"math/big"
)

func (g *gen) adjacentUTF8Literal(body *ast.BlockExpression, index int, argument ast.Expression) bool {
	if index == 0 {
		return false
	}
	id, ok := argument.(*ast.Identifier)
	if !ok {
		return false
	}
	decl, ok := body.Body[index-1].(*ast.AssignmentExpression)
	if !ok || decl.Operator != ast.AssignmentDeclare {
		return false
	}
	name := scalarDeclaredName(decl.Left)
	if name == nil || name.Name != id.Name {
		return false
	}
	bound, ok := g.lookupBinding(name.Name)
	if !ok || !bound.typ.same(arrayType(integerType(8, true))) {
		return false
	}
	if _, captured := g.cellSlot(bound.slot); captured {
		return false
	}
	literal, ok := decl.Right.(*ast.ArrayLiteral)
	if !ok {
		return false
	}
	return g.validUTF8Literal(literal)
}

// Every original initializer and checked conversion still executes. These
// intervals prove only that the resulting fresh byte buffer needs no decoding.
func (g *gen) validUTF8Literal(literal *ast.ArrayLiteral) bool {
	for index := 0; index < len(literal.Elements); {
		lo, hi, ok := g.utf8ByteRange(literal.Elements[index])
		if !ok || lo < 0 || hi > 255 {
			return false
		}
		if hi < 128 {
			index++
			continue
		}
		if lo != hi || lo < 194 || lo > 244 {
			return false
		}
		count := 2
		if lo >= 224 {
			count = 3
		}
		if lo >= 240 {
			count = 4
		}
		if index+count > len(literal.Elements) {
			return false
		}
		for offset := 1; offset < count; offset++ {
			lower, upper := int64(128), int64(191)
			if offset == 1 {
				switch lo {
				case 224:
					lower = 160
				case 237:
					upper = 159
				case 240:
					lower = 144
				case 244:
					upper = 143
				}
			}
			a, b, ok := g.utf8ByteRange(literal.Elements[index+offset])
			if !ok || a < lower || b > upper {
				return false
			}
		}
		index += count
	}
	return true
}

func (g *gen) utf8ByteRange(expr ast.Expression) (int64, int64, bool) {
	typ, err := g.inferType(expr)
	if err != nil || typ.kind != kindLong || typ.character {
		return 0, 0, false
	}
	switch n := expr.(type) {
	case *ast.IntegerLiteral:
		if n.Value != nil && n.Value.IsInt64() {
			v := n.Value.Int64()
			if v >= -255 && v <= 255 {
				return v, v, true
			}
		}
	case *ast.TypeCastExpression:
		lo, hi, ok := g.utf8ByteRange(n.Expression)
		maximum := int64(255)
		if !typ.unsigned && typ.bits() == 8 {
			maximum = 127
		}
		if ok && lo >= 0 && hi <= maximum {
			return lo, hi, true
		}
	case *ast.BinaryExpression:
		left, err := g.inferType(n.Left)
		if err != nil || left.kind != kindLong || left.character {
			return 0, 0, false
		}
		right, err := g.inferType(n.Right)
		if err != nil || right.kind != kindLong || right.character {
			return 0, 0, false
		}
		c, d, constant := g.utf8ByteRange(n.Right)
		if constant && c == d {
			if n.Operator == "%" && c > 0 && c <= 256 {
				return 0, c - 1, true
			}
			if n.Operator == ".&" && c >= 0 && c <= 255 {
				return 0, c, true
			}
		}
		a, b, ok := g.utf8ByteRange(n.Left)
		if !ok || !constant {
			return 0, 0, false
		}
		switch n.Operator {
		case "+":
			return utf8Interval(new(big.Int).Add(big.NewInt(a), big.NewInt(c)), new(big.Int).Add(big.NewInt(b), big.NewInt(d)))
		case "-":
			return utf8Interval(new(big.Int).Sub(big.NewInt(a), big.NewInt(d)), new(big.Int).Sub(big.NewInt(b), big.NewInt(c)))
		}
	}
	return 0, 0, false
}

func utf8Interval(lo, hi *big.Int) (int64, int64, bool) {
	if !lo.IsInt64() || !hi.IsInt64() {
		return 0, 0, false
	}
	return lo.Int64(), hi.Int64(), true
}
