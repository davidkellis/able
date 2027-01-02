package typechecker

import (
	"fmt"
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
)

// An interface may declare a method of a base again with another signature
// (§10.1.5). Its Methods have the new one; the base's stays reachable through
// the base.

// methodDeclarer is the interface whose declaration of the method iface has:
// its own, or the one of the most derived base.
func methodDeclarer(iface InterfaceType, name string) InterfaceType {
	if iface.ownMethods[name] {
		return iface
	}
	var declarer InterfaceType
	for _, base := range iface.Bases {
		decl, _, ok := resolveInterfaceDecl(base, nil)
		if !ok {
			continue
		}
		if _, has := decl.Methods[name]; !has {
			continue
		}
		if found := methodDeclarer(decl, name); declarer.InterfaceName == "" || interfaceHasBase(found, declarer.InterfaceName, 0) {
			declarer = found
		}
	}
	return declarer
}

// baseMethod is a method of a base interface as an interface built on it has it.
type baseMethod struct {
	base     Type
	iface    InterfaceType
	args     []Type
	method   FunctionType
	required bool
	// constructor stands for the base's own name of it (`M` in `for M _`).
	constructor Type
}

// patternConstructorName is the name an interface gives the constructor it is
// for: `F` in `interface Functor A for F _`.
func patternConstructorName(iface InterfaceType) string {
	pattern, ok := iface.SelfTypePattern.(*ast.GenericTypeExpression)
	if !ok || interfaceConstructorArity(iface) == 0 {
		return ""
	}
	if name, ok := pattern.Base.(*ast.SimpleTypeExpression); ok && name.Name != nil {
		return name.Name.Name
	}
	return ""
}

func baseMethodsNamed(iface InterfaceType, subst map[string]Type, name string) []baseMethod {
	var methods []baseMethod
	constructor := subst[appliedSelfConstructorSubstitution]
	if own := patternConstructorName(iface); constructor == nil && own != "" {
		constructor = TypeParameterType{ParameterName: own}
	}
	for _, base := range iface.Bases {
		base = substituteType(base, subst)
		decl, args, ok := resolveInterfaceDecl(base, nil)
		if !ok {
			continue
		}
		method, has := decl.Methods[name]
		if !has {
			continue
		}
		inner := interfaceBaseSubstitution(decl, args, subst["Self"])
		if constructor != nil {
			inner[appliedSelfConstructorSubstitution] = constructor
			if name := patternConstructorName(decl); name != "" {
				inner[name] = constructor
			}
		}
		methods = append(methods, baseMethod{base: base, iface: decl, args: args, method: substituteFunctionScope(method, inner), required: !decl.DefaultMethods[name], constructor: constructor})
	}
	return methods
}

func sameSignature(a, b FunctionType) bool {
	if len(a.Params) != len(b.Params) || len(a.TypeParams) != len(b.TypeParams) {
		return false
	}
	params := newSignatureParameters(nil, a.TypeParams, b.TypeParams)
	for i := range a.Params {
		// The receiver is a Self in both, however it is written.
		if i > 0 && !signatureTypesMatch(a.Params[i], b.Params[i], params) {
			return false
		}
	}
	return signatureTypesMatch(a.Return, b.Return, params)
}

// baseWithoutMethod finds a base whose method the interface declares anew and
// that the implementation leaves without one: the base has no default body, and
// the target no implementation of the base.
func (c *Checker) baseWithoutMethod(spec ImplementationSpec, iface InterfaceType, subst map[string]Type, name string, method FunctionType) (string, bool) {
	for _, base := range baseMethodsNamed(iface, subst, name) {
		if !sameSignature(method, base.method) && base.required && !c.baseProvides(spec, iface, base, subst, name) {
			return shadow.SourceName(base.iface.InterfaceName), true
		}
		inner := interfaceBaseSubstitution(base.iface, base.args, subst["Self"])
		if base.constructor != nil {
			inner[appliedSelfConstructorSubstitution] = base.constructor
		}
		if missing, found := c.baseWithoutMethod(spec, base.iface, inner, name, base.method); found {
			return missing, true
		}
	}
	return "", false
}

