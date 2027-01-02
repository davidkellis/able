package typechecker

import (
	"fmt"
	"regexp"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Types from later use (spec §5.1.2). An unannotated `name := Expr` whose
// type leaves type arguments undetermined (`Array.new()`, `HashMap.new()`,
// `[]`, `#{}`) takes them from later uses of name: a method call on it,
// passing it where a concrete type is expected, assigning it to a typed
// binding or returning it. The first determining use narrows the binding, so
// a later disagreeing use is an ordinary type mismatch. A binding that no use
// determines is reported when its function (or lambda) has been checked.

type pendingLocal struct {
	name     string
	env      *Environment
	node     ast.Node
	declared Type
	resolved bool
	reported bool // the value has errors of its own; its open type follows from them
	// deferred is the checker's deferredDepth at the declaration: uses inside a
	// lambda or spawn body nested in the declaring one count only if no other
	// use decides, which the next check of the module knows (later_types.go).
	deferred      int
	inDeferred    bool // such a use was seen
	countDeferred bool
	// weak holds a type determined only by untyped numeric literals
	// (`bytes.push(0xC0)`); a later use may still choose the numeric types.
	weak Type
	// openNumbers says that such a literal gave a part of a type of which others
	// were open.
	openNumbers bool
	using       *deferredUsing // later_use_using.go
	// literal is the collection literal of unsuffixed numbers that declares the
	// local. Its default type is weak from the start.
	literal ast.Expression
}

// openDeclaration returns the name that decl declares if its value leaves type
// arguments undetermined. values are the open values noted before the value was
// checked.
func (c *Checker) openDeclaration(env *Environment, decl *ast.AssignmentExpression, typ Type, values int) (*ast.Identifier, bool) {
	ident, ok := decl.Left.(*ast.Identifier)
	if !ok || ident == nil || ident.Name == "" || ident.Name == "_" || !c.typeUndetermined(typ) && !c.openLambdaResult(typ) || !c.undeterminedConstructor(decl.Right) && !c.openValueReaches(values, decl.Right) {
		return nil, false
	}
	// An undefined owner (`Array` without its import) is already reported.
	if call, isCall := decl.Right.(*ast.FunctionCall); isCall && env != nil {
		if owner, constructor := constructorOwner(call); constructor {
			owned, defined := env.Lookup(owner.Name)
			if !defined || isUnknownType(owned) { // an open type (`dynimport p.{W}`) gives open values
				return nil, false
			}
		}
	}
	return ident, true
}

// notePendingLocal records a declaration whose type is still undetermined.
func (c *Checker) notePendingLocal(env *Environment, decl *ast.AssignmentExpression, typ Type, values int) bool {
	ident, open := c.openDeclaration(env, decl, typ, values)
	if !open {
		return false
	}
	if known := c.decidedLocal(ident); known != nil && env.Assign(ident.Name, known) {
		if c.laterUseTypes != nil {
			c.laterUseTypes[ident] = known
		}
		c.pendingLocals = append(c.pendingLocals, pendingLocal{name: ident.Name, env: env, node: ident, declared: typ, deferred: c.deferredDepth, resolved: true})
		return true
	}
	c.pendingLocals = append(c.pendingLocals, pendingLocal{name: ident.Name, env: env, node: ident, declared: typ, deferred: c.deferredDepth, countDeferred: c.countsDeferredUses(ident)})
	return true
}

// noteOpenLiteralLocal records `name := [1, 2]`, whose number types a later use
// may still choose (spec 5.1.2).
func (c *Checker) noteOpenLiteralLocal(env *Environment, decl *ast.AssignmentExpression, typ Type) {
	ident, ok := decl.Left.(*ast.Identifier)
	if ok && ident.Name != "_" && openCollection(decl.Right) && !c.typeUndetermined(typ) {
		c.pendingLocals = append(c.pendingLocals, pendingLocal{name: ident.Name, env: env, node: ident,
			declared: typ, weak: typ, literal: decl.Right, deferred: c.deferredDepth})
	}
}

// noteOpenLiteralArgument remembers that an argument names such a local.
func (c *Checker) noteOpenLiteralArgument(env *Environment, arg ast.Expression) {
	ident, ok := arg.(*ast.Identifier)
	if !ok {
		return
	}
	delete(c.openLiteralLocals, ident)
	if pending, _ := c.pendingLocalRecord(env, ident.Name); pending != nil && pending.literal != nil {
		if c.openLiteralLocals == nil {
			c.openLiteralLocals = map[*ast.Identifier]ast.Expression{}
		}
		c.openLiteralLocals[ident] = pending.literal
	}
}

// undeterminedConstructor reports initializers that can leave type arguments
// for later uses: empty array/map literals and constructor calls on a type
// (`Array.new()`, `HashMap.with_capacity(n)`, `List.empty()`), and calls of a
// generic function whose arguments do not fix its result (`mk()`).
func (c *Checker) undeterminedConstructor(expr ast.Expression) bool {
	switch e := expr.(type) {
	case *ast.ArrayLiteral:
		return len(e.Elements) == 0
	case *ast.MapLiteral:
		return len(e.Elements) == 0
	case *ast.FunctionCall:
		if _, constructor := constructorOwner(e); !constructor || len(e.TypeArguments) != 0 {
			return c.leavesResultOpen(e)
		}
		// Only empty constructors (`new()`, `with_capacity(n)`, `empty()`):
		// arguments that could determine the type rule the call out.
		for _, arg := range e.Arguments {
			typ, _ := c.infer.get(arg)
			if _, isInt := typ.(IntegerType); !isInt {
				return c.leavesResultOpen(e)
			}
		}
		return true
	}
	return false
}

func constructorOwner(call *ast.FunctionCall) (*ast.Identifier, bool) {
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, false
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok || owner.Name == "" || owner.Name[0] < 'A' || owner.Name[0] > 'Z' {
		return nil, false
	}
	return owner, true
}

// leavesResultOpen reports a checked generic call whose result mentions a type
// parameter that inference did not fix, though every argument's type is known.
func (c *Checker) leavesResultOpen(call *ast.FunctionCall) bool {
	callee, _ := c.infer.get(call.Callee)
	fn, ok := callee.(FunctionType)
	if !ok || len(fn.TypeParams) == 0 || fn.Return == nil {
		return false
	}
	for _, arg := range call.Arguments {
		if typ, known := c.infer.get(arg); !known || typeMentionsUnknown(typ) || containsUnknownType(typ) {
			return false
		}
	}
	open := map[string]bool{}
	for i, param := range sourceCallTypeParameters(fn) {
		if i < len(call.TypeArguments) {
			if _, wildcard := call.TypeArguments[i].(*ast.WildcardTypeExpression); !wildcard {
				continue
			}
		}
		open[param.Name] = true
	}
	return typeMentionsParameters(fn.Return, open)
}

// typeUndetermined reports a type that still leaves arguments open: an
// unknown, or a type parameter that is not in scope here (a constructor's own
// parameter, as in `Array.new()`).
func (c *Checker) typeUndetermined(t Type) bool {
	if typeMentionsUnknown(t) {
		return true
	}
	free := false
	var walk func(Type)
	walk = func(t Type) {
		if free {
			return
		}
		switch v := t.(type) {
		case UnknownType:
			free = true
		case TypeParameterType:
			free = !c.typeParamInScope(v.ParameterName)
		case AppliedType:
			for _, arg := range v.Arguments {
				walk(arg)
			}
		case NullableType:
			walk(v.Inner)
		case ArrayType:
			walk(v.Element)
		case MapType:
			walk(v.Key)
			walk(v.Value)
		case StructInstanceType:
			for _, arg := range v.TypeArgs {
				walk(arg)
			}
		case UnionType:
			for _, arg := range v.arguments {
				walk(arg)
			}
		case UnionLiteralType:
			for _, member := range v.Members {
				walk(member)
			}
		case FutureType:
			walk(v.Result)
		case IteratorType:
			walk(v.Element)
		}
	}
	walk(t)
	return free
}

// pendingLocal returns the unresolved pending record for name when env still
// binds it to the declared, undetermined type.
func (c *Checker) pendingLocalRecord(env *Environment, name string) (*pendingLocal, Type) {
	if name == "" || len(c.pendingLocals) == 0 {
		return nil, nil
	}
	typ, ok := env.Lookup(name)
	if !ok {
		return nil, nil
	}
	for i := len(c.pendingLocals) - 1; i >= 0; i-- {
		pending := &c.pendingLocals[i]
		if pending.name != name {
			continue
		}
		if pending.deferred < c.deferredDepth && !pending.resolved {
			pending.inDeferred = true
		}
		if pending.resolved || pending.deferred != c.deferredDepth && !(pending.countDeferred && pending.deferred < c.deferredDepth) || !sameBindingType(pending.declared, typ) && (pending.weak == nil || !sameBindingType(pending.weak, typ)) {
			return nil, nil
		}
		if _, found := pending.env.symbols[name]; found {
			return pending, typ
		}
		return nil, nil
	}
	return nil, nil
}

func sameBindingType(a, b Type) bool {
	return typeName(a) == typeName(b)
}

// narrowLocal replaces the pending binding's type with a determined one. A
// weak narrowing (from untyped literals only) keeps the binding open to a
// later use that differs only in numeric types.
func (c *Checker) narrowLocal(pending *pendingLocal, ident *ast.Identifier, narrowed Type, weak bool) bool {
	if narrowed != nil && c.typeUndetermined(narrowed) {
		c.narrowLocalPartly(pending, ident.Name, narrowed, weak)
		return false
	}
	if narrowed == nil || c.openLambdaResult(narrowed) {
		return false
	}
	weak = weak || pending.openNumbers && pending.weak == nil
	if pending.weak != nil && !sameBindingType(pending.weak, narrowed) && !sameNumericShape(pending.weak, narrowed) {
		return false
	}
	if pending.literal != nil && !sameBindingType(pending.declared, narrowed) && !c.literalCanAdopt(pending.literal, narrowed, true) {
		return false // a number that does not fit keeps the type
	}
	if !pending.env.Assign(ident.Name, narrowed) {
		return false
	}
	if pending.literal != nil && !weak {
		c.adoptNumericLiteralContext(pending.literal, pending.declared, narrowed)
	}
	if weak {
		pending.weak = narrowed
	} else {
		pending.resolved = true
		c.resolveDeferredUsing(pending, narrowed)
	}
	c.infer.set(ident, narrowed)
	if c.laterUseTypes != nil {
		c.laterUseTypes[pending.node] = narrowed
	}
	return true
}

// LaterUseTypes exposes, for the last checked module, the type each
// declaration took from its later uses, keyed by the declared identifier.
func (c *Checker) LaterUseTypes() InferenceMap {
	if c == nil {
		return nil
	}
	return c.laterUseTypes.Clone()
}

var numericTypeName = regexp.MustCompile(`\b(?:[iu](?:8|16|32|64|128)|isize|usize|f32|f64)\b`)

// sameNumericShape reports types that differ only in numeric primitives
// (`Array i32` and `Array u8`), the freedom an untyped literal leaves.
func sameNumericShape(a, b Type) bool {
	return numericTypeName.ReplaceAllString(typeName(a), "N") == numericTypeName.ReplaceAllString(typeName(b), "N")
}

// narrowLocalFromExpected handles a pending local used where a complete type
// is expected: an argument, a typed binding's initializer or a returned value.
func (c *Checker) narrowLocalFromExpected(env *Environment, expr ast.Expression, expected Type) {
	if place := c.openPlaceOf(env, expr); place != nil {
		c.narrowPlace(place, expected, false)
	}
}

// narrowLocalFromAssignment determines a pending local from `name = value`. A
// collection literal of unsuffixed numbers leaves the number types open.
func (c *Checker) narrowLocalFromAssignment(env *Environment, ident *ast.Identifier, value ast.Expression, typ Type) bool {
	pending, _ := c.pendingLocalRecord(env, ident.Name)
	return pending != nil && c.narrowLocal(pending, ident, typeWithoutLiteralMetadata(typ), openCollection(value))
}

// narrowLocalsFromArguments determines the pending locals passed to a generic
// function whose other arguments bind its type parameters (`put(xs, 3)` with
// `put<T>(xs: Array T, x: T)`), and updates the types of the arguments.
func (c *Checker) narrowLocalsFromArguments(env *Environment, args []ast.Expression, types, params []Type) {
	if len(c.pendingLocals) == 0 {
		return
	}
	for i, arg := range args {
		if i >= len(params) || params[i] == nil {
			continue
		}
		if place := c.openPlaceOf(env, arg); place != nil && !isTypeParameter(params[i]) && (place.pending.literal != nil || invariantTypeEquivalent(place.current, params[i])) {
			if c.narrowPlace(place, params[i], false) && place.pending.literal != nil {
				types[i] = params[i]
			}
		}
	}
}

func hasErrors(diags []Diagnostic) bool {
	return slices.ContainsFunc(diags, func(diag Diagnostic) bool { return diag.Severity != SeverityWarning })
}

// undeterminedLocalDiagnostics reports pending locals recorded since mark
// whose type no use determined, and forgets them.
func (c *Checker) undeterminedLocalDiagnostics(mark int) []Diagnostic {
	if mark >= len(c.pendingLocals) {
		return nil
	}
	var diags []Diagnostic
	for i := mark; i < len(c.pendingLocals); i++ {
		pending := &c.pendingLocals[i]
		typ, ok := pending.env.symbols[pending.name]
		if pending.weak != nil {
			c.resolveDeferredUsing(pending, typ)
		}
		if ok && !pending.resolved && pending.literal == nil && c.laterUseTypes != nil && !sameBindingType(pending.declared, typ) && !c.typeUndetermined(typ) {
			c.laterUseTypes[pending.node] = typ // a body checked again at its use decided
		}
		if ok && pending.inDeferred && pending.literal == nil && !c.typeUndetermined(typ) {
			c.decideLocal(pending.node, typ)
		}
		if pending.resolved || pending.reported || pending.weak != nil || !ok || !sameBindingType(pending.declared, typ) {
			continue
		}
		if pending.inDeferred && !pending.countDeferred {
			c.countDeferredUses(pending.node)
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot infer the type of %s from its later uses; annotate it (%s: Type := ...)", pending.name, pending.name),
			Node:    pending.node,
		})
	}
	c.pendingLocals = c.pendingLocals[:mark]
	return diags
}
