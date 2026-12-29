package graal

import "able/interpreter-go/pkg/ast"

// arrayCapacityField names the kernel Array field behind its capacity method.
const arrayCapacityField = "allocated"

// The canonical kernel Array has i32 metadata fields. Its existing typed
// carrier owns both counts; user-defined nominal types use ordinary fields.
func arrayMetadataFieldName(expr *ast.MemberAccessExpression) string {
	if expr != nil {
		if id, ok := expr.Member.(*ast.Identifier); ok && (id.Name == "length" || id.Name == arrayCapacityField) {
			return id.Name
		}
	}
	return ""
}

func arrayMetadataSetter(field string) string {
	if field == arrayCapacityField {
		return "$set_capacity"
	}
	return "$set_" + field
}

func (g *gen) arrayMetadataFieldType(expr *ast.MemberAccessExpression) (valType, error) {
	if arrayMetadataFieldName(expr) == "" {
		return valType{}, g.fail(expr, "this kernel Array field is not lowered yet")
	}
	return integerType(32, false), nil
}

func (g *gen) emitArrayMetadataField(expr *ast.MemberAccessExpression, obj valType) (valType, error) {
	typ, err := g.arrayMetadataFieldType(expr)
	if err != nil {
		return valType{}, err
	}
	if openArrayClass(obj.class) {
		method := "capacity"
		if arrayMetadataFieldName(expr) == "length" {
			method = "size"
		}
		g.a.invoke(0xb6, obj.class, method, "()J", true)
		g.a.l2i()
	} else if arrayMetadataFieldName(expr) == "length" {
		g.a.getfield(obj.class, "size", "I")
	} else {
		if obj.elem == nil {
			return valType{}, g.fail(expr, "Array element type is missing")
		}
		g.a.getfield(obj.class, "data", layoutArray(obj.class, *obj.elem).dataDesc)
		g.a.arraylength()
	}
	g.a.i2l()
	return typ, nil
}

func (g *gen) emitArrayMetadataAssignment(mem *ast.MemberAccessExpression, rhs ast.Expression, obj valType, wantValue bool) error {
	target, err := g.arrayMetadataFieldType(mem)
	if err != nil {
		return err
	}
	if typ, err := g.inferType(rhs); err == nil && typ.kind == kindNever {
		_, err := g.emitTransferExpr(rhs)
		return err
	}
	got, err := g.emitExpected(rhs, target)
	if err != nil {
		return err
	}
	if err := g.coerce(got, target, rhs); err != nil {
		return err
	}
	if wantValue {
		g.duplicate(target)
	}
	// Conversion precedes the receiver; retain the assigned i32 value below
	// the setter operands when this assignment is used as an expression.
	if _, err := g.emitExpr(mem.Object); err != nil {
		return err
	}
	g.a.dupX2()
	g.a.popCat1()
	g.a.invoke(0xb6, obj.class, arrayMetadataSetter(arrayMetadataFieldName(mem)), "(J)V", true)
	return nil
}
