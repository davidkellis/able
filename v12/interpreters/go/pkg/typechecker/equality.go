package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Spec 14.1.5: `==` and `!=` require PartialEq (or Eq) for the operands'
// types; nothing falls back to comparing identity or fields. Member
// comparisons (a union value against a value of one of its members, such as
// `x == nil` or `values[0] == 7`), unions whose members all compare, and
// singleton structs need no written implementation.

func (c *Checker) equalityDiagnostics(expr *ast.BinaryExpression, leftType, rightType Type) []Diagnostic {
	if isUnknownType(leftType) || isUnknownType(rightType) {
		return nil
	}
	switch left, right := isNilType(leftType), isNilType(rightType); {
	case left && right:
		return nil
	case left:
		return nilComparisonDiagnostics(expr, rightType)
	case right:
		return nilComparisonDiagnostics(expr, leftType)
	}
	if c.memberComparison(leftType, rightType) || c.memberComparison(rightType, leftType) {
		return nil
	}
	if _, _, ok := c.convertedOperand(leftType, rightType, "PartialEq", "eq"); ok {
		return nil
	}
	if missing, ok := c.typeWithoutEquality(leftType, rightType, 0); ok {
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: '%s' requires PartialEq: %s does not implement PartialEq (use same(a, b) to compare identity)%s", expr.Operator, typeName(missing), c.hiddenNote(missing, nil, "PartialEq", "Eq")+c.tiedOperandNote(expr.Operator, leftType, rightType)),
			Node:    binaryDiagnosticNode(expr),
		}}
	}
	if c.unrelatedEquality(leftType, rightType) || c.differentApplications(leftType, rightType) {
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: '%s' %s%s", expr.Operator, noImplementationMessage(leftType, rightType), c.tiedOperandNote(expr.Operator, leftType, rightType)),
			Node:    binaryDiagnosticNode(expr),
		}}
	}
	return nil
}

// comparedLiteralType types an array or map literal by the value it is compared
// with, if it fits: the `["a"]` in `json == ["a"]` is an `Array Json`.
func (c *Checker) comparedLiteralType(env *Environment, expr *ast.BinaryExpression, literal ast.Expression, other Type) (Type, bool) {
	if expr.Operator != "==" && expr.Operator != "!=" || other == nil || isUnknownType(other) {
		return nil, false
	}
	switch literal.(type) {
	case *ast.ArrayLiteral, *ast.MapLiteral:
	default:
		return nil, false
	}
	plain, known := c.infer.get(literal)
	diags, typ := c.checkExpressionWithExpectedType(env, literal, other)
	if len(diags) == 0 && typeAssignable(typ, other) {
		return typ, true
	}
	if known {
		c.checkExpression(env, literal) // restores the facts of its elements
		c.infer.set(literal, plain)
	}
	return nil, false
}

// unrelatedEquality reports operands of two different kinds of types, each with
// its own equality, that no implementation compares with each other.
func (c *Checker) unrelatedEquality(left, right Type) bool {
	a, b := c.equalityShapes(left), c.equalityShapes(right)
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	for shape := range a {
		if b[shape] {
			return false
		}
	}
	partialEq := InterfaceType{InterfaceName: "PartialEq"}
	if parameter, ok := left.(TypeParameterType); ok && c.parameterImplements(parameter, partialEq, []Type{right}) {
		return false // `T: PartialEq Meters`
	}
	ok, _ := c.typeImplementsInterface(left, partialEq, []Type{right})
	return !ok
}

// differentApplications reports two applications of one generic type, such as
// `Array i32` and `Array String`. The equality of such a type compares values
// of one application only, unless an implementation names the other.
func (c *Checker) differentApplications(left, right Type) bool {
	left, right = typeWithoutLiteralMetadata(left), typeWithoutLiteralMetadata(right)
	base := appliedTypeName(left)
	if base == "" || base != appliedTypeName(right) || typeAssignable(left, right) || typeAssignable(right, left) {
		return false
	}
	for _, typ := range []Type{left, right} {
		if containsUnknownType(typ) || c.typeUndetermined(typ) {
			return false
		}
	}
	ok, _ := c.typeImplementsInterface(left, InterfaceType{InterfaceName: "PartialEq"}, []Type{right})
	return !ok
}

// appliedTypeName is the name of a generic type with its arguments, or "".
func appliedTypeName(typ Type) string {
	switch t := normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(type) {
	case ArrayType:
		return "Array"
	case MapType:
		return "HashMap"
	case StructInstanceType:
		if len(t.TypeArgs) != 0 {
			return t.StructName
		}
	case AppliedType:
		if _, ok := t.Base.(StructType); ok {
			name, _ := structName(t.Base)
			return name
		}
	}
	return ""
}

// equalityShapes names the kinds of type a value may have, or none when one of
// them is not known.
func (c *Checker) equalityShapes(t Type) map[string]bool {
	members := equalityUnionMembers(t)
	if len(members) == 0 {
		members = []Type{t}
	}
	shapes := map[string]bool{}
	for _, member := range members {
		shape := builtinShape(member)
		if shape == "" {
			switch v := normalizeSpecialType(unwrapPatternCoverageAlias(member)).(type) {
			case StructType, StructInstanceType:
				name, _ := structName(v)
				shape = "struct " + name
			case PrimitiveType:
				shape = string(v.Kind)
			case TypeParameterType:
				if c.scopedTypeParameter(v) {
					shape = "parameter " + v.ParameterName
				}
			}
		}
		if shape == "" {
			return nil
		}
		shapes[shape] = true
	}
	return shapes
}

