package typechecker

import "able/interpreter-go/pkg/ast"

// ownOpenArguments gives the result of a method without a result type the type
// arguments that its body leaves open, where it is a value of the method set's
// own type: in `methods Stack T { fn new() { Stack { items: [] } } }` the
// result of new is `Stack T` (spec 7.1.1).
func (c *Checker) ownOpenArguments(result Type, owner ast.Statement) Type {
	block, ok := owner.(*ast.MethodsDefinition)
	if !ok {
		return result
	}
	if target := c.ownTarget(block); target != nil {
		return c.withOwnArguments(result, target)
	}
	return result
}

// ownTarget is the type of a methods block with type parameters.
func (c *Checker) ownTarget(block *ast.MethodsDefinition) Type {
	for i := range c.methodSets {
		if spec := &c.methodSets[i]; spec.Definition == block && len(spec.TypeParams) != 0 {
			return spec.Target
		}
	}
	return nil
}

func (c *Checker) withOwnArguments(result, target Type) Type {
	own, isOwn := c.asStructInstance(target).(StructInstanceType)
	if !isOwn {
		return result
	}
	switch typ := result.(type) {
	case NullableType:
		return NullableType{Inner: c.withOwnArguments(typ.Inner, target)}
	case UnionLiteralType:
		members := make([]Type, len(typ.Members))
		for i, member := range typ.Members {
			members[i] = c.withOwnArguments(member, target)
		}
		return buildUnionType(members...)
	}
	made, ok := c.asStructInstance(result).(StructInstanceType)
	if !ok || !sameStructType(made, own) || !c.typeUndetermined(made) && len(made.TypeArgs) != 0 {
		return result
	}
	info, ok := c.lookupStructType(own.StructName)
	if !ok || len(info.TypeParams) != len(own.TypeArgs) {
		return result
	}
	arguments := make([]Type, len(own.TypeArgs))
	for i := range arguments {
		arguments[i] = own.TypeArgs[i]
		if i < len(made.TypeArgs) && made.TypeArgs[i] != nil && !c.typeUndetermined(made.TypeArgs[i]) {
			arguments[i] = made.TypeArgs[i]
		}
	}
	return structInstance(info, arguments)
}
