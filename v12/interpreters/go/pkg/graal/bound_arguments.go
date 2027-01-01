package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// bindThroughBounds completes the type arguments of a call that only its
// bounds mention (spec 7.1.4): `C: Source V` gives V where C is a `Source` in
// one way only. The checker reports what stays open.
func (g *gen) bindThroughBounds(tmpl *fnSig, args []ast.Expression, bound map[string]valType, params map[string]bool) bool {
	bounds := tmpl.openBounds(bound, params)
	changed := false
	for progress := len(bounds) != 0; progress; { // one bound may complete the subject of another
		progress = false
		for _, open := range bounds {
			if value, known := bound[open.subject]; known && g.bindThroughBound(tmpl, args, open.constraint, value, bound, params) {
				progress, changed = true, true
			}
		}
	}
	return changed
}

type openBound struct {
	subject    string
	constraint *ast.InterfaceConstraint
}

// openBounds lists the bounds of the callee that mention an open parameter.
func (tmpl *fnSig) openBounds(bound map[string]valType, params map[string]bool) []openBound {
	return slices.DeleteFunc(tmpl.bounds(), func(b openBound) bool {
		return !mentionsOpenParameter(b.constraint.InterfaceType, bound, params)
	})
}

// bounds lists the bounds of the callee's type parameters.
func (tmpl *fnSig) bounds() []openBound {
	var found []openBound
	add := func(subject string, constraints []*ast.InterfaceConstraint) {
		for _, constraint := range constraints {
			if constraint != nil {
				found = append(found, openBound{subject, constraint})
			}
		}
	}
	for _, name := range tmpl.typeParams {
		add(name, tmpl.dependentBounds[name])
	}
	if tmpl.fn == nil || len(tmpl.dependentBounds) != 0 {
		return found
	}
	for _, parameter := range tmpl.fn.GenericParams {
		if parameter != nil && parameter.Name != nil {
			add(parameter.Name.Name, parameter.Constraints)
		}
	}
	for _, clause := range tmpl.fn.WhereClause {
		if clause != nil {
			if name, ok := typeNameOf(clause.TypeParam); ok {
				add(name, clause.Constraints)
			}
		}
	}
	return found
}

func (g *gen) bindThroughBound(tmpl *fnSig, args []ast.Expression, constraint *ast.InterfaceConstraint, value valType, bound map[string]valType, params map[string]bool) bool {
	if !mentionsOpenParameter(constraint.InterfaceType, bound, params) {
		return false
	}
	structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
	defer leave()
	family, bind := boundPattern(constraint.InterfaceType, params, structs, ifaces, 0)
	if family == nil {
		return false
	}
	var solutions []map[string]valType
	for _, application := range g.interfaceApplications(family, value) {
		candidate := copyEnv(bound)
		if bind(application, candidate) && !slices.ContainsFunc(solutions, func(other map[string]valType) bool { return sameBindings(other, candidate) }) {
			solutions = append(solutions, candidate)
		}
	}
	if len(solutions) > 1 {
		solutions = slices.DeleteFunc(solutions, func(candidate map[string]valType) bool { return !g.literalsFit(tmpl, args, bound, candidate) })
	}
	if len(solutions) != 1 {
		return false
	}
	for name, typ := range solutions[0] {
		bound[name] = typ
	}
	return true
}

// literalsFit reports whether the arguments that are literals without a type of
// their own can have the types that found gives their parameters: of a `Codec
// String` and a `Codec (Array i64)`, `put(c, [1, 2])` means the second.
func (g *gen) literalsFit(tmpl *fnSig, args []ast.Expression, bound, found map[string]valType) bool {
	decided := false
	for i, arg := range args {
		if i >= len(tmpl.fn.Params) {
			continue
		}
		param := paramTypeExpr(tmpl.fn.Params[i])
		if lambda, ok := arg.(*ast.LambdaExpression); ok && lambda.ReturnType == nil {
			if function, callable := param.(*ast.FunctionTypeExpression); callable { // `{ => [3] }`
				if result := resultExpression(lambda.Body); result != nil && openCollection(result) {
					arg, param = result, function.ReturnType
				}
			}
		}
		if !openCollection(arg) && !untypedNumber(arg) {
			continue
		}
		name, _ := typeNameOf(param)
		want, ok := found[name]
		if _, known := bound[name]; !ok || known {
			continue
		}
		if untypedNumber(arg) && !(want.numeric() && g.openLiteralFits(arg, want)) || !untypedNumber(arg) && !g.literalTakes(arg, want) {
			return false
		}
		decided = true
	}
	return decided
}

