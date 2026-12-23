package typechecker

// An implementation and its interface name their type parameters independently:
// in `interface Clone for T` and `impl Clone for Bag T` the two T differ. A
// written method is read in the implementation's scope, an inherited default in
// the interface's.

// restoreImplementationParams gives the implementation's own parameters the
// types its target was matched with, whatever the interface binds those names to.
func restoreImplementationParams(scope map[string]Type, spec ImplementationSpec, matched map[string]Type) {
	for _, param := range spec.TypeParams {
		if typ, ok := matched[param.Name]; ok && typ != nil && !isUnknownType(typ) {
			scope[param.Name] = typ
		}
	}
}

// bindInterfaceParams binds the interface's parameters to the implementation's
// interface arguments, whatever the implementation binds those names to.
func bindInterfaceParams(scope map[string]Type, iface InterfaceType, args []Type) {
	for i, param := range iface.TypeParams {
		if param.Name != "" && i < len(args) && args[i] != nil && !isUnknownType(args[i]) {
			scope[param.Name] = args[i]
		}
	}
}
