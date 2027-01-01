package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// methodTargetsNamed lists the methods in the order of their declarations: the
// callers specialize them as they go, and that order is the order of the code.
func methodTargetsNamed(name string) []*methodTarget {
	methods := methodTargetNames.lookup(name)
	if activeGlobals != nil {
		for _, method := range activeGlobals.methodNames[name] {
			if !slices.Contains(methods, method) {
				methods = append(methods, method)
			}
		}
	}
	return methods
}

// methodNameIndex groups methodTargets, which only grows, by name.
type methodNameIndex struct {
	indexed int
	byName  map[string][]*methodTarget
}

var methodTargetNames methodNameIndex

// lookup returns a list without room to append in place.
func (index *methodNameIndex) lookup(name string) []*methodTarget {
	if index.byName == nil {
		index.byName = map[string][]*methodTarget{}
	}
	for _, method := range methodTargets[index.indexed:] {
		index.byName[method.fn.ID.Name] = append(index.byName[method.fn.ID.Name], method)
	}
	index.indexed = len(methodTargets)
	return slices.Clip(index.byName[name])
}

func addMethodBinding(scope *globalScope, name string, method *methodTarget) {
	if scope == nil || method.static {
		return
	}
	if scope.methodNames == nil {
		scope.methodNames = map[string][]*methodTarget{}
	}
	for _, prior := range scope.methodNames[name] {
		if prior == method {
			return
		}
	}
	scope.methodNames[name] = append(scope.methodNames[name], method)
}

func importMethodBindings(dst *globalScope, src *globalScope, name, local string) {
	if src == nil {
		return
	}
	for _, method := range src.methodNames[name] {
		if !method.fn.IsPrivate {
			addMethodBinding(dst, local, method)
		}
	}
}

func hasMethodExport(scope *globalScope, name string) bool {
	if scope == nil {
		return false
	}
	for _, method := range scope.methodNames[name] {
		if !method.fn.IsPrivate {
			return true
		}
	}
	return false
}

func (g *gen) methodFunctionCandidates(scope *globalScope, name string, call *ast.FunctionCall) ([]*callableCandidate, bool, error) {
	candidates, found, err := g.methodFunctionMatches(scope, name, call, false)
	if found && len(candidates) == 0 && g.fn != nil && g.fn.exportedEntry {
		// Another program's lambda may leave its parameters open.
		if open, _, _ := g.methodFunctionMatches(scope, name, call, true); len(open) != 0 {
			return open, true, nil
		}
	}
	return candidates, found, err
}

func (g *gen) methodFunctionMatches(scope *globalScope, name string, call *ast.FunctionCall, open bool) ([]*callableCandidate, bool, error) {
	if scope == nil || len(scope.methodNames[name]) == 0 {
		return nil, false, nil
	}
	if len(call.Arguments) == 0 {
		return nil, true, g.fail(call, "function %s needs a receiver", name)
	}
	value, err := g.inferType(call.Arguments[0])
	if err != nil {
		return nil, true, err
	}
	var candidates []*callableCandidate
	var failure error
	addMethods := func(member bool) {
		for _, method := range scope.methodNames[name] {
			if g.fn != nil && g.fn.exportedEntry && method.site != scope && !scope.qualified {
				continue
			}
			if method.fn.IsPrivate && !scope.qualified && (scope != activeGlobals || g.fn != nil && g.fn.exportedEntry) {
				continue
			}
			self := value
			bound, ok := method.receiverBindings(self)
			if ok == member {
				continue
			}
			if !ok {
				// `name(A {})` for a method of `Lev = A | B`: the argument is
				// converted to the parameter's type, as for any function.
				if self, bound, ok = g.memberReceiverView(method, value); !ok {
					if self, bound, ok = numberReceiverView(method, value); !ok {
						continue
					}
				}
			}
			sig, err := g.bindMethodTarget(method, self, bound, call.Arguments[1:], call.TypeArguments)
			if err != nil {
				failure = err
				continue
			}
			if !g.callableArgumentsMatch(sig.params, completeCallArguments(sig.params, call.Arguments), open) {
				continue
			}
			structs, ifaces, leave := method.enter()
			patterns, generic := methodCallableShapes(method, sig.subst, structs, ifaces)
			leave()
			candidates = append(candidates, &callableCandidate{sig: sig, params: sig.params, ret: sig.ret, generic: generic, patterns: patterns, arguments: completeCallArguments(sig.params, call.Arguments), exported: true, function: method})
		}
	}
	addMethods(false)
	if len(candidates) == 0 {
		addMethods(true)
	}
	if len(candidates) == 0 {
		if failure != nil {
			return nil, true, failure
		}
		return nil, true, g.fail(call, "function %s has no matching receiver", name)
	}
	return candidates, true, nil
}

// numberReceiverView is the receiver of `methods i64` for the function form
// `name(5)`, whose first argument converts as that of any function does. The
// match of the arguments decides whether this number does. `5.name()` has no
// such view: a method belongs to the receiver's own type (spec 9.4).
func numberReceiverView(m *methodTarget, value valType) (valType, map[string]valType, bool) {
	if !value.numeric() || len(m.ownerParams) != 0 {
		return valType{}, nil, false
	}
	structs, ifaces, leave := m.enter()
	defer leave()
	view, err := resolveTypeEnv(m.target, structs, ifaces, nil)
	if err != nil || !view.numeric() {
		return valType{}, nil, false
	}
	return view, map[string]valType{"Self": view}, true
}

func (g *gen) methodFunctionSig(scope *globalScope, name string, call *ast.FunctionCall) (*fnSig, bool, error) {
	candidates, found, err := g.methodFunctionCandidates(scope, name, call)
	if err != nil || !found {
		return nil, found, err
	}
	selected, err := g.selectCallable(candidates, name)
	if err != nil {
		return nil, true, err
	}
	return selected.sig, true, nil
}
