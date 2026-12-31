package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Expected types for generic calls (§7.1.4).
//
// Expected interface types: when a call's expected type is an interface
// application `I A…` and the call returns a different nominal `N T…`, the
// single most-specific visible unnamed `impl I B… for N P…` relates them: P is
// matched against the call's return type and B against A.
//
// Widening: arguments bind first. When the result under those bindings does
// not fit the expected type, inference is repeated with the expected type
// first; the repeated bindings are used when every argument converts into its
// substituted parameter type and the new result fits.

// bindThroughExpectedInterface binds the call's type parameters that the
// expected interface determines. It reports false when the rule does not
// apply, no single implementation is most specific, or the bindings disagree.
func (g *gen) bindThroughExpectedInterface(tmpl *fnSig, hint valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	if hint.kind != kindInterface || tmpl == nil || tmpl.fn == nil || tmpl.fn.ReturnType == nil {
		return false
	}
	iface, err := interfaceValueLayout(hint, g.structs, g.ifaces)
	if err != nil || iface == nil || iface.name == "" {
		return false
	}
	ifaceName, ifaceArgs := iface.name, iface.args
	result := tmpl.fn.ReturnType
	nominal := typeExprBaseName(result)
	if nominal == "" || nominal == ifaceName {
		return false
	}
	var chosen *ast.ImplementationDefinition
	best, tie := -1, false
	for _, def := range expectedInterfaceCandidates(ifaceName, nominal) {
		if len(def.InterfaceArgs) != len(ifaceArgs) {
			continue
		}
		score := typeExprSpecificity(def.TargetType, implParameterSet(def))
		switch {
		case score > best:
			chosen, best, tie = def, score, false
		case score == best:
			tie = true
		}
	}
	if chosen == nil || tie {
		return false
	}
	implParams := implParameterSet(chosen)
	mapping := map[string]ast.TypeExpression{}
	if !matchTypeExprs(chosen.TargetType, result, implParams, mapping) {
		return false
	}
	trial := copyEnv(bound)
	for i, arg := range chosen.InterfaceArgs {
		callSide, complete := substituteTypeExprNames(arg, mapping, implParams)
		if !complete {
			continue
		}
		if err := bindTypeExpr(callSide, ifaceArgs[i], trial, params, structs, ifaces, nil); err != nil {
			return false
		}
	}
	changed := false
	for name, typ := range trial {
		if _, had := bound[name]; !had {
			bound[name] = typ
			changed = true
		}
	}
	return changed
}

