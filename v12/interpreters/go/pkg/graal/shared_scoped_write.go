package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
)

// writeProbe captures the value type at one assignment while a probe frame
// scans the statement that holds it.
type writeProbe struct {
	target *ast.AssignmentExpression
	typ    valType
	err    error
	done   bool
}

var errWriteProbed = errors.New("write probed")

// captureProbedWrite records the type of a probed write's value and stops the
// probe's scan there.
func (g *gen) captureProbedWrite(expr *ast.AssignmentExpression) bool {
	probe := g.writeProbe
	if probe == nil || probe.target != expr {
		return false
	}
	probe.typ, probe.err = g.inferStoredValue(expr.Right)
	probe.done = true
	return true
}

// scopedWriteType infers a write whose value reads names bound by an
// enclosing clause, such as `case v: i64 => { t = v }` or `for v in xs { t = v }`.
// Looking ahead from the declaration cannot see those bindings, so a probe
// frame scans the outermost statement that holds the write but not the
// declaration and captures the value's type at the write (spec 5.1.3).
func (p *sharedStorageInference) scopedWriteType(write sharedStorageWrite) (valType, bool) {
	g := p.owner
	decl := g.sharedLocals.declarations[write.name]
	if decl == nil || g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return valType{}, false
	}
	stmt := enclosingWriteStatement(g.fn.fn.Body, write.assignment, decl)
	if stmt == nil {
		return valType{}, false
	}
	probe, err := p.frame(ast.NewBlockExpression([]ast.Statement{stmt}))
	if err != nil {
		return valType{}, false
	}
	capture := &writeProbe{target: write.assignment}
	probe.writeProbe = capture
	if err := probe.scanStmt(stmt); err != nil && !errors.Is(err, errWriteProbed) {
		return valType{}, false
	}
	if !capture.done || capture.err != nil {
		return valType{}, false
	}
	return capture.typ, true
}

// enclosingWriteStatement descends from body through the blocks that hold
// write and returns the first statement holding write but not decl.
func enclosingWriteStatement(body *ast.BlockExpression, write, decl ast.Node) ast.Statement {
	for block := body; block != nil; {
		var holder ast.Statement
		for _, stmt := range block.Body {
			if containsNode(stmt, write) {
				holder = stmt
				break
			}
		}
		if holder == nil {
			return nil
		}
		if !containsNode(holder, decl) {
			return holder
		}
		var inner *ast.BlockExpression
		ast.Walk(holder, func(node ast.Node) bool {
			if inner != nil {
				return false
			}
			if nested, ok := node.(*ast.BlockExpression); ok && containsNode(nested, write) {
				inner = nested
				return false
			}
			return true
		})
		block = inner
	}
	return nil
}

func containsNode(root, target ast.Node) bool {
	found := false
	ast.Walk(root, func(node ast.Node) bool {
		if found || node == target {
			found = true
			return false
		}
		return true
	})
	return found
}

// pendingLiteralStorage types a binding declared from an unsuffixed numeric
// literal: its first numeric write that the literal fits fixes the type, and
// later writes see that type (spec 5.1.3). It reports false when a write
// cannot be inferred or does not fit, leaving the general join to decide.
func (p *sharedStorageInference) pendingLiteralStorage(name string, initial valType) (valType, bool) {
	g := p.owner
	literal := g.sharedLocals.declarations[name].Right
	var fixed *valType
	for _, write := range g.sharedLocals.writes[name] {
		typ, err := p.writeType(write)
		if err != nil {
			return valType{}, false
		}
		if typ.kind == kindVoid || typ.kind == kindNever {
			continue
		}
		if fixed == nil {
			if !storageNumeric(typ) || typ.kind == kindWide || !pendingLiteralFits(literal, typ) {
				return valType{}, false
			}
			copy := typ
			fixed = &copy
			p.types[name] = typ
			continue
		}
		if !g.assignable(typ, *fixed) {
			return valType{}, false
		}
	}
	if fixed == nil {
		return valType{}, false
	}
	return *fixed, true
}

func pendingLiteralFits(literal ast.Expression, target valType) bool {
	for {
		block, ok := literal.(*ast.BlockExpression)
		if !ok || len(block.Body) == 0 {
			break
		}
		tail, ok := block.Body[len(block.Body)-1].(ast.Expression)
		if !ok {
			return false
		}
		literal = tail
	}
	if target.floating() {
		return true
	}
	if !target.integer() || containsFloatLiteral(literal) {
		return false
	}
	value := integerLiteralValue(literal)
	return value != nil && integerFits(value, target)
}
