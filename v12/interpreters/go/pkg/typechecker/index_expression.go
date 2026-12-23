package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkIndexExpression(env *Environment, expr *ast.IndexExpression) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	var diags []Diagnostic
	wrapResult := func(inner Type) Type {
		if inner == nil {
			inner = UnknownType{}
		}
		return AppliedType{
			Base:      StructType{StructName: "Result"},
			Arguments: []Type{inner},
		}
	}

	objDiags, objectType := c.checkExpression(env, expr.Object)
	diags = append(diags, objDiags...)

	indexDiags, indexType := c.checkExpression(env, expr.Index)
	diags = append(diags, indexDiags...)
	c.recordProtocolImplementation(expr, objectType, "Index")

	switch ty := objectType.(type) {
	case ArrayType:
		elem := ty.Element
		if elem == nil {
			elem = UnknownType{}
		}
		if indexType != nil && !isUnknownType(indexType) && !isIntegerType(indexType) {
			diags = append(diags, Diagnostic{
				Message: "typechecker: index must be an integer",
				Node:    expr.Index,
			})
		}
		result := wrapResult(elem)
		c.infer.set(expr, result)
		return diags, result
	case MapType:
		if indexType != nil && ty.Key != nil && !isUnknownType(indexType) && !typeAssignable(indexType, ty.Key) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(ty.Key), typeName(indexType)),
				Node:    expr.Index,
			})
		}
		val := ty.Value
		if val == nil {
			val = UnknownType{}
		}
		result := wrapResult(val)
		c.infer.set(expr, result)
		return diags, result
	case StructInstanceType:
		if ty.StructName == "Array" && len(ty.Positional) > 0 {
			elem := ty.Positional[0]
			if indexType != nil && !isUnknownType(indexType) && !isIntegerType(indexType) {
				diags = append(diags, Diagnostic{
					Message: "typechecker: index must be an integer",
					Node:    expr.Index,
				})
			}
			result := wrapResult(elem)
			c.infer.set(expr, result)
			return diags, result
		}
		if ty.StructName == "HashMap" && len(ty.TypeArgs) >= 2 {
			val := ty.TypeArgs[1]
			result := wrapResult(val)
			c.infer.set(expr, result)
			return diags, result
		}
	case StructType:
		if ty.StructName == "Array" && len(ty.Positional) > 0 {
			elem := ty.Positional[0]
			if indexType != nil && !isUnknownType(indexType) && !isIntegerType(indexType) {
				diags = append(diags, Diagnostic{
					Message: "typechecker: index must be an integer",
					Node:    expr.Index,
				})
			}
			result := wrapResult(elem)
			c.infer.set(expr, result)
			return diags, result
		}
		if ty.StructName == "HashMap" && len(ty.Positional) >= 2 {
			val := ty.Positional[1]
			result := wrapResult(val)
			c.infer.set(expr, result)
			return diags, result
		}
	case AppliedType:
		if elem, ok := arrayElementType(ty); ok {
			if indexType != nil && !isUnknownType(indexType) && !isIntegerType(indexType) {
				diags = append(diags, Diagnostic{
					Message: "typechecker: index must be an integer",
					Node:    expr.Index,
				})
			}
			if elem == nil {
				elem = UnknownType{}
			}
			result := wrapResult(elem)
			c.infer.set(expr, result)
			return diags, result
		}
		if name, ok := structName(ty.Base); ok && name == "HashMap" && len(ty.Arguments) >= 2 {
			val := ty.Arguments[1]
			result := wrapResult(val)
			c.infer.set(expr, result)
			return diags, result
		}
		if iface, ok := ty.Base.(InterfaceType); ok && iface.InterfaceName == "Index" {
			var keyType, valueType Type = UnknownType{}, UnknownType{}
			if len(ty.Arguments) > 0 {
				keyType = ty.Arguments[0]
			}
			if len(ty.Arguments) > 1 {
				valueType = ty.Arguments[1]
			}
			if keyType != nil && !isUnknownType(keyType) && indexType != nil && !isUnknownType(indexType) && !typeAssignable(indexType, keyType) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(keyType), typeName(indexType)),
					Node:    expr.Index,
				})
			}
			result := wrapResult(valueType)
			c.infer.set(expr, result)
			return diags, result
		}
	case UnknownType:
		result := wrapResult(UnknownType{})
		c.infer.set(expr, result)
		return diags, result
	}

	if method, protocolDiags, ok := c.indexProtocolMethod(objectType, "Index", "get", expr, indexType); ok {
		diags = append(diags, protocolDiags...)
		result := method.Return
		if result == nil || isUnknownType(result) {
			result = wrapResult(UnknownType{})
		}
		c.infer.set(expr, result)
		return diags, result
	}
	if ok, _ := c.typeImplementsInterface(objectType, InterfaceType{InterfaceName: "Index"}, nil); ok {
		result := wrapResult(UnknownType{})
		c.infer.set(expr, result)
		return diags, result
	}
	if ok, _ := c.typeImplementsInterface(objectType, InterfaceType{InterfaceName: "IndexMut"}, nil); ok {
		result := wrapResult(UnknownType{})
		c.infer.set(expr, result)
		return diags, result
	}

	if !isUnknownType(objectType) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot index into type %s", typeName(objectType)),
			Node:    expr.Object,
		})
	}

	result := wrapResult(UnknownType{})
	c.infer.set(expr, result)
	return diags, result
}