// widenToExpected repeats inference with the expected type first (§7.1.4).
// seed holds the explicit and ambient bindings, which stay fixed.
func (g *gen) widenToExpected(tmpl *fnSig, types []valType, seed, bound map[string]valType, params map[string]bool) (map[string]valType, []valType, bool) {
	if !g.hinted || tmpl == nil || tmpl.fn == nil || tmpl.fn.ReturnType == nil || len(params) == 0 {
		return nil, nil, false
	}
	hint := g.hint
	if hint.kind == kindVoid || hint.kind == kindFieldValue || hint.kind == kindNever {
		return nil, nil, false
	}
	previous := currentTypes()
	structs, ifaces := g.structs, g.ifaces
	if tmpl.home != nil {
		tmpl.home.types.activate()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	result, err := resolveTypeEnv(tmpl.fn.ReturnType, structs, ifaces, bound)
	previous.activate()
	if err != nil || g.assignable(result, hint) {
		return nil, nil, false
	}
	structs, ifaces, leave := enterParameterTypes(tmpl, g.structs, g.ifaces)
	defer leave()
	candidate := copyEnv(seed)
	if hint.kind == kindInterface && typeExprBaseName(tmpl.fn.ReturnType) != "" && !returnsInterface(tmpl.fn.ReturnType, hint, g) {
		if !g.bindThroughExpectedInterface(tmpl, hint, candidate, params, structs, ifaces) {
			return nil, nil, false
		}
	} else if err := bindTypeExpr(tmpl.fn.ReturnType, hint, candidate, params, structs, ifaces, nil); err != nil {
		return nil, nil, false
	}
	// Arguments fill only what the expected type left unbound.
	for i, typ := range types {
		if i >= len(tmpl.fn.Params) {
			break
		}
		attempt := copyEnv(candidate)
		if bindTypeExpr(paramTypeExpr(tmpl.fn.Params[i]), typ, attempt, params, structs, ifaces, nil) == nil {
			candidate = attempt
		}
	}
	changed := false
	for name := range params {
		typ, ok := candidate[name]
		if !ok {
			return nil, nil, false
		}
		if old, had := bound[name]; !had || !old.same(typ) {
			changed = true
		}
	}
	if !changed {
		return nil, nil, false
	}
	widened, err := resolveTypeEnv(tmpl.fn.ReturnType, structs, ifaces, candidate)
	if err != nil {
		return nil, nil, false
	}
	converted := make([]valType, len(types))
	for i, typ := range types {
		if i >= len(tmpl.fn.Params) {
			converted[i] = typ
			continue
		}
		want, err := resolveTypeEnv(paramTypeExpr(tmpl.fn.Params[i]), structs, ifaces, candidate)
		if err != nil {
			return nil, nil, false
		}
		converted[i] = want
		if typ.same(want) {
			continue
		}
		previous.activate()
		fits := g.assignable(typ, want)
		if tmpl.home != nil {
			tmpl.home.types.activate()
		}
		if !fits {
			return nil, nil, false
		}
	}
	previous.activate()
	fits := g.assignable(widened, hint)
	if tmpl.home != nil {
		tmpl.home.types.activate()
	}
	if !fits {
		return nil, nil, false
	}
	return candidate, converted, true
}

// returnsInterface reports whether the call's declared result is itself the
// expected interface, in which case ordinary unification applies.
func returnsInterface(result ast.TypeExpression, hint valType, g *gen) bool {
	iface, err := interfaceValueLayout(hint, g.structs, g.ifaces)
	return err == nil && iface != nil && typeExprBaseName(result) == iface.name
}

func expectedInterfaceCandidates(ifaceName, nominal string) []*ast.ImplementationDefinition {
	seen := map[*ast.ImplementationDefinition]bool{}
	var found []*ast.ImplementationDefinition
	consider := func(def *ast.ImplementationDefinition) {
		if def == nil || seen[def] || def.ImplName != nil || def.InterfaceName == nil || nameInPackage(def.InterfaceName.Name) != ifaceName {
			return
		}
		if typeExprBaseName(def.TargetType) != nominal {
			return
		}
		seen[def] = true
		found = append(found, def)
	}
	for _, template := range interfaceImplTemplates {
		consider(template.definition)
	}
	for _, layout := range allIfaces {
		if layout != nil && layout.implementation != nil {
			consider(layout.implementation.definition)
		}
	}
	return found
}

func implParameterSet(def *ast.ImplementationDefinition) map[string]bool {
	params := map[string]bool{}
	for _, name := range implParameterNames(def) {
		params[name] = true
	}
	return params
}

func typeExprBaseName(expr ast.TypeExpression) string {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t != nil && t.Name != nil {
			return t.Name.Name
		}
	case *ast.GenericTypeExpression:
		if t != nil {
			return typeExprBaseName(t.Base)
		}
	}
	return ""
}

// typeExprSpecificity counts the concrete (non-parameter) nodes of a target.
func typeExprSpecificity(expr ast.TypeExpression, params map[string]bool) int {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t == nil || t.Name == nil || params[t.Name.Name] {
			return 0
		}
		return 1
	case *ast.GenericTypeExpression:
		score := typeExprSpecificity(t.Base, params)
		for _, arg := range t.Arguments {
			score += typeExprSpecificity(arg, params)
		}
		return score
	case *ast.NullableTypeExpression:
		return 1 + typeExprSpecificity(t.InnerType, params)
	case *ast.ResultTypeExpression:
		return 1 + typeExprSpecificity(t.InnerType, params)
	}
	return 0
}

