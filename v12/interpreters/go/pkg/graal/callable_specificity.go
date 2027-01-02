package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

type callableShape struct {
	wild             bool
	applied          bool // of a constructor parameter, `F i32`: children are its open places
	variable         string
	constructor      string
	children         []callableShape
	concrete         *valType
	applicationArity int
	requires         map[string]bool
}

func concreteCallableShapes(params []valType) []callableShape {
	shapes := make([]callableShape, len(params))
	for i := range params {
		typ := params[i]
		shapes[i].concrete = &typ
	}
	return shapes
}

func shapeVariables(names []string, constraints map[string][]string) map[string]callableShape {
	variables := map[string]callableShape{}
	for _, name := range names {
		requires := map[string]bool{}
		for _, class := range constraints[name] {
			requires[class] = true
		}
		variables[name] = callableShape{wild: true, variable: name, requires: requires}
	}
	return variables
}

func functionCallableShapes(fn *fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) []callableShape {
	previous := currentTypes()
	defer previous.activate()
	if fn.home != nil {
		fn.home.types.activate()
		structs, ifaces = fn.home.structs, fn.home.ifaces
	}
	variables := shapeVariables(fn.typeParams, fn.constraints)
	return parameterCallableShapes(fn.fn.Params, variables, structs, ifaces)
}

func methodCallableShapes(method *methodTarget, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]callableShape, bool) {
	ownerBound, _ := method.receiverBindings(bound["Self"])
	ownerNames, ownerConstraints := methodScopeShapeRequirements(method.ownerParams, method.where, ownerBound, structs, ifaces)
	names, constraints := methodScopeShapeRequirements(method.fn.GenericParams, method.fn.WhereClause, bound, structs, ifaces)
	methodNames := map[string]bool{}
	for _, name := range names {
		methodNames[name] = true
	}
	for name, classes := range constraints {
		if !methodNames[name] {
			ownerConstraints[name] = append(ownerConstraints[name], classes...)
		}
	}
	variables := shapeVariables(ownerNames, ownerConstraints)
	self := typeCallableShape(method.target, variables, structs, ifaces, 0)
	for name, shape := range shapeVariables(names, constraints) {
		variables[name] = shape
	}
	variables["Self"] = self
	if constructor := bound["Self"].constructor; constructor != nil {
		shape := variables["Self"]
		shape.applicationArity = constructor.arity
		variables["Self"] = shape
	}
	return parameterCallableShapes(method.fn.Params, variables, structs, ifaces), len(ownerNames)+len(names) != 0
}

func methodScopeShapeRequirements(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]string, map[string][]string) {
	var names []string
	constraints := map[string][]string{}
	for _, parameter := range parameters {
		names = append(names, parameter.Name.Name)
		for _, constraint := range parameter.Constraints {
			if class, err := constraintClass(constraint, structs, ifaces, bound); err == nil {
				constraints[parameter.Name.Name] = append(constraints[parameter.Name.Name], class)
			}
		}
	}
	known := []string{"Self"}
	for name := range bound {
		known = append(known, name)
	}
	_ = addWhereConstraints(where, known, constraints, structs, ifaces, bound)
	return names, constraints
}

func parameterCallableShapes(params []*ast.FunctionParameter, variables map[string]callableShape, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) []callableShape {
	shapes := make([]callableShape, len(params))
	for i, parameter := range params {
		shapes[i] = typeCallableShape(paramTypeExpr(parameter), variables, structs, ifaces, 0)
	}
	return shapes
}