func (c *Checker) baseProvides(spec ImplementationSpec, iface InterfaceType, base baseMethod, subst map[string]Type, name string) bool {
	iface.Bases = []Type{base.base}
	return c.baseImplementationProvides(spec, iface, subst, name)
}

// withSameMethod leaves the interface the bases whose method of this name has
// the same signature: only those can supply it.
func withSameMethod(iface InterfaceType, subst map[string]Type, name string, method FunctionType) InterfaceType {
	if !iface.ownMethods[name] {
		return iface
	}
	var bases []Type
	for _, base := range baseMethodsNamed(iface, subst, name) {
		if sameSignature(method, base.method) {
			bases = append(bases, base.base)
		}
	}
	iface.Bases = bases
	return iface
}

// validateInheritedMethods reports an interface that gets a method from two
// bases that declare it differently and does not declare it itself.
func (c *Checker) validateInheritedMethods(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	for _, statement := range module.Body {
		def, ok := statement.(*ast.InterfaceDefinition)
		if !ok || def == nil || def.ID == nil || len(def.BaseInterfaces) < 2 {
			continue
		}
		iface := c.interfaceFromName(def.ID.Name).iface
		subst := map[string]Type{"Self": TypeParameterType{ParameterName: "Self"}}
		for _, name := range slices.Sorted(maps.Keys(iface.Methods)) {
			if iface.ownMethods[name] {
				continue
			}
			chosen := methodDeclarer(iface, name)
			var first *baseMethod
			for _, base := range baseMethodsNamed(iface, subst, name) {
				declarer := methodDeclarer(base.iface, name)
				if declarer.InterfaceName != chosen.InterfaceName && interfaceHasBase(chosen, declarer.InterfaceName, 0) {
					continue
				}
				if first == nil {
					first = &base
				} else if !sameSignature(first.method, base.method) {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: interface %s: %s and %s declare '%s' differently; declare it in %s as well (spec 10.1.5)", def.ID.Name,
							shadow.SourceName(methodDeclarer(first.iface, name).InterfaceName), shadow.SourceName(declarer.InterfaceName), name, def.ID.Name),
						Node: def,
					})
					break
				}
			}
		}
	}
	return diags
}

// declaresAnew reports whether the interface has the method with another
// signature than its base named so.
func declaresAnew(iface InterfaceType, base, name string) bool {
	method, has := iface.Methods[name]
	return has && replacesBaseMethod(iface, method, base, name)
}

func replacesBaseMethod(iface InterfaceType, method FunctionType, base, name string) bool {
	return replacesInheritedMethod(iface, method, base, name, nil)
}

func replacesInheritedMethod(iface InterfaceType, method FunctionType, base, name string, constructor Type) bool {
	subst := map[string]Type{"Self": TypeParameterType{ParameterName: "Self"}}
	if constructor != nil {
		subst[appliedSelfConstructorSubstitution] = constructor
	}
	for _, inherited := range baseMethodsNamed(iface, subst, name) {
		if inherited.iface.InterfaceName == base && !sameSignature(method, inherited.method) ||
			replacesInheritedMethod(inherited.iface, method, base, name, inherited.constructor) {
			return true
		}
	}
	return false
}

// valuesImplement reports an implementation of iface's interface for the one of
// target (`impl Iterable T for Iterator T`): a type with both uses target's
// methods before iface's.
func (c *Checker) valuesImplement(target, iface ImplementationSpec) bool {
	for _, spec := range c.implementations {
		if spec.InterfaceName == iface.InterfaceName && spec.ImplName == "" {
			if seen, _, ok := interfaceFromType(spec.Target); ok && seen.InterfaceName == target.InterfaceName {
				return true
			}
		}
	}
	return false
}
