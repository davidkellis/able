package graal

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
)

type scalarAffineArray struct {
	stride  int64
	updates []scalarArrayIndex
}

type scalarAffineTerm struct {
	variable int // -1 denotes a constant, otherwise an uncaptured local slot.
	offset   *big.Int
}

// Construction still evaluates every original element with checked arithmetic.
// Only indexed reads are reconstructed. Bounds guarantee that the result equals
// one already validated element. Stores are ordered overlays of that snapshot.
func (g *gen) proveAffineScalarArray(literal *ast.ArrayLiteral, proof scalarArrayProof) *scalarAffineArray {
	if len(literal.Elements) < 2 {
		return nil
	}
	// Only unconditional function-body stores are admitted. Conditional, repeated
	// or nested stores would need a separate execution-order proof.
	direct := map[*ast.IndexExpression]bool{}
	for _, statement := range g.fn.fn.Body.Body {
		if assign, ok := statement.(*ast.AssignmentExpression); ok {
			if index, ok := assign.Left.(*ast.IndexExpression); ok && assign.Operator == ast.AssignmentAssign {
				direct[index] = true
			}
		}
	}
	for _, index := range proof.indexes {
		if index.write && !direct[index.expr] {
			return nil
		}
	}
	first, ok := g.scalarAffineTerm(literal.Elements[0])
	if !ok {
		return nil
	}
	second, ok := g.scalarAffineTerm(literal.Elements[1])
	if !ok || first.variable != second.variable {
		return nil
	}
	stride := new(big.Int).Sub(second.offset, first.offset)
	if !stride.IsInt64() {
		return nil
	}
	for i, element := range literal.Elements[2:] {
		term, ok := g.scalarAffineTerm(element)
		want := new(big.Int).Mul(stride, big.NewInt(int64(i+2)))
		want.Add(want, first.offset)
		if !ok || term.variable != first.variable || term.offset.Cmp(want) != 0 {
			return nil
		}
	}
	return &scalarAffineArray{stride: stride.Int64()}
}

func (g *gen) scalarAffineTerm(expr ast.Expression) (scalarAffineTerm, bool) {
	switch n := expr.(type) {
	case *ast.IntegerLiteral:
		if n.Value != nil {
			return scalarAffineTerm{-1, new(big.Int).Set(n.Value)}, true
		}
	case *ast.Identifier:
		bound, found := g.lookupBinding(n.Name)
		if !found || bound.slot < 0 || bound.typ.kind != kindLong || bound.typ.character {
			return scalarAffineTerm{}, false
		}
		if _, captured := g.cellSlot(bound.slot); !captured {
			return scalarAffineTerm{bound.slot, new(big.Int)}, true
		}
	case *ast.UnaryExpression:
		if n.Operator == ast.UnaryOperatorNegate {
			term, ok := g.scalarAffineTerm(n.Operand)
			if ok && term.variable == -1 {
				term.offset.Neg(term.offset)
				return term, true
			}
		}
	case *ast.BinaryExpression:
		if n.Operator != "+" && n.Operator != "-" {
			return scalarAffineTerm{}, false
		}
		left, ok := g.scalarAffineTerm(n.Left)
		if !ok {
			return scalarAffineTerm{}, false
		}
		right, ok := g.scalarAffineTerm(n.Right)
		if !ok || left.variable >= 0 && right.variable >= 0 || n.Operator == "-" && right.variable >= 0 {
			return scalarAffineTerm{}, false
		}
		if n.Operator == "+" {
			left.offset.Add(left.offset, right.offset)
			if right.variable >= 0 {
				left.variable = right.variable
			}
		} else {
			left.offset.Sub(left.offset, right.offset)
		}
		return left, true
	}
	return scalarAffineTerm{}, false
}

func (g *gen) emitAffineScalarIndex(site scalarArrayIndex, expr ast.Expression, prefix []vinfo) error {
	bad, done := g.fresh("affine_bounds"), g.fresh("affine_done")
	known := false
	if literal, ok := expr.(*ast.IntegerLiteral); ok && literal.Value != nil && literal.Value.IsInt64() {
		index := literal.Value.Int64()
		known = index >= 0 && index < int64(len(site.array.elements))
	}
	if !known {
		g.load(site.index.slot, longType())
		g.a.lconst(0)
		g.a.lcmp()
		g.a.ifBranch(0x9b, bad)
		g.load(site.index.slot, longType())
		g.a.lconst(int64(len(site.array.elements)))
		g.a.lcmp()
		g.a.ifBranch(0x9c, bad)
	}
	g.emitAffineScalarElement(site, prefix, done)

	g.a.gotoLabel(done)
	if !known {
		g.a.setStack(prefix)
		g.a.label(bad)
		if err := g.emitScalarIndexError(site, valType{}, expr); err != nil {
			return err
		}
	}
	result := append([]vinfo(nil), prefix...)
	if !site.write {
		result = append(result, site.array.elem.vinfo())
	}
	g.a.setStack(result)
	g.a.label(done)
	return nil
}

// A failed unconditional write has an out-of-range saved key. It cannot match
// any subsequent in-bounds read, so recording the ordered overlay is safe even
// when that write's Error is discarded. The full-width read check comes first.
func (g *gen) emitAffineScalarElement(site scalarArrayIndex, prefix []vinfo, done string) {
	affine := site.array.affine
	if site.write {
		affine.updates = append(affine.updates, site)
	} else {
		for i := len(affine.updates) - 1; i >= 0; i-- {
			update := affine.updates[i]
			next := g.fresh("affine_earlier")
			g.load(site.index.slot, longType())
			g.load(update.index.slot, longType())
			g.a.lcmp()
			g.a.ifBranch(0x9a, next)
			g.load(update.value.slot, site.array.elem)
			g.a.gotoLabel(done)
			g.a.setStack(prefix)
			g.a.label(next)
		}
		g.load(site.array.elements[0].slot, site.array.elem)
		if affine.stride != 0 {
			g.load(site.index.slot, longType())
			if affine.stride != 1 {
				g.a.lconst(affine.stride)
				g.a.lmul()
			}
			g.a.ladd()
		}
	}
}
