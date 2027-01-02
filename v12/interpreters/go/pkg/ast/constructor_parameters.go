package ast

import "slices"

// ShowConstructorPlaces completes declared parameters by what the signature
// shows: `F` applied to one type there has one open place. Where nothing applies
// it, a bound by an interface for constructors says so (`fn zero<F: Monad>()`);
// boundPlaces counts the places that such a bound leaves out.
func ShowConstructorPlaces(params []*GenericParameter, signature []TypeExpression, where []*WhereClauseConstraint, boundPlaces func(TypeExpression) int) {
	for _, param := range params {
		if param == nil || param.Name == nil || param.Places != 0 {
			continue
		}
		uses := ParameterUses{Name: param.Name.Name}
		for _, expr := range signature {
			uses.Read(expr)
		}
		bounds := param.Constraints
		for _, clause := range where {
			if clause == nil {
				continue
			}
			if name, simple := clause.TypeParam.(*SimpleTypeExpression); simple && nameText(name.Name) == uses.Name {
				bounds = slices.Concat(bounds, clause.Constraints)
			} else {
				uses.Read(clause.TypeParam)
			}
			uses.ReadBounds(clause.Constraints)
		}
		for _, other := range params {
			if other != nil {
				uses.ReadBounds(other.Constraints)
			}
		}
		if uses.Alone != nil {
			continue
		}
		if len(uses.Applied) != 0 {
			param.Places = len(uses.Applied[0].Arguments)
			continue
		}
		for _, bound := range bounds {
			if bound != nil {
				param.Places = max(param.Places, boundPlaces(bound.InterfaceType))
			}
		}
	}
}

// ParameterUses collects where a type parameter is applied to types and where
// it is a type of its own.
type ParameterUses struct {
	Name    string
	Applied []*GenericTypeExpression
	Alone   *SimpleTypeExpression
}

// Read adds the uses in expr.
func (u *ParameterUses) Read(expr TypeExpression) {
	EachTypeUse(expr, func(name *SimpleTypeExpression, applied *GenericTypeExpression) {
		if nameText(name.Name) != u.Name {
			return
		}
		if applied != nil {
			u.Applied = append(u.Applied, applied)
		} else if u.Alone == nil {
			u.Alone = name
		}
	})
}

// ReadBounds adds the uses among the arguments of bounds.
func (u *ParameterUses) ReadBounds(bounds []*InterfaceConstraint) {
	for _, bound := range bounds {
		if bound == nil {
			continue
		}
		if applied, ok := bound.InterfaceType.(*GenericTypeExpression); ok {
			for _, argument := range applied.Arguments {
				u.Read(argument)
			}
		}
	}
}

// EachTypeUse visits the names in a type expression, each with the application
// that it is the base of.
func EachTypeUse(expr TypeExpression, visit func(*SimpleTypeExpression, *GenericTypeExpression)) {
	switch t := expr.(type) {
	case *SimpleTypeExpression:
		visit(t, nil)
	case *GenericTypeExpression:
		if base, ok := t.Base.(*SimpleTypeExpression); ok {
			visit(base, t)
		} else {
			EachTypeUse(t.Base, visit)
		}
		for _, argument := range t.Arguments {
			EachTypeUse(argument, visit)
		}
	case *FunctionTypeExpression:
		for _, param := range t.ParamTypes {
			EachTypeUse(param, visit)
		}
		EachTypeUse(t.ReturnType, visit)
	case *NullableTypeExpression:
		EachTypeUse(t.InnerType, visit)
	case *ResultTypeExpression:
		EachTypeUse(t.InnerType, visit)
	case *UnionTypeExpression:
		for _, member := range t.Members {
			EachTypeUse(member, visit)
		}
	}
}

// SignatureTypes lists the types of parameters and a result.
func SignatureTypes(params []*FunctionParameter, result TypeExpression) []TypeExpression {
	types := make([]TypeExpression, 0, len(params)+1)
	for _, param := range params {
		if param == nil {
			continue
		}
		if typed, ok := param.Name.(*TypedPattern); ok && param.ParamType == nil {
			types = append(types, typed.TypeAnnotation)
			continue
		}
		types = append(types, param.ParamType)
	}
	return append(types, result)
}

func nameText(id *Identifier) string {
	if id == nil {
		return ""
	}
	return id.Name
}