// boundPattern resolves the interface that a bound names, also through an
// alias (`type Src V = Source V`), with a function that binds the parameters
// in its arguments.
func boundPattern(expr ast.TypeExpression, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, depth int) (*ifaceLayout, func([]valType, map[string]valType) bool) {
	applied, ok := expr.(*ast.GenericTypeExpression)
	if !ok || depth > 8 {
		return nil, nil
	}
	name, _ := typeNameOf(applied.Base)
	if family := ifaces[name]; family != nil {
		if family.template != nil {
			family = family.template
		}
		return family, func(args []valType, bound map[string]valType) bool {
			return bindTypeList(applied.Arguments, args, bound, params, structs, ifaces)
		}
	}
	alias := aliasTemplates[name]
	if alias == nil || len(alias.params) != len(applied.Arguments) {
		return nil, nil
	}
	previous := currentTypes()
	defer previous.activate()
	localStructs, localIfaces := structs, ifaces
	if alias.home != nil {
		alias.home.types.activate()
		localStructs, localIfaces = alias.home.structs, alias.home.ifaces
	}
	locals := map[string]bool{}
	for _, param := range alias.params {
		locals[param] = true
	}
	family, bind := boundPattern(alias.target, locals, localStructs, localIfaces, depth+1)
	if family == nil {
		return nil, nil
	}
	return family, func(args []valType, bound map[string]valType) bool {
		local := map[string]valType{}
		if !bind(args, local) {
			return false
		}
		for i, param := range alias.params {
			if typ, ok := local[param]; ok && bindTypeExpr(applied.Arguments[i], typ, bound, params, structs, ifaces, nil) != nil {
				return false
			}
		}
		return true
	}
}

func mentionsOpenParameter(typ ast.TypeExpression, bound map[string]valType, params map[string]bool) bool {
	open := false
	ast.Walk(typ, func(node ast.Node) bool {
		if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil && params[simple.Name.Name] {
			_, known := bound[simple.Name.Name]
			open = open || !known
		}
		return !open
	})
	return open
}

func bindTypeList(patterns []ast.TypeExpression, args []valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if len(patterns) != len(args) {
		return false
	}
	for i, pattern := range patterns {
		if bindTypeExpr(pattern, args[i], bound, params, structs, ifaces, nil) != nil {
			return false
		}
	}
	return true
}

func sameBindings(a, b map[string]valType) bool {
	if len(a) != len(b) {
		return false
	}
	for name, typ := range a {
		if other, ok := b[name]; !ok || !typ.same(other) {
			return false
		}
	}
	return true
}

// interfaceApplications lists the arguments with which value has the
// interface family: by the evidence it carries, as an interface value, or by
// its visible implementations.
func (g *gen) interfaceApplications(family *ifaceLayout, value valType) [][]valType {
	var found [][]valType
	add := func(iface *ifaceLayout) {
		for _, provided := range interfaceAndBases(iface, nil) {
			owner := provided
			if owner.template != nil {
				owner = owner.template
			}
			if owner != family && (owner.origin == nil || owner.origin != family) || len(provided.args) == 0 {
				continue
			}
			known := false
			for _, args := range found {
				known = known || sameTypeList(args, provided.args)
			}
			if !known {
				found = append(found, provided.args)
			}
		}
	}
	for _, dictionary := range value.dictionaries {
		add(dictionary)
	}
	if value.kind == kindInterface {
		if iface, err := interfaceValueLayout(value, g.structs, g.ifaces); err == nil {
			add(iface)
		}
	}
	if len(found) == 0 && value.kind != kindInterface {
		for _, layout := range implementationLayoutsFor(value, g.structs) {
			for _, impl := range layout.methodImpls {
				if dictionaryAllows(value, impl.iface) {
					add(impl.iface)
				}
			}
			for _, impl := range layout.genericImpls {
				via := impl.via
				if via == nil {
					via = impl.method.owner
				}
				if via != nil && dictionaryAllows(value, via) {
					add(via)
				}
			}
		}
	}
	if len(found) == 0 {
		// Arrays, iterators and bridges between interfaces.
		if args := implementedInterfaceArguments(family.name, value, g.structs, map[string]*ifaceLayout{family.name: family}); args != nil {
			found = append(found, args)
		}
	}
	return found
}
