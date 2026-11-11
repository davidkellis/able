package interpreter

import (
	"sort"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Blanket impls target an interface rather than a type (`impl Iterable T for
// Iterator T` makes every iterator iterable). They apply to any value whose
// type implements the target interface; a generator value always implements
// Iterator. Ordinary lookup runs first; these are its fallback.

// blanketImplTargets groups the impls whose target is an interface by that
// interface's name, in a stable order.
func (i *Interpreter) blanketImplTargets() ([]string, map[string][]*implEntry) {
	byTarget := make(map[string][]*implEntry)
	for target, entries := range i.implMethods {
		if _, isInterface := i.interfaces[target]; isInterface {
			for idx := range entries {
				byTarget[target] = append(byTarget[target], &entries[idx])
			}
		}
	}
	// Generic interface targets (`for Iterator T`) are registered apart from
	// the nominal buckets.
	for idx := range i.genericImpls {
		entry := &i.genericImpls[idx]
		if entry.registrationTarget == nil {
			continue
		}
		target, ok := parseTypeExpression(entry.registrationTarget)
		if !ok || target.name == "" {
			continue
		}
		if _, isInterface := i.interfaces[target.name]; isInterface {
			byTarget[target.name] = append(byTarget[target.name], entry)
		}
	}
	targets := make([]string, 0, len(byTarget))
	for target := range byTarget {
		targets = append(targets, target)
	}
	sort.Strings(targets)
	return targets, byTarget
}

// valueImplementsTarget reports whether the value's type implements the
// blanket impl's target interface.
func (i *Interpreter) valueImplementsTarget(receiver runtime.Value, target string) bool {
	if _, isGenerator := receiver.(*runtime.IteratorValue); isGenerator {
		return i.canonicalInterfaceName(target) == i.canonicalInterfaceName("Iterator")
	}
	info, ok := i.getTypeInfoForValue(receiver)
	if !ok || info.name == target {
		return false
	}
	candidate, err := i.lookupImplEntry(info, target, nil)
	return err == nil && candidate != nil
}

// blanketInterfaceMethod finds `name` in a blanket impl that applies to the
// receiver, from the impl itself or its interface's defaults.
func (i *Interpreter) blanketInterfaceMethod(receiver runtime.Value, name string) (runtime.Value, bool, error) {
	targets, byTarget := i.blanketImplTargets()
	for _, target := range targets {
		if !i.valueImplementsTarget(receiver, target) {
			continue
		}
		for _, entry := range byTarget[target] {
			if method := entry.methods[name]; method != nil {
				return method, true, nil
			}
			ifaceDef, ok := i.interfaces[entry.interfaceName]
			if !ok || ifaceDef.Node == nil {
				continue
			}
			method, ok, err := i.interfaceDefaultMethodValue(ifaceDef, name)
			if err != nil {
				return nil, false, err
			}
			if ok {
				return method, true, nil
			}
		}
	}
	return nil, false, nil
}

// implementsViaBlanketImpl reports whether a blanket impl of interfaceName
// applies to the value.
func (i *Interpreter) implementsViaBlanketImpl(value runtime.Value, interfaceName string) bool {
	want := i.canonicalInterfaceName(interfaceName)
	targets, byTarget := i.blanketImplTargets()
	for _, target := range targets {
		provides := false
		for _, entry := range byTarget[target] {
			if i.canonicalInterfaceName(entry.interfaceName) == want {
				provides = true
				break
			}
		}
		if provides && i.valueImplementsTarget(value, target) {
			return true
		}
	}
	return false
}

// blanketInterfaceValue upcasts a value through a blanket impl: the method
// table comes from the impl and its interface's defaults.
func (i *Interpreter) blanketInterfaceValue(value runtime.Value, ifaceDef *runtime.InterfaceDefinitionValue, interfaceName string, ifaceArgs []ast.TypeExpression) (runtime.Value, bool, error) {
	if ifaceDef == nil || ifaceDef.Node == nil || !i.implementsViaBlanketImpl(value, interfaceName) {
		return nil, false, nil
	}
	methods := make(map[string]runtime.Value)
	for _, sig := range ifaceDef.Node.Signatures {
		if sig == nil || sig.Name == nil {
			continue
		}
		method, ok, err := i.blanketInterfaceMethod(value, sig.Name.Name)
		if err != nil {
			return nil, true, err
		}
		if ok {
			methods[sig.Name.Name] = method
		}
	}
	return &runtime.InterfaceValue{
		Interface:     ifaceDef,
		Underlying:    value,
		Methods:       methods,
		InterfaceArgs: ifaceArgs,
	}, true, nil
}
