//go:build !(js && wasm)

package typechecker

import (
	"sort"

	"able/interpreter-go/pkg/ast"
)

const kernelPackageName = "able.kernel"

// stringPackageName declares the primitive String type's methods.
const stringPackageName = "able.text.string"

// Method-set visibility (§9.4): a method set is visible at a call site when it
// is declared in the package that defines the receiver's nominal type, in the
// current package, or in a package imported at the call site. Free functions
// still need their names in scope; that is handled by ordinary name lookup.

// moduleNominalTypeNames lists the struct, union and interface names a module
// declares. Aliases are excluded: methods on an alias extend its target, whose
// defining package is elsewhere.
func moduleNominalTypeNames(module *ast.Module) map[string]struct{} {
	names := make(map[string]struct{})
	if module == nil {
		return names
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			if def != nil && def.ID != nil {
				names[def.ID.Name] = struct{}{}
			}
		case *ast.UnionDefinition:
			if def != nil && def.ID != nil {
				names[def.ID.Name] = struct{}{}
			}
		case *ast.InterfaceDefinition:
			if def != nil && def.ID != nil {
				names[def.ID.Name] = struct{}{}
			}
		}
	}
	return names
}

// moduleValueTypeNames lists the struct and union names a module declares:
// the nominal types its values can have.
func moduleValueTypeNames(module *ast.Module) map[string]struct{} {
	names := make(map[string]struct{})
	if module == nil {
		return names
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			if def != nil && def.ID != nil {
				names[def.ID.Name] = struct{}{}
			}
		case *ast.UnionDefinition:
			if def != nil && def.ID != nil {
				names[def.ID.Name] = struct{}{}
			}
		}
	}
	return names
}

// homeMethodSets returns every loaded method set declared by the package that
// defines its target type. These are visible without any import.
func (pc *ProgramChecker) homeMethodSets(currentPackage string) []MethodSetSpec {
	packages := make([]string, 0, len(pc.exports))
	for name := range pc.exports {
		packages = append(packages, name)
	}
	sort.Strings(packages)
	var out []MethodSetSpec
	for _, name := range packages {
		export := pc.exports[name]
		if export == nil || pc.outsideProgram(name, currentPackage) {
			continue
		}
		var home []MethodSetSpec
		for _, spec := range export.methodSets {
			if spec.HomePackage && !targetsPrimitive(spec) {
				home = append(home, spec)
			}
		}
		out = appendVisibleMethodSets(out, home, currentPackage)
	}
	return out
}

// targetsPrimitive reports the methods of a type that exists without the
// package that declares them, such as able.text.string's for String: they take
// an import, whatever the other packages of the program load.
func targetsPrimitive(spec MethodSetSpec) bool {
	_, primitive := spec.Target.(PrimitiveType)
	return primitive
}

// outsideProgram reports a package that current's program does not load.
func (pc *ProgramChecker) outsideProgram(name, current string) bool {
	return pc.notLoaded[name] && !pc.notLoaded[current]
}

// hiddenMethodSets returns the public method sets a module does not see,
// given those it does.
func (pc *ProgramChecker) hiddenMethodSets(visible []MethodSetSpec) []MethodSetSpec {
	seen := make(map[*ast.MethodsDefinition]bool, len(visible))
	for _, spec := range visible {
		seen[spec.Definition] = true
	}
	var out []MethodSetSpec
	for _, name := range pc.packageNames() {
		for _, spec := range pc.exports[name].methodSets {
			if public, ok := publicMethodSetView(spec); ok && !seen[spec.Definition] {
				out = append(out, public)
			}
		}
	}
	return out
}

// appendVisibleMethodSets appends method sets declared in another package,
// hiding their private methods (§13.5).
func appendVisibleMethodSets(dst []MethodSetSpec, specs []MethodSetSpec, currentPackage string) []MethodSetSpec {
	for _, spec := range specs {
		if spec.Package != "" && spec.Package != currentPackage {
			var ok bool
			if spec, ok = publicMethodSetView(spec); !ok {
				continue
			}
		}
		dst = append(dst, spec)
	}
	return dst
}

// ownIdentity reports a struct that is told apart from others of its name by
// its package. The kernel's are also made by the language, without one.
func ownIdentity(target Type) bool {
	if applied, ok := target.(AppliedType); ok {
		target = applied.Base
	}
	_, pkg, ok := structIdentity(target)
	return ok && pkg != "" && pkg != kernelPackageName
}

// excludeShadowedMethodSets drops other packages' method sets whose target
// has the name of a type the current module declares. Such a set cannot
// extend the local type (that would need an import cycle); it targets a
// same-named type elsewhere, which the checker would otherwise conflate.
func excludeShadowedMethodSets(specs []MethodSetSpec, currentPackage string, localTypes map[string]struct{}) []MethodSetSpec {
	if len(localTypes) == 0 {
		return specs
	}
	out := specs[:0]
	for _, spec := range specs {
		if spec.Package != "" && spec.Package != currentPackage && !ownIdentity(spec.Target) {
			if _, shadowed := localTypes[nominalBaseName(spec.Target)]; shadowed {
				continue
			}
		}
		out = append(out, spec)
	}
	return out
}