// matchTypeExprs matches an implementation target pattern against the call's
// declared result, recording which call-side type each implementation
// parameter stands for.
func matchTypeExprs(pattern, actual ast.TypeExpression, params map[string]bool, out map[string]ast.TypeExpression) bool {
	switch p := pattern.(type) {
	case *ast.SimpleTypeExpression:
		if p == nil || p.Name == nil {
			return false
		}
		if params[p.Name.Name] {
			if _, seen := out[p.Name.Name]; !seen {
				out[p.Name.Name] = actual
			}
			return true
		}
		return typeExprBaseName(actual) == p.Name.Name
	case *ast.GenericTypeExpression:
		a, ok := actual.(*ast.GenericTypeExpression)
		if !ok || a == nil || len(a.Arguments) != len(p.Arguments) || typeExprBaseName(p.Base) != typeExprBaseName(a.Base) {
			return false
		}
		for i := range p.Arguments {
			if !matchTypeExprs(p.Arguments[i], a.Arguments[i], params, out) {
				return false
			}
		}
		return true
	case *ast.NullableTypeExpression:
		a, ok := actual.(*ast.NullableTypeExpression)
		return ok && a != nil && matchTypeExprs(p.InnerType, a.InnerType, params, out)
	case *ast.ResultTypeExpression:
		a, ok := actual.(*ast.ResultTypeExpression)
		return ok && a != nil && matchTypeExprs(p.InnerType, a.InnerType, params, out)
	}
	return false
}

// substituteTypeExprNames replaces implementation parameters with the
// call-side types they stand for. It reports false when a parameter has no
// call-side counterpart.
func substituteTypeExprNames(expr ast.TypeExpression, mapping map[string]ast.TypeExpression, params map[string]bool) (ast.TypeExpression, bool) {
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t == nil || t.Name == nil || !params[t.Name.Name] {
			return expr, true
		}
		replacement, ok := mapping[t.Name.Name]
		return replacement, ok
	case *ast.GenericTypeExpression:
		base, ok := substituteTypeExprNames(t.Base, mapping, params)
		if !ok {
			return nil, false
		}
		args := make([]ast.TypeExpression, len(t.Arguments))
		for i, arg := range t.Arguments {
			if args[i], ok = substituteTypeExprNames(arg, mapping, params); !ok {
				return nil, false
			}
		}
		return ast.NewGenericTypeExpression(base, args), true
	case *ast.NullableTypeExpression:
		inner, ok := substituteTypeExprNames(t.InnerType, mapping, params)
		return ast.NewNullableTypeExpression(inner), ok
	case *ast.ResultTypeExpression:
		inner, ok := substituteTypeExprNames(t.InnerType, mapping, params)
		return ast.NewResultTypeExpression(inner), ok
	case *ast.UnionTypeExpression:
		members := make([]ast.TypeExpression, len(t.Members))
		for i, member := range t.Members {
			var ok bool
			if members[i], ok = substituteTypeExprNames(member, mapping, params); !ok {
				return nil, false
			}
		}
		return ast.NewUnionTypeExpression(members), true
	}
	return expr, true
}

// liftedHint is the expected type as a call returning its own bare type
// parameter C sees it. An outcome that does not meet C's bounds is reached
// by lifting its success value (spec 6.12): a
// `collect()` expected to be a `!HashSet i64` collects a HashSet.
func (g *gen) liftedHint(tmpl *fnSig, bound map[string]valType) valType {
	name, simple := typeNameOf(tmpl.fn.ReturnType)
	if !simple || !slices.Contains(tmpl.typeParams, name) || g.hint.kind != kindOption && g.hint.kind != kindResult && g.hint.kind != kindUnion {
		return g.hint
	}
	success, err := g.outcomeSuccessType(g.hint)
	if err != nil || success.kind == kindNever || success.same(g.hint) {
		return g.hint
	}
	meets := func(typ valType) bool {
		trial := copyEnv(bound)
		trial[name] = typ
		classes := tmpl.constraints[name]
		if dependent, err := tmpl.resolveDependentBounds(g.structs, g.ifaces, trial); err == nil {
			classes = append(append([]string(nil), classes...), dependent[name]...)
		}
		for _, class := range classes {
			if !typeImplementsClass(typ, class, g.structs) {
				return false
			}
		}
		return true
	}
	if !meets(g.hint) {
		return success
	}
	return g.hint
}
