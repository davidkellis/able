package typechecker

import "strings"

// lookupTypeName finds a type by name, including a package-qualified name
// (`lib.Oops`, spec 13.4) through the package alias bound by an import.
func (c *Checker) lookupTypeName(name string) (Type, bool) {
	return c.lookupScopedTypeName(c.global, name)
}

// lookupScopedTypeName finds a type name written inside a function: the
// imports of the enclosing blocks, innermost first, then env (§13.4).
func (c *Checker) lookupScopedTypeName(env *Environment, name string) (Type, bool) {
	for i := len(c.blockImports) - 1; i >= 0; i-- {
		names := c.blockImports[i].names
		for j := len(names) - 1; j >= 0; j-- {
			if typ, ok := lookupTypeNameIn(names[j], name); ok {
				return typ, true
			}
		}
	}
	return lookupTypeNameIn(env, name)
}

func lookupTypeNameIn(env *Environment, name string) (Type, bool) {
	if env == nil {
		return nil, false
	}
	if typ, ok := env.Lookup(name); ok {
		return typ, true
	}
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 || dot == len(name)-1 {
		return nil, false
	}
	owner, ok := env.Lookup(name[:dot])
	if !ok {
		return nil, false
	}
	pkg, ok := owner.(PackageType)
	if !ok {
		return nil, false
	}
	typ, ok := pkg.Symbols[name[dot+1:]]
	return typ, ok
}
