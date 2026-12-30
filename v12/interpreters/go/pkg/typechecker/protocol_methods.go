package typechecker

import "able/interpreter-go/pkg/ast"

// protocolMethod finds the interface method a language form calls on subject:
// `f(x)` is Apply.apply, `c[k]` Index.get, `a * b` Mul.mul. A type can
// implement `Mul V i64` and `Mul i64 V` at once; those are different interface
// applications, and the arguments choose between them. With one candidate it
// is returned even when the arguments do not fit, for the caller to report.
// When several fit equally the result has no signature.
func (c *Checker) protocolMethod(subject Type, iface, name string, args []Type) (FunctionType, bool) {
	candidates := c.protocolCandidates(subject, iface, name)
	if len(candidates) == 1 {
		return candidates[0].method, true
	}
	fitting := acceptingMethods(candidates, args, func(got, want Type) bool { return typesEquivalentForSignature(got, want) })
	if len(fitting) == 0 {
		fitting = acceptingMethods(candidates, args, typeAssignable)
	}
	if len(fitting) == 0 {
		return FunctionType{}, false
	}
	best := fitting[0]
	for _, candidate := range fitting[1:] {
		if compareImplementationMatches(candidate.match, best.match) > 0 {
			best = candidate
		}
	}
	for _, candidate := range fitting {
		if candidate.match.spec.Definition != best.match.spec.Definition && compareImplementationMatches(best.match, candidate.match) <= 0 {
			return FunctionType{Return: UnknownType{}}, true
		}
	}
	return best.method, true
}

func (c *Checker) protocolCandidates(subject Type, iface, name string) []implementationMethodCandidate {
	var candidates []implementationMethodCandidate
	if parameter, ok := subject.(TypeParameterType); ok {
		for _, constraint := range c.typeParamConstraints(parameter.ParameterName) {
			declared := c.resolveConstraintInterfaceType(constraint)
			if declared.err != "" || declared.iface.InterfaceName != iface && !interfaceDeclInheritsFrom(declared.iface, iface, map[string]bool{}) {
				continue
			}
			if method, ok := c.methodFromConstraint(parameter.ParameterName, constraint, name); ok {
				candidates = append(candidates, implementationMethodCandidate{method: method})
			}
		}
		return candidates
	}
	for _, spec := range c.implementations {
		if spec.InterfaceName != iface {
			continue
		}
		if method, score, ok, _ := c.buildImplementationMethodCandidate(&spec, subject, name); ok {
			candidates = append(candidates, implementationMethodCandidate{
				match: implementationMatch{
					spec:           spec,
					substitution:   method.substitution,
					actualArgs:     method.actualArgs,
					specificity:    computeImplementationSpecificity(spec),
					constraintKeys: buildImplementationConstraintKeySet(spec),
					isConcrete:     !implementationTargetUsesTypeParams(spec.Target),
				},
				method: method.fn,
				score:  score,
			})
		}
	}
	return candidates
}

func acceptingMethods(candidates []implementationMethodCandidate, args []Type, accepts func(got, want Type) bool) []implementationMethodCandidate {
	var accepting []implementationMethodCandidate
	for _, candidate := range candidates {
		fits := len(args) <= len(candidate.method.Params)
		for i := 0; fits && i < len(args); i++ {
			got, want := args[i], candidate.method.Params[i]
			fits = isUnknownType(got) || isUnknownType(want) || accepts(got, want)
		}
		if fits {
			accepting = append(accepting, candidate)
		}
	}
	return accepting
}

// undominatedMethodCandidates drops each candidate another one beats
// (§10.2.5). Specificity ranks implementations of one method: methods of two
// interfaces that take different parameters (`Eq.eq` for P beside
// `PartialEq Q`'s `eq`) are both candidates of the call.
func undominatedMethodCandidates(candidates []implementationMethodCandidate) []implementationMethodCandidate {
	var kept []implementationMethodCandidate
	for i, candidate := range candidates {
		dominated := false
		for j, other := range candidates {
			if i == j || other.match.spec.InterfaceName != candidate.match.spec.InterfaceName && distinctParameters(other.method.Params, candidate.method.Params) {
				continue
			}
			if compareImplementationMatches(other.match, candidate.match) > 0 {
				dominated = true
				break
			}
		}
		if !dominated {
			kept = append(kept, candidate)
		}
	}
	if len(kept) == 0 {
		return candidates
	}
	return kept
}

// overloadedByInterfaceArguments reports whether the tied candidates of a
// method call (`Shl i32 i32`, `Shl u8 i32`, ...) take different parameters.
// The call's arguments then select the method (spec 9.4, 14.1.4).
func overloadedByInterfaceArguments(candidates []implementationMethodCandidate) bool {
	for i, left := range candidates {
		for _, right := range candidates[i+1:] {
			if !distinctParameters(left.method.Params, right.method.Params) {
				return false
			}
		}
	}
	return true
}

func distinctParameters(left, right []Type) bool {
	if len(left) != len(right) {
		return true
	}
	for i := range left {
		if !isUnknownType(left[i]) && !isUnknownType(right[i]) && !typesEquivalentForSignature(left[i], right[i]) {
			return true
		}
	}
	return false
}

// exactInterfaceArguments keeps the candidates whose parameters are the
// argument types themselves: `1.shl(3)` is `Shl i32 i32`, although an i32 also
// widens to the i64 of `Shl i64 i32`. Operators choose the same way.
func (c *Checker) exactInterfaceArguments(call *ast.FunctionCall, candidates []overloadCandidate, args []Type) []overloadCandidate {
	if call == nil || !c.methodSelections[call.Callee].InterfaceArguments {
		return nil
	}
	var exact []overloadCandidate
	for _, candidate := range candidates {
		if len(candidate.params) == len(args) && !distinctParameters(args, candidate.params) {
			exact = append(exact, candidate)
		}
	}
	return exact
}

// callableContext is the function type a lambda takes from its expected type:
// a function type, or `Apply A R`, which functions implement (spec 14.1.3).
func callableContext(expected Type) (FunctionType, bool) {
	if fn, ok := expected.(FunctionType); ok {
		return fn, true
	}
	if iface, args, ok := interfaceFromType(expected); ok && iface.InterfaceName == "Apply" && len(args) == 2 {
		return FunctionType{Params: args[:1:1], Return: args[1]}, true
	}
	return FunctionType{}, false
}

// lacksIteration reports an impl of Iterable, or of an interface extending
// it, that leaves both `each` and `iterator` to their defaults. Each default
// is written in terms of the other, so one of them must be supplied.
func (c *Checker) lacksIteration(spec ImplementationSpec, iface InterfaceType) bool {
	own := iface.InterfaceName == "Iterable"
	if !own && !interfaceDeclInheritsFrom(iface, "Iterable", map[string]bool{}) {
		return false
	}
	for _, name := range []string{"each", "iterator"} {
		if _, defined := spec.Methods[name]; defined || !own && iface.DefaultMethods[name] && iface.ownMethods[name] {
			return false
		}
	}
	if own {
		return true
	}
	written, _ := c.collectImplementationMatches(spec.Target, InterfaceType{InterfaceName: "Iterable"}, nil)
	return len(written) == 0
}