// typeWithoutEquality reports the type that lacks equality, if any.
func (c *Checker) typeWithoutEquality(t, other Type, depth int) (Type, bool) {
	if t == nil || isUnknownType(t) || depth > 8 {
		return nil, false
	}
	t = expandAliasForUnion(normalizeSpecialType(t))
	switch v := t.(type) {
	case IntegerType, FloatType:
		return nil, false
	case PrimitiveType:
		return nil, false
	case NullableType:
		return c.typeWithoutEquality(v.Inner, v.Inner, depth+1)
	case UnionLiteralType:
		return c.firstMemberWithoutEquality(v.Members, depth)
	case UnionType:
		return c.firstMemberWithoutEquality(v.Variants, depth)
	case ArrayType:
		// Kernel: Array T has PartialEq/Eq when T does.
		return c.typeWithoutEquality(v.Element, v.Element, depth+1)
	case MapType:
		// Kernel: HashMap K V has PartialEq/Eq when V does.
		return c.typeWithoutEquality(v.Value, v.Value, depth+1)
	case TypeParameterType:
		// A parameter not in scope is an inference gap (for example a lambda
		// parameter typed from an unsubstituted signature), not a type to
		// reject.
		if !c.typeParamInScope(v.ParameterName) || c.typeParameterHasEquality(v) {
			return nil, false
		}
		return t, true
	case StructType:
		if len(v.Fields) == 0 && len(v.Positional) == 0 && len(v.TypeParams) == 0 {
			return nil, false
		}
	case StructInstanceType:
		if len(v.Fields) == 0 && len(v.Positional) == 0 && len(v.TypeArgs) == 0 {
			return nil, false
		}
	case InterfaceType:
		if interfaceProvidesEquality(v) {
			return nil, false
		}
	}
	if other == nil || isUnknownType(other) {
		other = t
	}
	if ok, _ := c.typeImplementsInterface(t, InterfaceType{InterfaceName: "PartialEq"}, []Type{other}); ok {
		return nil, false
	}
	if ok, _ := c.typeImplementsInterface(t, InterfaceType{InterfaceName: "Eq"}, nil); ok {
		return nil, false
	}
	return t, true
}

// memberComparison reports a union value compared with a value of one of its
// member types that has equality.
func (c *Checker) memberComparison(unionSide, memberSide Type) bool {
	members := equalityUnionMembers(unionSide)
	if len(members) < 2 || memberSide == nil || isUnknownType(memberSide) {
		return false
	}
	for _, member := range members {
		if member == nil || !typeAssignable(memberSide, member) {
			continue
		}
		if _, missing := c.typeWithoutEquality(member, memberSide, 1); !missing {
			return true
		}
	}
	return false
}

func equalityUnionMembers(t Type) []Type {
	switch v := expandAliasForUnion(normalizeSpecialType(t)).(type) {
	case AppliedType:
		// `!T` is `Error | T`.
		if name, ok := structName(v.Base); ok && name == "Result" && len(v.Arguments) == 1 {
			return []Type{InterfaceType{InterfaceName: "Error"}, v.Arguments[0]}
		}
	case NullableType:
		return []Type{PrimitiveType{Kind: PrimitiveNil}, v.Inner}
	case UnionLiteralType:
		return v.Members
	case UnionType:
		return v.complete().Variants
	}
	return nil
}

func (c *Checker) firstMemberWithoutEquality(members []Type, depth int) (Type, bool) {
	for _, member := range members {
		if isNilType(member) {
			continue
		}
		if missing, ok := c.typeWithoutEquality(member, member, depth+1); ok {
			return missing, true
		}
	}
	return nil, false
}

func (c *Checker) typeParameterHasEquality(param TypeParameterType) bool {
	for _, bound := range c.typeParamConstraints(param.ParameterName) {
		iface, _, ok := resolveInterfaceDecl(bound, nil)
		if ok && interfaceProvidesEquality(iface) {
			return true
		}
	}
	return false
}

func interfaceProvidesEquality(iface InterfaceType) bool {
	switch iface.InterfaceName {
	case "PartialEq", "Eq":
		return true
	}
	return interfaceDeclInheritsFrom(iface, "PartialEq", map[string]bool{}) || interfaceDeclInheritsFrom(iface, "Eq", map[string]bool{})
}

// unionHasStructuralEquality: a union whose members all implement PartialEq
// (Eq) implements it too (spec 14.1.5), compared with itself.
func (c *Checker) unionHasStructuralEquality(subject Type, iface InterfaceType, args []Type) bool {
	if iface.InterfaceName != "PartialEq" && iface.InterfaceName != "Eq" {
		return false
	}
	if len(equalityUnionMembers(subject)) < 2 {
		return false
	}
	if len(args) > 1 || len(args) == 1 && args[0] != nil && !isUnknownType(args[0]) && !typeAssignable(args[0], subject) {
		return false
	}
	_, missing := c.typeWithoutEquality(subject, subject, 0)
	return !missing
}

// structuralEqualityMethod is `eq`/`ne` on a union that implements PartialEq
// through its members and so has no implementation to find it in.
func (c *Checker) structuralEqualityMethod(object Type, name string) (FunctionType, bool) {
	if name != "eq" && name != "ne" || !c.unionHasStructuralEquality(object, InterfaceType{InterfaceName: "PartialEq"}, nil) {
		return FunctionType{}, false
	}
	return FunctionType{Params: []Type{object}, Return: PrimitiveType{Kind: PrimitiveBool}}, true
}
