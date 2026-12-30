package typechecker

func (c *Checker) initBuiltinInterfaces() {
	stringType := PrimitiveType{Kind: PrimitiveString}
	display := InterfaceType{
		InterfaceName: "Display",
		Methods: map[string]FunctionType{
			"to_string": {
				Params: []Type{
					TypeParameterType{ParameterName: "Self"},
				},
				Return: stringType,
			},
		},
	}
	clone := InterfaceType{
		InterfaceName: "Clone",
		Methods: map[string]FunctionType{
			"clone": {
				Params: []Type{
					TypeParameterType{ParameterName: "Self"},
				},
				Return: TypeParameterType{ParameterName: "Self"},
			},
		},
	}
	errorIface := InterfaceType{
		InterfaceName: "Error",
		Methods: map[string]FunctionType{
			"message": {
				Params: []Type{
					TypeParameterType{ParameterName: "Self"},
				},
				Return: stringType,
			},
			"cause": {
				Params: []Type{
					TypeParameterType{ParameterName: "Self"},
				},
				Return: NullableType{Inner: InterfaceType{InterfaceName: "Error"}},
			},
		},
	}
	ord := InterfaceType{
		InterfaceName: "Ord",
		Methods: map[string]FunctionType{
			"cmp": {
				Params: []Type{
					TypeParameterType{ParameterName: "Self"},
					TypeParameterType{ParameterName: "Self"},
				},
				Return: ordering,
			},
		},
	}
	c.global.Define("Display", display)
	c.global.Define("Clone", clone)
	c.global.Define("Error", errorIface)
	c.global.Define("Ord", ord)

	var impls []ImplementationSpec
	for _, entry := range []struct {
		iface string
		typ   Type
	}{
		{"Display", PrimitiveType{Kind: PrimitiveString}},
		{"Display", PrimitiveType{Kind: PrimitiveBool}},
		{"Display", PrimitiveType{Kind: PrimitiveChar}},
		{"Display", PrimitiveType{Kind: PrimitiveIoHandle}},
		{"Display", PrimitiveType{Kind: PrimitiveProcHandle}},
		{"Display", IntegerType{Suffix: "i8"}},
		{"Display", IntegerType{Suffix: "i16"}},
		{"Display", IntegerType{Suffix: "i32"}},
		{"Display", IntegerType{Suffix: "i64"}},
		{"Display", IntegerType{Suffix: "i128"}},
		{"Display", IntegerType{Suffix: "u8"}},
		{"Display", IntegerType{Suffix: "u16"}},
		{"Display", IntegerType{Suffix: "u32"}},
		{"Display", IntegerType{Suffix: "u64"}},
		{"Display", IntegerType{Suffix: "u128"}},
		{"Display", FloatType{Suffix: "f32"}},
		{"Display", FloatType{Suffix: "f64"}},
		{"Ord", PrimitiveType{Kind: PrimitiveBool}},
		{"Ord", PrimitiveType{Kind: PrimitiveChar}},
		{"Ord", PrimitiveType{Kind: PrimitiveString}},
		{"Ord", IntegerType{Suffix: "i8"}},
		{"Ord", IntegerType{Suffix: "i16"}},
		{"Ord", IntegerType{Suffix: "i32"}},
		{"Ord", IntegerType{Suffix: "i64"}},
		{"Ord", IntegerType{Suffix: "i128"}},
		{"Ord", IntegerType{Suffix: "u8"}},
		{"Ord", IntegerType{Suffix: "u16"}},
		{"Ord", IntegerType{Suffix: "u32"}},
		{"Ord", IntegerType{Suffix: "u64"}},
		{"Ord", IntegerType{Suffix: "u128"}},
		{"Ord", FloatType{Suffix: "f32"}},
		{"Ord", FloatType{Suffix: "f64"}},
		{"Error", StructType{StructName: "FutureError"}},
	} {
		interfaceArgs := []Type{entry.typ}
		methods := map[string]FunctionType{}
		switch entry.iface {
		case "Ord":
			methods["cmp"] = FunctionType{
				Params: []Type{entry.typ, entry.typ},
				Return: ordering,
			}
		case "Display":
			methods["to_string"] = FunctionType{
				Params: []Type{entry.typ},
				Return: stringType,
			}
		case "Error":
			methods["message"] = FunctionType{
				Params: []Type{entry.typ},
				Return: stringType,
			}
			methods["cause"] = FunctionType{
				Params: []Type{entry.typ},
				Return: NullableType{Inner: errorIface},
			}
		}
		impls = append(impls, ImplementationSpec{
			InterfaceName: entry.iface,
			Target:        entry.typ,
			InterfaceArgs: interfaceArgs,
			Methods:       methods,
			IsBuiltin:     true,
		})
	}
	cloneTypes := []Type{PrimitiveType{Kind: PrimitiveString}, PrimitiveType{Kind: PrimitiveBool},
		PrimitiveType{Kind: PrimitiveIoHandle}, PrimitiveType{Kind: PrimitiveProcHandle},
		PrimitiveType{Kind: PrimitiveChar}, PrimitiveType{Kind: PrimitiveNil},
		FloatType{Suffix: "f32"}, FloatType{Suffix: "f64"}}
	for _, suffix := range []string{"i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128"} {
		cloneTypes = append(cloneTypes, IntegerType{Suffix: suffix})
	}
	for _, typ := range cloneTypes {
		impls = append(impls, ImplementationSpec{InterfaceName: "Clone", Target: typ,
			InterfaceArgs: []Type{typ}, IsBuiltin: true,
			Methods: map[string]FunctionType{"clone": {Params: []Type{typ}, Return: typ}}})
	}
	c.builtinImplementations = append(impls, builtinHostHandleImplementations()...)
}
