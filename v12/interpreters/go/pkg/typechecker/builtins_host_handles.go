package typechecker

func builtinHostHandleImplementations() []ImplementationSpec {
	var implementations []ImplementationSpec
	for _, kind := range []PrimitiveKind{PrimitiveIoHandle, PrimitiveProcHandle} {
		typ := PrimitiveType{Kind: kind}
		boolean := PrimitiveType{Kind: PrimitiveBool}
		for _, name := range []string{"Eq", "PartialEq"} {
			implementations = append(implementations, ImplementationSpec{InterfaceName: name, Target: typ, InterfaceArgs: []Type{typ}, IsBuiltin: true,
				Methods: map[string]FunctionType{"eq": {Params: []Type{typ, typ}, Return: boolean}, "ne": {Params: []Type{typ, typ}, Return: boolean}}})
		}
		implementations = append(implementations, ImplementationSpec{InterfaceName: "Hash", Target: typ, InterfaceArgs: []Type{typ}, IsBuiltin: true,
			Methods: map[string]FunctionType{"hash": {Params: []Type{typ, InterfaceType{InterfaceName: "Hasher"}}, Return: StructType{StructName: "void"}}}})
	}
	return implementations
}
