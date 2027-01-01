package graal

import (
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Syntax protocols use interface slots only. An inherent or free function with
// the same method spelling cannot enable an operator.
func interfaceHasProtocol(iface *ifaceLayout, name string, seen map[*ifaceLayout]bool) bool {
	if iface == nil || seen[iface] {
		return false
	}
	seen[iface] = true
	if iface.name == name {
		return true
	}
	for _, base := range append(append([]*ifaceLayout(nil), iface.bases...), iface.concreteBaseLayouts...) {
		if interfaceHasProtocol(base, name, seen) {
			return true
		}
	}
	return false
}

func (g *gen) protocolMethod(value valType, protocol, name string, args []ast.Expression, at ast.Node) (*callableCandidate, error) {
	var candidates []*callableCandidate
	unsafe := false
	projected := false
	methods, err := methodsNamed(value, name, g.structs, g.ifaces, g.defaultInterfaceContext(value))
	if err != nil {
		return nil, err
	}
	for _, method := range methods {
		if !interfaceHasProtocol(method.iface, protocol, map[*ifaceLayout]bool{}) || !selectedProtocolAllows(value, protocol, method.iface) {
			continue
		}
		if value.kind == kindInterface && method.method.staticOnly {
			unsafe = true
			continue
		}
		if !g.callableArgumentsMatch(method.method.params, args) {
			if !g.callableArgumentsMatch(method.method.params, args, true) {
				continue
			}
			projected = true
		}
		bound := method
		params := append([]valType{methodReceiverType(value, method)}, method.method.params...)
		ret := methodResultType(value, method)
		candidates = append(candidates, &callableCandidate{bound: &bound, params: params, ret: ret,
			patterns: concreteCallableShapes(params), arguments: args})
	}
	if len(candidates) == 0 {
		if unsafe {
			return nil, g.fail(at, "%s.%s requires a concrete receiver", protocol, name)
		}
		return nil, nil
	}
	if literal, err := g.literalOperandCandidates(candidates, protocol, args, at); err != nil {
		return nil, err
	} else if literal != nil {
		candidates = literal
	}
	if projected {
		for _, candidate := range candidates[1:] {
			if !sameParameterTypes(candidate.params[1:], candidates[0].params[1:]) {
				return nil, g.fail(at, "runtime-dependent %s overload dispatch is not lowered yet", protocol)
			}
		}
	}
	return g.selectCallable(candidates, name)
}

// The receiver is on the stack; coercions and arguments preserve that prefix
// and evaluate each source argument exactly once in left-to-right order.
func (g *gen) emitProtocolMethod(candidate *callableCandidate, value valType, at ast.Node) (valType, error) {
	if err := g.coerce(methodPrerequisiteType(value, candidate), candidate.params[0], at); err != nil {
		return valType{}, err
	}
	for i, arg := range candidate.arguments {
		want := candidate.params[i+1]
		if err := g.noteExpectedLambda(arg, want); err != nil {
			return valType{}, err
		}
		got, err := g.emitExpected(arg, want)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(methodPrerequisiteType(got, candidate), want, arg); err != nil {
			return valType{}, err
		}
	}
	ret, _, err := g.invokeMemberCandidate(candidate, value, at)
	return ret, err
}

// The selected slot carries the prerequisites that were used to build it.
// Its caller's selected instance is evidence for finding the slot, while
// the body uses the distinct prerequisite evidence in its signature.
func methodPrerequisiteType(value valType, candidate *callableCandidate) valType {
	if candidate.bound == nil {
		return value
	}
	selected := candidate.bound.iface
	if selected.implementation == nil || selected.implementation.definition == nil || selected.implementation.definition.ImplName == nil {
		return value
	}
	for index, dictionary := range value.dictionaries {
		if dictionary == selected {
			remaining := append([]*ifaceLayout(nil), value.dictionaries[:index]...)
			value.dictionaries = append(remaining, value.dictionaries[index+1:]...)
			break
		}
	}
	return value
}

// literalOperandCandidates applies spec 6.1.1 to an operator whose operand is
// an unsuffixed integer literal and whose receiver has several impls: the
// impl taking i32 wins; without one the literal's type is ambiguous. A single
// impl needs no choice (the literal adopts its operand type), nor does one
// beside others whose operand is never a number.
func (g *gen) literalOperandCandidates(candidates []*callableCandidate, protocol string, args []ast.Expression, at ast.Node) ([]*callableCandidate, error) {
	if len(candidates) < 2 || len(args) != 1 || !untypedInteger(args[0]) {
		return nil, nil
	}
	var names []string
	seen := map[string]bool{}
	var fitting []*callableCandidate
	for _, candidate := range candidates {
		if len(candidate.params) != 2 {
			return nil, nil
		}
		param := candidate.params[1]
		if param.character || param.kind == kindStruct || param.kind == kindString || param.kind == kindBool || param.kind == kindArray {
			continue
		}
		fitting = append(fitting, candidate)
		if param.kind == kindLong && !param.character && param.integerName() == "i32" {
			return []*callableCandidate{candidate}, nil
		}
		if name := param.String(); !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	if len(names) < 2 {
		return fitting, nil // one operand type: ordinary selection
	}
	sort.Strings(names)
	return nil, g.fail(at, "ambiguous literal operand: %s is implemented for %s; add a type suffix to the literal", protocol, strings.Join(names, ", "))
}
