package typechecker

// The namespace APIs have fixed contracts even though evaluated values do not
// participate in static inference. Callable fields describe the opaque package
// object's bound API; they do not add source fields to the runtime AST.
func registerDynamicBuiltins(env *Environment) {
	text := PrimitiveType{Kind: PrimitiveString}
	completion := UnionLiteralType{Members: []Type{InterfaceType{InterfaceName: "Error"}, StructType{StructName: "void"}}}
	pkg := StructType{StructName: "dyn.Package", Fields: map[string]Type{
		"def":  FunctionType{Params: []Type{text}, Return: completion},
		"eval": FunctionType{Params: []Type{text}, Return: UnknownType{}},
	}}
	lookup := UnionLiteralType{Members: []Type{InterfaceType{InterfaceName: "Error"}, pkg}}
	env.Define("dyn", PackageType{Package: "dyn", Symbols: map[string]Type{
		"def_package":  FunctionType{Params: []Type{text}, Return: lookup},
		"package":      FunctionType{Params: []Type{text}, Return: lookup},
		"eval":         FunctionType{Params: []Type{text}, Return: UnknownType{}},
		"as_interface": UnknownType{},
	}})
}
