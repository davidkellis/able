package typechecker

// Syntax-created nominal instances retain the declaration's ordinary field
// metadata. A bare name/argument tuple loses public fields and pattern types.
func literalStructInstance(declaration Type, args []Type) (StructInstanceType, bool) {
	for depth := 0; depth < 128; depth++ {
		switch typ := declaration.(type) {
		case AliasType:
			declaration, _ = instantiateAlias(typ, args)
			args = nil
		case AppliedType:
			declaration, args = typ.Base, typ.Arguments
		case StructType:
			bound := map[string]Type{}
			for index, parameter := range typ.TypeParams {
				if index < len(args) {
					bound[parameter.Name] = args[index]
				}
			}
			fields := map[string]Type{}
			for name, field := range typ.Fields {
				fields[name] = substituteType(field, bound)
			}
			positional := make([]Type, len(typ.Positional))
			for index, field := range typ.Positional {
				positional[index] = substituteType(field, bound)
			}
			return StructInstanceType{StructName: typ.StructName, Package: typ.Package, TypeArgs: args, Fields: fields, Positional: positional}, true
		default:
			return StructInstanceType{}, false
		}
	}
	return StructInstanceType{}, false
}
