package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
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
	if g.sharedLocals.declarations[write.name] == nil || g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return valType{}, false
	}
	return p.scopedWriteIn(g.fn.fn.Body, write)
}

func (p *sharedStorageInference) scopedWriteIn(body *ast.BlockExpression, write sharedStorageWrite) (valType, bool) {
	stmt := enclosingWriteStatement(body, write.assignment, p.owner.sharedLocals.declarations[write.name])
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
	if !capture.done {
		return p.lambdaWriteType(probe, stmt, write)
	}
	return capture.typ, capture.err == nil
}

// lambdaWriteType infers a write inside a lambda, whose body the probe leaves
// to the lambda's own frame, from the parameter types the call around the
// lambda gave it (`xs.each { v => total += v }`).
func (p *sharedStorageInference) lambdaWriteType(probe *gen, stmt ast.Statement, write sharedStorageWrite) (valType, bool) {
	var typed *ast.LambdaExpression
	ast.Walk(stmt, func(node ast.Node) bool {
		if lambda, ok := node.(*ast.LambdaExpression); ok && typed == nil && containsNode(lambda, write.assignment) {
			typed = probe.contextualLambdas[lambda]
			return false
		}
		return typed == nil
	})
	if typed == nil || typed.Body == nil {
		return valType{}, false
	}
	for _, param := range typed.Params {
		id, ok := param.Name.(*ast.Identifier)
		if !ok || param.ParamType == nil {
			continue
		}
		typ, err := resolveTypeEnv(param.ParamType, probe.structs, probe.ifaces, probe.subst)
		if err != nil {
			return valType{}, false
		}
		p.types[id.Name] = valueType(typ)
	}
	if typ, err := p.expression(write.assignment.Right); err == nil {
		return typ, true
	}
	body, ok := typed.Body.(*ast.BlockExpression)
	if !ok {
		body = ast.NewBlockExpression([]ast.Statement{typed.Body.(ast.Statement)})
	}
	return p.scopedWriteIn(body, write)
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

// compoundOperands maps the final write of `name OP= value` to the declaration
// of the temporary that holds value.
var compoundOperands map[*ast.AssignmentExpression]*ast.AssignmentExpression

// literalOperandType is the type an unsuffixed literal binding takes as an
// operand of its first write `name OP= value`: like a literal in `1 OP value`
// it adopts the value's type when it fits (spec 5.1.3, 6.1.1).
func (p *sharedStorageInference) literalOperandType(name string) (valType, bool) {
	state := p.owner.sharedLocals
	writes := state.writes[name]
	if dynamicCode || len(writes) == 0 || !p.owner.sharedLiteralDeclaration(name) {
		return valType{}, false
	}
	operand := compoundOperands[writes[0].assignment]
	if operand == nil {
		return valType{}, false
	}
	typ, err := p.writeType(sharedStorageWrite{assignment: operand, name: name})
	if err != nil || !storageNumeric(typ) || !pendingLiteralFits(state.declarations[name].Right, typ) {
		return valType{}, false
	}
	return typ, true
}

// pendingLiteralStorage types a binding declared from an unsuffixed numeric
// literal: its first numeric write that the literal fits fixes the type, and
// later writes see that type (spec 5.1.3). The checker's type stands in for a
// write that cannot be inferred by looking ahead. It reports false when there
// is none or a write does not fit, leaving the general join to decide.
func (p *sharedStorageInference) pendingLiteralStorage(name string, initial valType) (valType, bool) {
	g := p.owner
	literal := g.sharedLocals.declarations[name].Right
	var fixed *valType
	for _, write := range g.sharedLocals.writes[name] {
		typ, err := p.writeType(write)
		if err != nil {
			checked, ok := g.checkedLiteralType(name)
			return checked, ok && storageNumeric(checked) && checked.kind != kindWide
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
	if !target.integer() || typechecker.UntypedFloatExpression(literal) {
		return false
	}
	value := integerLiteralValue(literal)
	return value != nil && integerFits(value, target)
}
