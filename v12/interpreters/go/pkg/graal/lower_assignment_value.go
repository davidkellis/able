package graal

import "able/interpreter-go/pkg/ast"

// assignmentType is the type of an assignment's value. Where it completes a
// callable (noteCompletingAssignments), a value the result cannot hold is
// dropped, and the assignment gives void. A failed indexed write is reported
// where the result has a place for its Error.
func (g *gen) assignmentType(expr *ast.AssignmentExpression) (valType, error) {
	typ, err := g.assignedValueType(expr)
	if err == nil && g.dropsAssignedValue(expr, typ) {
		if _, indexed := expr.Left.(*ast.IndexExpression); indexed && typ.kind == kindResult && g.assignable(errorType(), valueType(g.fn.ret)) {
			return outcomeType(kindResult, unitType()), nil
		}
		return unitType(), nil
	}
	return typ, err
}

func (g *gen) assignedValueType(expr *ast.AssignmentExpression) (valType, error) {
	if err := g.scanStmt(expr); err != nil {
		return valType{}, err
	}
	if discardAssign(expr) {
		return g.inferType(expr.Right)
	}
	if _, planned := g.patternSubjects[expr]; planned {
		return g.assignedPatternValue(expr).typ, nil
	}
	switch left := expr.Left.(type) {
	case *ast.Identifier:
		if bound, ok := g.assignmentBinding(expr, left.Name); ok {
			return g.bindingAssignmentType(expr, bound.typ)
		}
	case *ast.TypedPattern:
		if id, ok := left.Pattern.(*ast.Identifier); ok {
			if bound, ok := g.lookupBinding(id.Name); ok {
				return g.bindingAssignmentType(expr, bound.typ)
			}
		}
	case *ast.MemberAccessExpression:
		if rhs, err := g.inferType(expr.Right); expr.Operator == ast.AssignmentAssign && err == nil && rhs.kind == kindNever {
			return rhs, nil
		}
		if expr.Operator == ast.AssignmentAssign && g.checkedFieldAssignmentType(left, expr.Right) {
			return dynamicValueType(), nil
		}
		if g.openFieldTarget(left) {
			if rhs, err := g.inferType(expr.Right); err == nil && rhs.kind == kindNever {
				return rhs, nil
			}
		}
		storage, err := g.inferType(left)
		if err != nil {
			return valType{}, err
		}
		return g.bindingAssignmentType(expr, storage)
	case *ast.ImplicitMemberExpression:
		if rhs, err := g.inferType(expr.Right); expr.Operator == ast.AssignmentAssign && err == nil && rhs.kind == kindNever {
			return rhs, nil
		}
		member := &ast.MemberAccessExpression{Object: &ast.Identifier{Name: "self"}, Member: left.Member}
		if expr.Operator == ast.AssignmentAssign && g.checkedFieldAssignmentType(member, expr.Right) {
			return dynamicValueType(), nil
		}
		storage, err := g.implicitMemberType(left)
		if err != nil {
			return valType{}, err
		}
		return g.bindingAssignmentType(expr, storage)
	case *ast.IndexExpression:
		if rhs, err := g.inferType(expr.Right); expr.Operator == ast.AssignmentAssign && err == nil && rhs.kind == kindNever {
			return rhs, nil
		}
		if g.openIndexAssignment(left) && expr.Operator == ast.AssignmentAssign {
			for _, operand := range []ast.Expression{expr.Right, left.Object, left.Index} {
				if typ, err := g.inferType(operand); err == nil && typ.kind == kindNever {
					return typ, nil
				}
			}
			return dynamicValueType(), nil
		}
		if rhs, ok := g.indexRHS[left]; ok && expr.Operator == ast.AssignmentAssign {
			if stored := g.indexStoredRHS[left]; g.checkedAssignmentNeeded(expr.Right, stored.typ) {
				return dynamicValueType(), nil
			}
			return outcomeType(kindResult, rhs.typ), nil
		}
		return g.inferType(left)
	}
	return valType{}, g.fail(expr, "assignment target has no value type")
}

func (g *gen) duplicate(typ valType) {
	if typ.kind == kindDouble {
		g.a.floatDup(typ)
	} else if typ.slots() == 2 {
		g.a.dup2()
	} else {
		g.a.dup()
	}
}

