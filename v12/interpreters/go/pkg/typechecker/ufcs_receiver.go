package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Keep the receiver in generic inference after binding dot syntax. It must
// constrain both inferred and explicit type arguments, even for a nullary
// bound call or a callable whose receiver binder occurs nowhere else.
func (c *Checker) bindUfcsReceiver(fn FunctionType, object Type) (FunctionType, bool) {
	if len(fn.Params) == 0 || otherNumericType(object, fn.Params[0]) && c.methodSetOf(fn.Definition) != nil {
		return FunctionType{}, false
	}
	if len(fn.TypeParams) == 0 {
		if !shouldBindSelfParam(fn, object) && !c.typeAssignableToExpectedInterfaceMember(object, fn.Params[0]) {
			return FunctionType{}, false
		}
		return bindMethodType(fn), true
	}
	subst := make(map[string]Type)
	if len(c.inferTypeArguments(fn.Params[0], object, subst, nil, -1)) != 0 || !typeAssignable(object, substituteType(fn.Params[0], subst)) {
		return FunctionType{}, false
	}
	bound := bindMethodType(fn)
	bound.boundReceivers = append(append([]boundFunctionReceiver(nil), fn.boundReceivers...), boundFunctionReceiver{parameter: fn.Params[0], value: object})
	return bound, true
}

// otherNumericType reports a receiver that only a conversion makes a value of
// target. A function converts its first argument; a method belongs to the
// receiver's own type (spec 9.4), so `methods i64` has nothing for `5`.
func otherNumericType(object, target Type) bool {
	return isNumericType(object) && isNumericType(target) && !exactTypeEquivalent(object, target)
}

// convertedReceiverNote names the numeric type that has the method when the
// receiver converts to it: `5_i64.double()`, `(n as i64).double()`.
func (c *Checker) convertedReceiverNote(receiver ast.Expression, object Type, name string) string {
	var owner Type
	offer := func(target Type, offered bool) {
		if offered && owner == nil && otherNumericType(object, target) && typeAssignable(object, target) {
			owner = target
		}
	}
	for i := range c.methodSets {
		_, offered := c.methodSets[i].Methods[name]
		offer(c.methodSets[i].Target, offered)
	}
	for i := range c.implementations {
		_, offered := c.implementations[i].Methods[name]
		offer(c.implementations[i].Target, offered)
	}
	if owner == nil {
		return ""
	}
	converted := fmt.Sprintf("(%s as %s)", receiverText(receiver), typeName(owner))
	if literal, ok := receiver.(*ast.IntegerLiteral); ok && literal.IntegerType == nil {
		converted = fmt.Sprintf("%s_%s", literal.Value, typeName(owner))
	}
	return fmt.Sprintf("; %s has it: write `%s.%s()`", typeName(owner), converted, name)
}

func (c *Checker) numericMemberNote(receiver ast.Expression, object Type, name string) string {
	if note := c.convertedReceiverNote(receiver, object, name); note != "" {
		return note
	}
	return c.hiddenMemberNote(object, name)
}

func receiverText(receiver ast.Expression) string {
	if id, ok := receiver.(*ast.Identifier); ok {
		return id.Name
	}
	return "value"
}

// parameterReceiverFits reports a function that `value.name(...)` may mean for a
// receiver of type parameter type: it must accept every type the parameter
// allows.
func (c *Checker) parameterReceiverFits(object TypeParameterType, fn FunctionType) bool {
	if len(fn.Params) == 0 {
		return false
	}
	if isTypeParameter(fn.Params[0]) || len(fn.TypeParams) != 0 {
		return true // its bounds are checked with the call
	}
	for _, bound := range c.typeParamConstraints(object.ParameterName) {
		if typeAssignable(bound, fn.Params[0]) || c.typeAssignableToExpectedInterfaceMember(bound, fn.Params[0]) {
			return true
		}
	}
	return false
}

func (c *Checker) typeParameterUfcsFunction(env *Environment, object TypeParameterType, name string) (Type, bool) {
	declared, ok := env.Lookup(name)
	if !ok {
		return nil, false
	}
	switch fn := declared.(type) {
	case FunctionType:
		if !c.parameterReceiverFits(object, fn) {
			return nil, false
		}
	case FunctionOverloadType:
		for _, overload := range fn.Overloads {
			if !c.parameterReceiverFits(object, overload) {
				return nil, false
			}
		}
	}
	return c.lookupUfcsFreeFunction(env, object, name)
}
