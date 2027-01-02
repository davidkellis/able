package graal

import (
	"errors"
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Imported qualifiers retain their original template identity. A spelling
// shared by an unrelated package never supplies its static functions.
func (m *methodTarget) hasGenericOwner(structure *structTemplate, union *unionTemplate) bool {
	_, _, leave := m.enter()
	defer leave()
	actualStructure, actualUnion := factoryNominalOwner(m.target, map[ast.TypeExpression]bool{})
	return structure != nil && actualStructure == structure || union != nil && actualUnion == union
}

func (g *gen) genericStaticTarget(owner, name string, args []ast.Expression, explicit []ast.TypeExpression, using ...*ast.FunctionCall) (*fnSig, bool, error) {
	structure, union := factoryNominalOwner(ast.Ty(owner), map[ast.TypeExpression]bool{})
	definition, copied := g.definitionFactoryTarget(owner)
	if copied {
		structure, union = definition.structure, definition.union
	}
	if structure == nil && union == nil {
		return nil, false, nil
	}
	if g.hinted && g.staticSite != nil {
		saved := g.hint
		g.hint = g.staticHint()
		defer func() { g.hint = saved }()
	}
	var candidates []*callableCandidate
	var failure error
	found := false
	for _, method := range methodTargets {
		if !method.static || method.fn.ID.Name != name || !method.visible() || !method.hasGenericOwner(structure, union) {
			continue
		}
		found = true
		bound := map[string]valType{}
		if g.hinted && method.fn.ReturnType != nil {
			if seed, matches := projectStaticSelf(method, g.hint); matches {
				bound = seed
			}
		}
		parameters := append(append([]*ast.GenericParameter(nil), method.ownerParams...), method.fn.GenericParams...)
		sourceParameters := explicitTypeParameters(method.fn.GenericParams)
		if len(explicit) != 0 {
			ownerCount := len(factoryQualifierParameters(owner))
			if copied {
				ownerCount = len(definition.parameters())
			}
			if len(explicit) != ownerCount+len(sourceParameters) {
				failure = g.fail(method.fn, "method %s expects %d type arguments", name, ownerCount+len(sourceParameters))
				continue
			}
			var self valType
			var err error
			if copied {
				self, err = g.applyDefinitionFactory(definition, explicit[:ownerCount])
			} else {
				self, err = g.typeOf(&ast.GenericTypeExpression{Base: ast.Ty(owner), Arguments: explicit[:ownerCount]})
			}
			if err != nil {
				failure = err
				continue
			}
			seed, matches := method.receiverBindings(self)
			if !matches {
				continue
			}
			bound = seed
			valid := true
			for i, parameter := range sourceParameters {
				typ, err := g.typeArgument(explicit[ownerCount+i])
				if err != nil {
					failure, valid = err, false
					break
				}
				bound[parameter.Name.Name] = typ
			}
			if !valid {
				continue
			}
		} else {
			for _, parameter := range method.fn.GenericParams {
				delete(bound, parameter.Name.Name)
			}
		}
		inferred, err := g.inferMethodTargetArguments(method, 0, parameters, bound, args, nil)
		if err != nil {
			failure = err
			continue
		}
		caller := activeGlobals
		structs, ifaces, leave := method.enter()
		// The target spelling belongs to the method; nominal argument bounds
		// must still see the caller's implementations.
		activeGlobals = caller
		self, knownSelf := inferred["Self"]
		if !knownSelf {
			shadowed := false
			for _, owner := range method.ownerParams {
				for _, parameter := range method.fn.GenericParams {
					shadowed = shadowed || owner.Name.Name == parameter.Name.Name
				}
			}
			if shadowed {
				leave()
				failure = g.fail(method.fn, "cannot infer the receiver's shadowed type parameter; specify the owner type")
				continue
			}
			self, err = resolveTypeEnv(method.target, structs, ifaces, inferred)
		}
		leave()
		var open *unresolvedTypeName
		if errors.As(err, &open) && slices.ContainsFunc(method.ownerParams, func(parameter *ast.GenericParameter) bool { return parameter.Name.Name == open.name }) {
			err = &undeterminedOwner{file: g.file, parameter: open.name, owner: owner, method: name}
		} else {
			err = namedInference(err, parameterNames(parameters), name)
		}
		if err != nil {
			failure = err
			continue
		}
		if !copied {
			if err := g.validateFactoryQualifier(owner, self, explicit); err != nil {
				failure = err
				continue
			}
		}
		inferred["Self"] = self
		methodSeed := map[string]valType{}
		for _, parameter := range method.fn.GenericParams {
			methodSeed[parameter.Name.Name] = inferred[parameter.Name.Name]
		}
		var sig *fnSig
		var binding *methodCallBinding
		if len(using) != 0 {
			binding, err = g.inferMethodTarget(method, self, inferred, args, nil, methodSeed)
			if err == nil {
				structs, ifaces, leave := method.enter()
				sig, err = methodTargetSignature(method, self, binding.bound, structs, ifaces, method.id)
				leave()
			}
		} else {
			sig, err = g.bindMethodTarget(method, self, inferred, args, nil, methodSeed)
		}
		if err != nil {
			failure = err
			continue
		}
		actuals := completeCallArguments(sig.params, args)
		if !g.callableArgumentsMatch(sig.params, actuals) {
			continue
		}
		structs, ifaces, leave = method.enter()
		shapes, generic := methodCallableShapes(method, sig.subst, structs, ifaces)
		leave()
		candidates = append(candidates, &callableCandidate{declaration: method, methodBinding: binding, sig: sig, params: sig.params, ret: sig.ret, arguments: actuals, patterns: shapes, generic: generic})
	}
	if len(candidates) == 0 {
		if found && failure == nil {
			failure = fmt.Errorf("%s.%s: the arguments match no candidate's parameters", owner, name)
		}
		return nil, found, failure
	}
	selected, err := g.selectCallable(candidates, name)
	if err != nil {
		return nil, true, err
	}
	if len(using) != 0 {
		sig, err := g.bindUsingMethodCandidate(selected, using[0])
		return sig, true, err
	}
	return selected.sig, true, nil
}

// projectStaticSelf binds a static method's owner type from the expected
// result. A union expectation projects through the one member the result
// type can match (`Box.empty()` where `?(Box i32)` or `Box i32 | String` is
// expected).
func projectStaticSelf(method *methodTarget, hint valType) (map[string]valType, bool) {
	project := func(want valType) (map[string]valType, bool) {
		structs, ifaces, leave := method.enter()
		projection := map[string]valType{}
		err := bindTypeExpr(method.fn.ReturnType, want, projection, map[string]bool{"Self": true}, structs, ifaces, nil)
		leave()
		self, projected := projection["Self"]
		if err != nil || !projected {
			return nil, false
		}
		return method.receiverBindings(self)
	}
	if seed, matches := project(hint); matches || !comparisonOutcome(hint) {
		return seed, matches
	}
	var found map[string]valType
	for _, member := range patternAlternatives(hint) {
		if member.kind == kindNil {
			continue
		}
		if seed, matches := project(member); matches {
			if found != nil {
				return nil, false
			}
			found = seed
		}
	}
	return found, found != nil
}