func typeCallableShape(expr ast.TypeExpression, variables map[string]callableShape, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, depth int) callableShape {
	if expr == nil || depth > 64 {
		return callableShape{}
	}
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
		name := simple.Name.Name
		if shape, ok := variables[name]; ok {
			return shape
		}
		if target := typeAliases[name]; target != nil {
			previous := currentTypes()
			defer previous.activate()
			if home := aliasHomes[name]; home != nil {
				home.types.activate()
				structs, ifaces = home.structs, home.ifaces
			}
			return typeCallableShape(target, variables, structs, ifaces, depth+1)
		}
	}
	shape := callableShape{}
	child := func(expr ast.TypeExpression) callableShape {
		return typeCallableShape(expr, variables, structs, ifaces, depth+1)
	}
	switch applied := expr.(type) {
	case *ast.GenericTypeExpression:
		name, ok := typeNameOf(applied.Base)
		if !ok {
			return shape
		}
		if self, ok := variables[name]; ok && self.applicationArity > 0 && len(applied.Arguments) == self.applicationArity && len(self.children) >= self.applicationArity {
			shape = self
			shape.concrete = nil
			shape.children = append([]callableShape(nil), self.children[:len(self.children)-self.applicationArity]...)
			for _, arg := range applied.Arguments {
				shape.children = append(shape.children, child(arg))
			}
			return shape
		}
		if parameter, ok := variables[name]; ok && parameter.wild {
			shape.applied = true
			for _, arg := range applied.Arguments {
				shape.children = append(shape.children, child(arg))
			}
			return shape
		}
		if alias := aliasTemplates[name]; alias != nil && len(alias.params) == len(applied.Arguments) {
			bound := map[string]callableShape{}
			for i, parameter := range alias.params {
				bound[parameter] = child(applied.Arguments[i])
			}
			previous := currentTypes()
			defer previous.activate()
			if alias.home != nil {
				alias.home.types.activate()
				structs, ifaces = alias.home.structs, alias.home.ifaces
			}
			return typeCallableShape(alias.target, bound, structs, ifaces, depth+1)
		}
		shape.constructor = "kernel:" + name
		if template := structTemplates[name]; template != nil {
			shape.constructor = "struct:" + template.prefix + ":" + template.name
			if template.kernelKind == kindArray {
				shape.constructor = "kernel:Array"
			}
		} else if template := unionTemplates[name]; template != nil {
			shape.constructor = "union:" + template.prefix + ":" + template.name
		} else if template := ifaces[name]; template != nil {
			shape.constructor = "interface:" + template.idPrefix + ":" + template.name
		}
		for _, arg := range applied.Arguments {
			shape.children = append(shape.children, child(arg))
		}
	case *ast.FunctionTypeExpression:
		shape.constructor = "function"
		for _, param := range applied.ParamTypes {
			shape.children = append(shape.children, child(param))
		}
		shape.children = append(shape.children, child(applied.ReturnType))
	case *ast.NullableTypeExpression:
		shape.constructor, shape.children = "option", []callableShape{child(applied.InnerType)}
	case *ast.ResultTypeExpression:
		shape.constructor, shape.children = "result", []callableShape{child(applied.InnerType)}
	case *ast.UnionTypeExpression:
		shape.constructor = "union"
		for _, member := range applied.Members {
			shape.children = append(shape.children, child(member))
		}
	}
	if typ, err := resolveTypeEnv(expr, structs, ifaces, nil); err == nil {
		shape.concrete = &typ
	}
	return shape
}

// A narrower shape must be at least as specific at every argument position.
// Summing scores would incorrectly order incomparable mixed signatures.
func callableShapeContains(a, b callableShape, structs map[string]*structLayout) bool {
	if b.wild {
		if !a.wild {
			return true
		}
		for class := range b.requires {
			if !a.requires[class] {
				return false
			}
		}
		return true
	}
	if a.wild {
		return false
	}
	if b.applied {
		open := len(a.children) - len(b.children)
		if a.constructor == "" && !a.applied || open < 0 {
			return false
		}
		for i := range b.children {
			if !callableShapeContains(a.children[open+i], b.children[i], structs) {
				return false
			}
		}
		return true
	}
	if a.applied {
		return false
	}
	if b.concrete != nil && b.concrete.kind == kindVoid {
		// A void parameter discards an argument of any type.
		return true
	}
	if a.concrete != nil && b.concrete != nil {
		return assignableType(*a.concrete, *b.concrete, structs)
	}
	if a.constructor == "" || a.constructor != b.constructor || len(a.children) != len(b.children) {
		return false
	}
	for i := range a.children {
		if !callableShapeContains(a.children[i], b.children[i], structs) {
			return false
		}
	}
	return true
}

func (g *gen) callableMoreSpecific(a, b *callableCandidate) bool {
	if len(a.params) != len(b.params) {
		// Both accept the call, so the longer one fills in an omitted `?T`
		// (spec 7.4.1): the exact arity is the closer match (spec 9.4).
		return len(a.params) < len(b.params)
	}
	if g.exactOverConverting(a, b) {
		return true
	}
	if g.exactOverConverting(b, a) {
		return false
	}
	if a.generic != b.generic {
		return !a.generic
	}
	if len(a.patterns) != len(b.patterns) {
		return false
	}
	if a.bound != nil && b.bound != nil && sameMethodInterface(a.bound.method.owner, b.bound.method.owner) &&
		implementationMoreSpecific(a.bound.iface, b.bound.iface) {
		return true // `impl Functor for Bx` over a default inherited by `impl Monad for Opt T`
	}
	if a.bound != nil && b.bound != nil && redeclaresMethod(a, b) {
		return true
	}
	strict := false
	for i := range a.patterns {
		if !callableShapeContains(a.patterns[i], b.patterns[i], g.structs) {
			return false
		}
		strict = strict || !callableShapeContains(b.patterns[i], a.patterns[i], g.structs)
	}
	if strict {
		return true
	}
	if a.inherent && b.bound != nil && len(a.params) == len(b.params) {
		for i := range a.params {
			if !a.params[i].same(b.params[i]) {
				return false
			}
		}
		return true
	}
	return false
}

