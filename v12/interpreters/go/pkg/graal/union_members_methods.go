package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// followedMethod is the method called name that a union value has because
// every member has one of its own (from a `methods` block) with that name and
// signature (§10.2.7): a function that calls the one of the member held. It
// belongs to the package that calls it, which has to see them all.
func (g *gen) followedMethod(value valType, name string) (*fnSig, error) {
	members := followedMembers(value)
	if members == nil || g.fn == nil {
		return nil, nil
	}
	var first *fnSig
	for _, member := range members {
		own, err := g.onlyOwnMethod(member, name)
		if own == nil || err != nil {
			return nil, err
		}
		if first == nil {
			first = own
		} else if !sameFollowedSignature(first, own) {
			return nil, nil
		}
	}
	key := fmt.Sprintf("members_%s_%s%s_%s", packageJVMName(g.fn.home), typeKey(value), dictionarySpecKey(value), name)
	if sig := allFunctionSpecs[key]; sig != nil {
		return sig, nil
	}
	params := append([]valType{value}, first.params[1:]...)
	subst := map[string]valType{"$Union": value, "$Result": first.ret}
	definition := &ast.FunctionDefinition{ID: ast.ID(key), Params: []*ast.FunctionParameter{ast.Param("$self", ast.Ty("$Union"))}}
	if first.ret.kind == kindVoid || first.ret.kind == kindUnit {
		definition.ReturnType = ast.Ty("void")
	} else {
		definition.ReturnType = ast.Ty("$Result")
	}
	var arguments []ast.Expression
	for i, typ := range params[1:] {
		argument, label := fmt.Sprintf("$argument_%d", i), fmt.Sprintf("$Type_%d", i)
		subst[label] = typ
		definition.Params = append(definition.Params, ast.Param(argument, ast.Ty(label)))
		arguments = append(arguments, ast.ID(argument))
	}
	var clauses []*ast.MatchClause
	for i, typ := range members {
		member, label := fmt.Sprintf("$member_%d", i), fmt.Sprintf("$Member_%d", i)
		subst[label] = typ
		call := ast.CallExpr(ast.Member(ast.ID(member), name), arguments...)
		clauses = append(clauses, ast.Mc(ast.TypedP(ast.ID(member), ast.Ty(label)), call))
	}
	definition.Body = ast.Block(ast.Match(ast.ID("$self"), clauses...))
	sig := &fnSig{name: key, jvm: key, params: params, ret: first.ret, desc: methodDesc(params, first.ret), fn: definition, subst: subst, home: g.fn.home}
	allFunctionSpecs[key] = sig
	blanketPending = append(blanketPending, sig)
	return sig, nil
}

func packageJVMName(home *pkgScope) string {
	if home == nil {
		return ""
	}
	return fmt.Sprintf("%x", home.full)
}

// onlyOwnMethod is value's method called name when it has exactly one that a
// `methods` block visible here declares, without type parameters.
func (g *gen) onlyOwnMethod(value valType, name string) (*fnSig, error) {
	var found *fnSig
	for _, method := range methodTargetsNamed(name) {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		view, bound, matches := method.instanceBindings(value)
		if !matches {
			continue
		}
		if found != nil || len(method.fn.GenericParams) != 0 {
			return nil, nil
		}
		arguments := make([]ast.Expression, len(method.fn.Params)-1)
		for i := range arguments {
			arguments[i] = ast.ID(fmt.Sprintf("$argument_%d", i))
		}
		sig, err := g.bindMethodTarget(method, view, bound, arguments, nil)
		if err != nil {
			return nil, nil // A bound of the block that value does not meet.
		}
		resolved := *sig
		if resolved.ret, err = g.functionReturn(sig); err != nil {
			return nil, err
		}
		found = &resolved
	}
	return found, nil
}

func sameFollowedSignature(a, b *fnSig) bool {
	if len(a.params) != len(b.params) || !a.ret.same(b.ret) {
		return false
	}
	for i := range a.params[1:] {
		if !a.params[i+1].same(b.params[i+1]) {
			return false
		}
	}
	return true
}

// followedCandidate enters that method into a call's selection when the union
// has nothing of its own: neither a method, nor an implementation written for
// it, nor a free function in scope.
func (g *gen) followedCandidate(value valType, name string, args []ast.Expression, candidates []*callableCandidate) (*callableCandidate, error) {
	if value.kind != kindUnion {
		return nil, nil
	}
	for _, candidate := range candidates {
		if candidate.bound == nil || !followsMembers(candidate.bound.iface) {
			return nil, nil
		}
	}
	sig, err := g.followedMethod(value, name)
	if sig == nil || err != nil {
		return nil, err
	}
	actuals := completeCallArguments(sig.params[1:], args)
	if !g.callableArgumentsMatch(sig.params[1:], actuals) {
		return nil, nil
	}
	return &callableCandidate{sig: sig, params: sig.params, ret: sig.ret, arguments: actuals, inherent: true}, nil
}