func (g *gen) emitAssignmentValue(expr *ast.AssignmentExpression) (valType, error) {
	typ, err := g.assignmentType(expr)
	if err != nil {
		return valType{}, err
	}
	if typ.kind == kindUnit && g.completingAssignments[expr] {
		if err := g.emitAssign(expr); err != nil {
			return valType{}, err
		}
		g.emitUnit()
		return typ, nil
	}
	if typ.kind == kindResult && typ.elem.kind == kindUnit && g.completingAssignments[expr] {
		return typ, g.emitCompletingWrite(expr)
	}
	if discardAssign(expr) {
		return g.emitExpr(expr.Right)
	}
	if _, planned := g.patternSubjects[expr]; planned {
		return typ, g.emitDestructure(expr, true)
	}
	if op, ok := compoundOp(expr.Operator); ok {
		return typ, g.emitCompoundAssignValue(expr, op, true)
	}
	switch left := expr.Left.(type) {
	case *ast.ArrayPattern, *ast.StructPattern:
		return typ, g.emitDestructure(expr, true)
	case *ast.IndexExpression:
		return typ, g.emitIndexAssignValue(left, expr.Right, true)
	case *ast.MemberAccessExpression, *ast.ImplicitMemberExpression:
		_, err := g.emitFieldAssignValue(expr, true)
		return typ, err
	default:
		id, _ := expr.Left.(*ast.Identifier)
		if typed, ok := expr.Left.(*ast.TypedPattern); ok {
			id, _ = typed.Pattern.(*ast.Identifier)
		}
		if id != nil {
			if bound, ok := g.assignmentBinding(expr, id.Name); ok && (bound.typ.kind == kindUnion || bound.typ.kind == kindOption || bound.typ.kind == kindInterface || g.checkedBindingAssignmentNeeded(expr, bound.typ)) {
				return g.emitBindingAssignment(expr, bound, true)
			}
		}
		if err := g.emitAssign(expr); err != nil {
			return valType{}, err
		}
		id, _ = expr.Left.(*ast.Identifier)
		if typed, ok := expr.Left.(*ast.TypedPattern); ok {
			id, _ = typed.Pattern.(*ast.Identifier)
		}
		bound, _ := g.lookupBinding(id.Name)
		g.load(bound.slot, bound.typ)
		return typ, nil
	}
}

// emitCompletingWrite gives the `!void` of an indexed write whose stored value
// its callable's result cannot hold.
func (g *gen) emitCompletingWrite(expr *ast.AssignmentExpression) error {
	if op, ok := compoundOp(expr.Operator); ok {
		if err := g.emitCompoundAssignValue(expr, op, true); err != nil {
			return err
		}
	} else if err := g.emitIndexAssignValue(expr.Left.(*ast.IndexExpression), expr.Right, true); err != nil {
		return err
	}
	done := g.fresh("completing_write_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, done)
	g.a.popCat1()
	g.emitUnit()
	g.makeSuccess(outcomeType(kindResult, unitType()))
	g.a.label(done)
	return nil
}

func (g *gen) bindingAssignmentType(expr *ast.AssignmentExpression, storage valType) (valType, error) {
	if g.checkedBindingAssignmentNeeded(expr, storage) {
		return dynamicValueType(), nil
	}
	if storage.kind != kindUnion && storage.kind != kindOption && storage.kind != kindInterface || expr.Operator != ast.AssignmentAssign && expr.Operator != ast.AssignmentDeclare {
		return storage, nil
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = storage, true
	defer func() { g.hint, g.hinted = previous, hinted }()
	got, err := g.inferType(expr.Right)
	return g.assignmentPayloadType(got, storage), err
}

// Expose the logical value after conversions, preserving a statically known
// union alternative while retaining interface dictionaries and numeric widths.
func (g *gen) assignmentPayloadType(got, storage valType) valType {
	if storage.kind != kindUnion && storage.kind != kindOption {
		return storage
	}
	if got.kind == kindUnion || got.kind == kindResult || got.kind == kindOption || got.kind == kindFieldValue {
		return storage
	}
	if storage.kind == kindOption {
		if got.kind == kindNil || got.kind == kindNever || storage.elem == nil || !g.assignable(got, *storage.elem) {
			return storage
		}
		return g.assignmentPayloadType(got, *storage.elem)
	}
	if got.numeric() || got.kind == kindStruct {
		if tag := g.variantTag(storage, got); tag >= 0 {
			variant := unionValueLayout(storage).variants[tag]
			if variant.numeric() || variant.kind == kindInterface {
				return variant
			}
		}
	}
	return got
}
