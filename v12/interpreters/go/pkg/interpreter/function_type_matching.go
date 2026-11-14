package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// callableMatchesFunctionType tells the members of a union of function types
// apart at run time: a function whose declared parameter or return types are
// concrete primitives other than the function type's does not have that type.
// Unannotated, generic and nominal positions are not compared.
func (i *Interpreter) callableMatchesFunctionType(target *ast.FunctionTypeExpression, value runtime.Value) bool {
	fn, ok := value.(*runtime.FunctionValue)
	if !ok || fn == nil || target == nil {
		return true
	}
	var params []*ast.FunctionParameter
	var result ast.TypeExpression
	switch decl := fn.Declaration.(type) {
	case *ast.LambdaExpression:
		if len(decl.GenericParams) != 0 {
			return true
		}
		params, result = decl.Params, decl.ReturnType
	case *ast.FunctionDefinition:
		if len(decl.GenericParams) != 0 {
			return true
		}
		params, result = decl.Params, decl.ReturnType
	default:
		return true
	}
	if len(params) != len(target.ParamTypes) {
		return false
	}
	for idx, param := range params {
		if param != nil && i.primitiveTypesDiffer(param.ParamType, target.ParamTypes[idx]) {
			return false
		}
	}
	return !i.primitiveTypesDiffer(result, target.ReturnType)
}

// primitiveTypesDiffer reports two type expressions that both name a
// primitive type (`i32`, `String`, ...), possibly nullable, and differ.
func (i *Interpreter) primitiveTypesDiffer(left, right ast.TypeExpression) bool {
	if left == nil || right == nil {
		return false
	}
	left, right = i.expandTypeAliasesCached(left), i.expandTypeAliasesCached(right)
	if !closedPrimitiveType(left) || !closedPrimitiveType(right) {
		return false
	}
	return !typeExpressionsEqual(left, right)
}

func closedPrimitiveType(expr ast.TypeExpression) bool {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t == nil || t.Name == nil {
			return false
		}
		if isPrimitiveName(t.Name.Name) {
			return true
		}
		switch t.Name.Name {
		case "i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "isize", "usize", "f32", "f64":
			return true
		}
		return false
	case *ast.NullableTypeExpression:
		return t != nil && closedPrimitiveType(t.InnerType)
	}
	return false
}