// checkIndexAssignment checks `object[index] = value` and its compound forms.
// The value is checked against the element type, so a literal adopts it.
func (c *Checker) checkIndexAssignment(env *Environment, assignment *ast.AssignmentExpression, expr *ast.IndexExpression) []Diagnostic {
	checked := false
	value := func(expected Type) ([]Diagnostic, Type) {
		checked = true
		if assignment.Operator != ast.AssignmentAssign {
			expected = nil
		}
		diags, typ := c.checkExpressionWithExpectedType(env, assignment.Right, expected)
		if typ == nil {
			typ = UnknownType{}
		}
		return diags, typ
	}
	diags := c.checkIndexTarget(env, assignment, expr, value)
	if !checked {
		valueDiags, _ := value(nil)
		diags = append(diags, valueDiags...)
	}
	return diags
}

func (c *Checker) checkIndexTarget(
	env *Environment,
	assignment *ast.AssignmentExpression,
	expr *ast.IndexExpression,
	value func(expected Type) ([]Diagnostic, Type),
) []Diagnostic {
	op := assignment.Operator
	var diags []Diagnostic
	objDiags, objectType := c.checkExpression(env, expr.Object)
	diags = append(diags, objDiags...)

	indexDiags, indexType := c.checkExpression(env, expr.Index)
	diags = append(diags, indexDiags...)
	c.recordProtocolImplementation(expr, objectType, "Index")
	c.recordProtocolImplementation(assignment, objectType, "IndexMut")

	if op == ast.AssignmentDeclare {
		diags = append(diags, Diagnostic{
			Message: "typechecker: cannot use := on index assignment",
			Node:    expr,
		})
	}

	requireIntegerIndex := func() {
		if indexType != nil && !isUnknownType(indexType) && !isIntegerType(indexType) {
			diags = append(diags, Diagnostic{
				Message: "typechecker: index must be an integer",
				Node:    expr.Index,
			})
		}
	}
	checkValueAssignable := func(expected Type) {
		if expected == nil {
			expected = UnknownType{}
		}
		valueDiags, valueType := value(expected)
		diags = append(diags, valueDiags...)
		if op == ast.AssignmentAssign {
			overloadDiags, selected := c.assignedOverload(assignment.Right, valueType, expected)
			diags = append(diags, overloadDiags...)
			valueType = selected
		}
		c.infer.set(expr, AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{expected}})
		c.infer.set(assignment, AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{assignmentValueType(valueType, expected)}})
		if _, compound := compoundBinaryOperator(op); compound {
			compoundDiags, _ := c.checkCompoundAssignment(assignment, expected, valueType, true)
			diags = append(diags, compoundDiags...)
			return
		}
		if detail := c.staticInterfaceUpcastAmbiguity(valueType, expected); detail != "" {
			diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: expr})
		}
		if valueType != nil && expected != nil && !isUnknownType(valueType) && !isUnknownType(expected) && !c.typeAssignableInExpectedContext(valueType, expected) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: index assignment expects value type %s, got %s", typeName(expected), typeName(valueType)),
				Node:    assignment.Right,
			})
		}
	}

	switch ty := objectType.(type) {
	case ArrayType:
		requireIntegerIndex()
		elem := ty.Element
		checkValueAssignable(elem)
		return diags
	case MapType:
		if indexType != nil && ty.Key != nil && !isUnknownType(indexType) && !typeAssignable(indexType, ty.Key) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(ty.Key), typeName(indexType)),
				Node:    expr.Index,
			})
		}
		checkValueAssignable(ty.Value)
		return diags
	case StructInstanceType:
		if ty.StructName == "Array" && len(ty.Positional) > 0 {
			requireIntegerIndex()
			checkValueAssignable(ty.Positional[0])
			return diags
		}
		if ty.StructName == "HashMap" && len(ty.TypeArgs) >= 2 {
			keyType := ty.TypeArgs[0]
			valType := ty.TypeArgs[1]
			if keyType != nil && indexType != nil && !isUnknownType(keyType) && !isUnknownType(indexType) && !typeAssignable(indexType, keyType) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(keyType), typeName(indexType)),
					Node:    expr.Index,
				})
			}
			checkValueAssignable(valType)
			return diags
		}
	case StructType:
		if ty.StructName == "Array" && len(ty.Positional) > 0 {
			requireIntegerIndex()
			checkValueAssignable(ty.Positional[0])
			return diags
		}
		if ty.StructName == "HashMap" && len(ty.Positional) >= 2 {
			keyType := ty.Positional[0]
			valType := ty.Positional[1]
			if keyType != nil && indexType != nil && !isUnknownType(keyType) && !isUnknownType(indexType) && !typeAssignable(indexType, keyType) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(keyType), typeName(indexType)),
					Node:    expr.Index,
				})
			}
			checkValueAssignable(valType)
			return diags
		}
	case AppliedType:
		if elem, ok := arrayElementType(ty); ok {
			requireIntegerIndex()
			checkValueAssignable(elem)
			return diags
		}
		if name, ok := structName(ty.Base); ok && name == "HashMap" && len(ty.Arguments) >= 2 {
			keyType := ty.Arguments[0]
			valType := ty.Arguments[1]
			if keyType != nil && indexType != nil && !isUnknownType(keyType) && !isUnknownType(indexType) && !typeAssignable(indexType, keyType) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(keyType), typeName(indexType)),
					Node:    expr.Index,
				})
			}
			checkValueAssignable(valType)
			return diags
		}
		if iface, ok := ty.Base.(InterfaceType); ok && iface.InterfaceName == "IndexMut" {
			var keyType, valType Type = UnknownType{}, UnknownType{}
			if len(ty.Arguments) > 0 {
				keyType = ty.Arguments[0]
			}
			if len(ty.Arguments) > 1 {
				valType = ty.Arguments[1]
			}
			if keyType != nil && indexType != nil && !isUnknownType(keyType) && !isUnknownType(indexType) && !typeAssignable(indexType, keyType) {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(keyType), typeName(indexType)),
					Node:    expr.Index,
				})
			}
			checkValueAssignable(valType)
			return diags
		}
		if iface, ok := ty.Base.(InterfaceType); ok && iface.InterfaceName == "Index" {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
				Node:    expr,
			})
			return diags
		}
	case InterfaceType:
		if ty.InterfaceName == "IndexMut" {
			checkValueAssignable(UnknownType{})
			return diags
		}
		if ty.InterfaceName == "Index" {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
				Node:    expr,
			})
			return diags
		}
	case UnknownType:
		return diags
	}

	if method, protocolDiags, ok := c.indexProtocolMethod(objectType, "IndexMut", "set", expr, indexType); ok {
		diags = append(diags, protocolDiags...)
		if len(method.Params) > 1 {
			checkValueAssignable(method.Params[1])
		}
		return diags
	}
	if ok, _ := c.typeImplementsInterface(objectType, InterfaceType{InterfaceName: "IndexMut"}, nil); ok {
		return diags
	}
	if ok, _ := c.typeImplementsInterface(objectType, InterfaceType{InterfaceName: "Index"}, nil); ok {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
			Node:    expr,
		})
		return diags
	}
	if iface, ok := objectType.(InterfaceType); ok && iface.InterfaceName == "Index" {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
			Node:    expr,
		})
		return diags
	}
	if applied, ok := objectType.(AppliedType); ok {
		switch base := applied.Base.(type) {
		case InterfaceType:
			if base.InterfaceName == "Index" {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
					Node:    expr,
				})
				return diags
			}
		case StructType:
			if base.StructName == "Index" {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
					Node:    expr,
				})
				return diags
			}
		}
	}

	if !isUnknownType(objectType) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot assign via [] without IndexMut implementation on type %s", typeName(objectType)),
			Node:    expr,
		})
	}
	return diags
}

// indexProtocolMethod selects the Index or IndexMut method for an index of
// indexType and reports an index that no implementation takes.
func (c *Checker) indexProtocolMethod(objectType Type, iface, name string, expr *ast.IndexExpression, indexType Type) (FunctionType, []Diagnostic, bool) {
	candidates := c.protocolCandidates(objectType, iface, name)
	if len(candidates) == 0 {
		return FunctionType{}, nil, false
	}
	method, ok := c.protocolMethod(objectType, iface, name, []Type{indexType})
	if !ok || len(method.Params) != 0 && !isUnknownType(indexType) && !isUnknownType(method.Params[0]) && !typeAssignable(indexType, method.Params[0]) {
		message := fmt.Sprintf("typechecker: no %s implementation of %s takes an index of type %s", iface, typeName(objectType), typeName(indexType))
		if len(candidates) == 1 {
			message = fmt.Sprintf("typechecker: index expects type %s, got %s", typeName(candidates[0].method.Params[0]), typeName(indexType))
		}
		return FunctionType{}, []Diagnostic{{Message: message, Node: expr.Index}}, true
	}
	return method, nil, true
}