// exactOverConverting reports a callable for the type of the first argument, or
// of the receiver, beside one that it must be converted for: by joining a union
// or becoming an interface value (spec 9.4). `Box T` as the first parameter is
// Box i64 itself for such a receiver, so its type parameter does not make it
// the looser one; a bare T and a blanket `impl I for T` are for no type.
func (g *gen) exactOverConverting(exact, other *callableCandidate) bool {
	if exact.field != nil || other.field != nil || len(exact.patterns) == 0 || exact.patterns[0].wild || len(exact.params) != len(other.params) {
		return false
	}
	for i := range exact.params {
		if !g.assignable(exact.params[i], other.params[i]) {
			return false
		}
	}
	return !g.assignable(other.params[0], exact.params[0])
}

// defaultLiteralCandidates keeps the candidates that accept every unsuffixed
// literal argument at its default type, if there are any: a literal adopts a
// parameter's type only where all candidates agree on it (spec 7.7), so
// `f(3)` never selects `f(u8)` over `f(i32)` or `f(i64)`.
func (g *gen) defaultLiteralCandidates(candidates []*callableCandidate) []*callableCandidate {
	if len(candidates) < 2 {
		return candidates
	}
	hint, hinted := g.hint, g.hinted
	g.hint, g.hinted = valType{}, false
	defer func() { g.hint, g.hinted = hint, hinted }()
	defaults := map[ast.Expression]valType{}
	var kept []*callableCandidate
candidates:
	for _, candidate := range candidates {
		offset := len(candidate.params) - len(candidate.arguments)
		for i, arg := range candidate.arguments {
			if offset < 0 || !typechecker.LiteralArgument(arg) {
				continue
			}
			typ, known := defaults[arg]
			if !known {
				if inferred, err := g.inferType(arg); err == nil {
					typ = inferred
				}
				defaults[arg] = typ
			}
			if typ.kind != kindVoid && !g.assignable(typ, candidate.params[offset+i]) {
				continue candidates
			}
		}
		kept = append(kept, candidate)
	}
	if len(kept) == 0 {
		return candidates
	}
	return kept
}

func (g *gen) mostSpecificCallable(candidates []*callableCandidate) (*callableCandidate, bool) {
	candidates = g.defaultLiteralCandidates(candidates)
	selected, ambiguous := g.undominatedCallable(candidates)
	if ambiguous {
		if closer := g.closerLambdaFits(candidates); len(closer) != 0 && len(closer) != len(candidates) {
			return g.undominatedCallable(closer)
		}
	}
	return selected, ambiguous
}

func (g *gen) undominatedCallable(candidates []*callableCandidate) (*callableCandidate, bool) {
	var selected *callableCandidate
	for i, candidate := range candidates {
		dominated := false
		for j, other := range candidates {
			if i != j && g.callableMoreSpecific(other, candidate) {
				dominated = true
				break
			}
		}
		if !dominated {
			if selected != nil {
				if sameBoundCallableTarget(selected, candidate) {
					continue
				}
				return nil, true
			}
			selected = candidate
		}
	}
	return selected, false
}

func (g *gen) selectCallable(candidates []*callableCandidate, names ...string) (*callableCandidate, error) {
	selected, ambiguous := g.mostSpecificCallable(candidates)
	if ambiguous {
		selected = g.nearestCallable(candidates, names...)
		if selected == nil {
			return nil, g.ambiguousCallable(candidates, nil)
		}
	}
	if selected != nil && selected.sig != nil {
		ret, err := g.functionReturn(selected.sig)
		if err != nil {
			return nil, err
		}
		selected.ret = ret
	}
	return selected, nil
}

// sameMethodInterface reports methods of one interface. A constructor
// interface's arguments follow from the implementing type, so `Functor` for
// `Bx i32` and for `Opt (Bx i32)` are one interface; other generic interfaces
// with different arguments are not.
// redeclaresMethod reports a method that a derived interface declares again
// (`Eq.eq` over `PartialEq.eq`): for a value with implementations of both,
// the derived declaration is the method.
func redeclaresMethod(derived, base *callableCandidate) bool {
	a, b := derived.bound.iface, base.bound.iface
	if a == nil || b == nil || a.className == b.className || !interfaceProvides(a, b.className) || len(derived.params) != len(base.params) {
		return false
	}
	for i := range derived.params {
		if !derived.params[i].same(base.params[i]) {
			return false
		}
	}
	return true
}

func sameMethodInterface(a, b *ifaceLayout) bool {
	if a == nil || b == nil {
		return false
	}
	if a.className == b.className {
		return true
	}
	_, holes := interfaceConstructor(a)
	return holes > 0 && a.template != nil && a.template == b.template
}