// excludeShadowedImplementations drops imported implementations for a type
// named like a struct or union the module declares: there the name means the
// module's own type, which those implementations do not cover (a local
// `struct MapAdapter T` is not the stdlib's MapAdapter, whatever it
// implements). A local interface does not shadow them: no value has an
// interface's name as its nominal type, so a value named like an imported
// struct still is that struct (the stdlib's `interface Range` beside the
// kernel's `struct Range`, whose impls the kernel declares).
func excludeShadowedImplementations(specs []ImplementationSpec, currentPackage string, module *ast.Module) []ImplementationSpec {
	localTypes := moduleValueTypeNames(module)
	if len(localTypes) == 0 {
		return specs
	}
	out := specs[:0]
	for _, spec := range specs {
		if spec.Package != "" && spec.Package != currentPackage && !ownIdentity(spec.Target) {
			if _, shadowed := localTypes[nominalBaseName(spec.Target)]; shadowed {
				continue
			}
		}
		out = append(out, spec)
	}
	return out
}

// reexportedMethodSets returns method sets visible through package pkg
// because pkg re-exports their target type (§13.4): for each type pkg exposes
// without declaring it (an alias or re-export), method sets for that type in
// pkg's dependencies are visible to importers of pkg.
func (pc *ProgramChecker) reexportedMethodSets(pkg string) []MethodSetSpec {
	export := pc.exports[pkg]
	if export == nil {
		return nil
	}
	types := pc.reexportedTypes(pkg)
	if len(types) == 0 && len(export.wildcards) == 0 {
		return nil
	}
	var out []MethodSetSpec
	// `export * from w` publishes w's own method sets as well, whichever
	// package declares the types they extend (§9.4, §13.4).
	whole := map[string]bool{}
	var publish func(string)
	publish = func(name string) {
		if dep := pc.exports[name]; dep != nil && !whole[name] {
			whole[name] = true
			for _, next := range dep.wildcards {
				publish(next)
			}
		}
	}
	for _, name := range export.wildcards {
		publish(name)
	}
	visited := map[string]bool{pkg: true}
	var walk func(string)
	walk = func(name string) {
		dep := pc.exports[name]
		if dep == nil {
			return
		}
		for _, spec := range dep.methodSets {
			if types[nominalBaseName(spec.Target)] || whole[name] {
				out = append(out, spec)
			}
		}
		for _, next := range dep.imports {
			if !visited[next] {
				visited[next] = true
				walk(next)
			}
		}
	}
	for _, next := range export.imports {
		if !visited[next] {
			visited[next] = true
			walk(next)
		}
	}
	return out
}

func dedupeMethodSets(specs []MethodSetSpec) []MethodSetSpec {
	seen := make(map[*ast.MethodsDefinition]struct{}, len(specs))
	out := specs[:0]
	for _, spec := range specs {
		if spec.Definition != nil {
			if _, dup := seen[spec.Definition]; dup {
				continue
			}
			seen[spec.Definition] = struct{}{}
		}
		out = append(out, spec)
	}
	return out
}

// publicMethodSetView removes private methods. It reports false when nothing
// public remains.
func publicMethodSetView(spec MethodSetSpec) (MethodSetSpec, bool) {
	private := make(map[*ast.FunctionDefinition]bool)
	if spec.Definition != nil {
		for _, fn := range spec.Definition.Definitions {
			if fn != nil && fn.IsPrivate {
				private[fn] = true
			}
		}
	}
	if len(private) == 0 {
		return spec, true
	}
	isPrivate := func(fn FunctionType) bool {
		return fn.Definition != nil && private[fn.Definition]
	}
	methods := make(map[string]FunctionType, len(spec.Methods))
	overloads := make(map[string][]MethodOverloadSpec, len(spec.Overloads))
	for name, list := range spec.Overloads {
		var kept []MethodOverloadSpec
		for _, overload := range list {
			if !isPrivate(overload.Function) {
				kept = append(kept, overload)
			}
		}
		if len(kept) > 0 {
			overloads[name] = kept
		}
	}
	for name, fn := range spec.Methods {
		if !isPrivate(fn) {
			methods[name] = fn
		} else if kept := overloads[name]; len(kept) > 0 {
			methods[name] = kept[0].Function
		}
	}
	if len(methods) == 0 && len(overloads) == 0 {
		return MethodSetSpec{}, false
	}
	spec.Methods = methods
	spec.Overloads = overloads
	return spec, true
}

// blockImportBinder resolves imports that appear inside functions or blocks
// using the same rules as package-level imports.
func (pc *ProgramChecker) blockImportBinder(currentPackage string, localTypes map[string]struct{}) func(*Environment, *ast.ImportStatement) ([]ImplementationSpec, []MethodSetSpec, []Diagnostic) {
	return func(env *Environment, imp *ast.ImportStatement) ([]ImplementationSpec, []MethodSetSpec, []Diagnostic) {
		scope, impls, methods, diags := pc.buildPrelude([]*ast.ImportStatement{imp}, currentPackage, nil)
		methods = excludeShadowedMethodSets(methods, currentPackage, localTypes)
		if scope != nil && env != nil {
			scope.ForEach(func(name string, typ Type) {
				env.Define(name, typ)
				if scope.isTypeNamespace(name) {
					env.typeNamespaces[name] = true
				}
			})
		}
		return impls, methods, diags
	}
}
