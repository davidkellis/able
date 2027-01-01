package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Every type except void and nil may implement Error (spec 10, 11). A struct's
// class is an Error itself. A value of another type, such as a String, an Array
// or a union, becomes one in a view, as it does for other interfaces: its
// implementation is kept as one of the kernel's NamedError, and the view of
// that interface is an Error too.

// valueErrorImpls says that the program has such an implementation.
var valueErrorImpls bool

// errorsView says that an Error may view a value of another type: the program
// or, for an open value, loaded code has such an implementation.
func (g *gen) errorsView() bool { return valueErrorImpls || g.openErrorPattern }

// valueErrorTarget reports whether an implementation of Error is for a type
// whose values have no class of their own.
func valueErrorTarget(target ast.TypeExpression, generic bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if applied, ok := target.(*ast.GenericTypeExpression); ok && generic {
		name, named := typeNameOf(applied.Base)
		template := namedStructTemplate(name)
		return named && (template == nil || template.kernelKind == kindArray) && namedErrorInterface() != nil
	}
	if generic {
		return false
	}
	typ, err := resolveTypeEnv(target, structs, ifaces, nil)
	return err == nil && typ.kind != kindStruct && typ.kind != kindInterface && namedErrorInterface() != nil
}

// valueErrorParts are the implementations of Error that implementations of an
// interface built on Error contain, for such types. A separate one of the
// package serves instead (spec 10.2.2).
func valueErrorParts(module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) []ast.Statement {
	var parts []ast.Statement
	written := map[string]bool{}
	for _, stmt := range module.Body {
		impl, ok := stmt.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || impl.ImplName != nil {
			continue
		}
		iface := ifaceNamed(impl.InterfaceName.Name, ifaces, structs)
		if iface != nil && iface.className == errorClass {
			written[ast.TypeLabel(impl.TargetType)] = true
		} else if part := errorPart(impl, iface, structs, ifaces); part != nil && valueErrorTarget(part.TargetType, len(part.GenericParams) > 0, structs, ifaces) {
			parts = append(parts, part)
		}
	}
	return slices.DeleteFunc(parts, func(stmt ast.Statement) bool {
		return written[ast.TypeLabel(stmt.(*ast.ImplementationDefinition).TargetType)]
	})
}

// valueError reports a type whose values become an Error in a view.
func valueError(typ valType, structs map[string]*structLayout) bool {
	evidenceReads++
	if !valueErrorImpls {
		return false
	}
	switch typ.kind {
	case kindStruct, kindInterface, kindVoid, kindUnit, kindNil, kindNever, kindFieldValue, kindDyn, kindResult:
		return false
	}
	iface := namedErrorInterface()
	if !typeImplementsClass(typ, iface.className, structs) {
		return false
	}
	selected, err := selectTypeInterfaceImplementation(typ, iface, structs)
	return err != nil || selected.implementation == nil || selected.implementation.definition == nil || selected.implementation.definition.ImplName == nil
}

// isError reports a type whose values are errors: implementsErrorType, or
// valueError.
func isError(typ valType, structs map[string]*structLayout) bool {
	return implementsErrorType(typ, structs) || valueError(typ, structs)
}

// emitAsError turns the value on the stack, of a type that isError, into an
// object that implements Error.
func (g *gen) emitAsError(typ valType, at ast.Node) error {
	switch {
	case extendsError(typ):
		g.emitErrorOfView()
	case valueError(typ, g.structs):
		return g.emitInterfaceView(typ, valType{kind: kindInterface, class: namedErrorClass()}, at)
	}
	return nil
}

// emitErrorPattern matches `e: Error` against a value that is an error as a
// whole.
func (g *gen) emitErrorPattern(p *ast.TypedPattern, subject valType, miss string, load func()) error {
	converted, planned := g.typedConversions[p]
	if !planned {
		return g.fail(p, "typed pattern conversion was not planned")
	}
	load()
	if err := g.emitAsError(subject, p); err != nil {
		return err
	}
	g.store(converted.slot, errorType())
	return g.emitPatternOn(p.Pattern, errorType(), miss, func() { g.load(converted.slot, errorType()) })
}

// emitValueOfError leaves the value of type want that an Error is or views, or
// jumps to miss.
func (g *gen) emitValueOfError(want valType, miss string, load func()) {
	load()
	g.testErrorHolds(want)
	g.a.ifBranch(0x99, miss)
	load()
	g.takeFromError(want)
}

// testErrorHolds replaces the Error on the stack with whether it is or views a
// value of type want.
func (g *gen) testErrorHolds(want valType) {
	if !g.errorsView() {
		g.a.instanceof(want.class)
		return
	}
	if want.kind == kindStruct {
		g.emitHeldByError()
		g.a.instanceof(want.class)
		return
	}
	g.a.ldcString(typeIdentity(want))
	g.a.invoke(0xb8, "able/prog/Identity", "holds", "(Ljava/lang/Object;Ljava/lang/String;)Z", false)
}

// takeFromError replaces the Error on the stack with the value of type want
// that testErrorHolds found.
func (g *gen) takeFromError(want valType) {
	if g.errorsView() {
		g.emitHeldByError()
	}
	g.unbox(want)
}

// emitHeldByError turns the Error on the stack into the object it is or views.
func (g *gen) emitHeldByError() {
	g.a.invoke(0xb8, "able/prog/Identity", "held", "(Ljava/lang/Object;)Ljava/lang/Object;", false)
}

// valueErrorAttempts are the types whose open values become the Error that want
// asks for.
func (g *gen) valueErrorAttempts(want valType) []projectionAttempt {
	if !valueErrorImpls || !slices.ContainsFunc(patternAlternatives(want), func(target valType) bool { return target.same(errorType()) }) {
		return nil
	}
	attempt := projectionAttempt{target: errorType(), viewed: true}
	types := fieldPatternPrimitives()
	for _, layout := range allImplementationLayouts(g.structs) {
		types = append(types, layoutSelfType(layout))
	}
	seen := map[string]bool{}
	for _, typ := range types {
		// An open value has the type of the union's member that it is.
		if typ.kind == kindUnion || typ.kind == kindOption || seen[typeKey(typ)] || !valueError(typ, g.structs) {
			continue
		}
		seen[typeKey(typ)] = true
		attempt.actuals = append(attempt.actuals, typ)
	}
	return []projectionAttempt{attempt}
}
