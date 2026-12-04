package ast

import "strings"

// TypeLabel renders a type in Able syntax (`Array i32`, `?i32`, `!T`,
// `Array (i32 | String)`) for messages that name types, such as the
// MatchError a failed dynamic pattern or typed write raises. Every runtime
// labels types this way, so those messages agree.
func TypeLabel(expr TypeExpression) string {
	switch t := expr.(type) {
	case nil:
		return "_"
	case *SimpleTypeExpression:
		if t == nil || t.Name == nil {
			return "_"
		}
		return t.Name.Name
	case *GenericTypeExpression:
		if t == nil {
			return "_"
		}
		var b strings.Builder
		b.WriteString(TypeLabel(t.Base))
		for _, arg := range t.Arguments {
			b.WriteByte(' ')
			b.WriteString(typeLabelOperand(TypeLabel(arg), " "))
		}
		return b.String()
	case *NullableTypeExpression:
		if t == nil {
			return "_"
		}
		return "?" + typeLabelOperand(TypeLabel(t.InnerType), " | ")
	case *ResultTypeExpression:
		if t == nil {
			return "_"
		}
		return "!" + typeLabelOperand(TypeLabel(t.InnerType), " | ")
	case *UnionTypeExpression:
		if t == nil {
			return "_"
		}
		members := make([]string, len(t.Members))
		for i, member := range t.Members {
			members[i] = TypeLabel(member)
		}
		return strings.Join(members, " | ")
	case *FunctionTypeExpression:
		if t == nil {
			return "_"
		}
		params := make([]string, len(t.ParamTypes))
		for i, param := range t.ParamTypes {
			params[i] = TypeLabel(param)
		}
		return "(" + strings.Join(params, ", ") + ") -> " + TypeLabel(t.ReturnType)
	case *WildcardTypeExpression:
		return "_"
	}
	return "_"
}

// typeLabelOperand parenthesizes a label that would otherwise read as part
// of the enclosing type (a generic argument with spaces, a nullable union).
func typeLabelOperand(label, separator string) string {
	if strings.Contains(label, separator) {
		return "(" + label + ")"
	}
	return label
}
