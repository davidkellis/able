package typechecker

// `nil | T` and `Error | T` have no name to apply, so the constructor that an
// alias such as `type Opt T = nil | T` names is kept as `?` with an unknown
// argument and as Result.

// structuralConstructorTarget is the constructor an implementation target
// naming such an alias stands for.
func (c *declarationCollector) structuralConstructorTarget(target Type) Type {
	if success, ok := resultSuccessType(target); ok && isUnknownType(success) {
		if decl, ok := c.env.Lookup("Result"); ok {
			if union, ok := decl.(UnionType); ok {
				return union
			}
		}
		return StructType{StructName: "Result"}
	}
	return target
}

// applyConstructor applies a type or partial application to more arguments. A
// union that has all of its arguments is instantiated.
func applyConstructor(base Type, args []Type) Type {
	if applied, ok := base.(AppliedType); ok {
		base, args = applied.Base, append(append([]Type{}, applied.Arguments...), args...)
	}
	if union, ok := base.(UnionType); ok && len(args) == len(union.TypeParams) && len(args) != 0 {
		return instantiateUnionTypeArgs(union, args)
	}
	return AppliedType{Base: base, Arguments: args}
}

// applyNullableConstructor fills the unknown argument of `?_`.
func applyNullableConstructor(constructor Type, args []Type) (Type, bool) {
	nullable, ok := constructor.(NullableType)
	if !ok || len(args) != 1 || !isUnknownType(nullable.Inner) {
		return nil, false
	}
	return nullableOf(args[0]), true
}

// unionInstanceArguments recovers the arguments an instantiated union was
// given by comparing its variants with the declared ones.
func (c *Checker) unionInstanceArguments(union UnionType) []Type {
	if c.global == nil {
		return nil
	}
	decl, _ := c.global.Lookup(union.UnionName)
	declared, ok := decl.(UnionType)
	if !ok || len(declared.TypeParams) == 0 || len(declared.Variants) != len(union.Variants) {
		return nil
	}
	bound := map[string]Type{}
	for i, variant := range declared.Variants {
		if ok, _ := matchTypeArgument(union.Variants[i], variant, bound); !ok {
			return nil
		}
	}
	args := make([]Type, len(declared.TypeParams))
	for i, param := range declared.TypeParams {
		if args[i] = bound[param.Name]; args[i] == nil {
			args[i] = UnknownType{}
		}
	}
	return args
}
