package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An open interface qualifier is a compile-time namespace. Its arguments come
// from the receiver's applicable interface applications, never a runtime type
// definition or a same-spelled declaration in another package. Several
// applications (`Mul V i64` and `Mul i64 V`) are told apart by the arguments
// of the called method, as the operator does.
func (g *gen) openInterfaceApplication(value valType, want *ifaceLayout, member ast.Expression, args []ast.Expression) (*ifaceLayout, error) {
	applications := map[string]*ifaceLayout{}
	var candidates []*ifaceLayout
	add := func(iface *ifaceLayout) {
		if iface == nil || iface.className == "" || want.declaration == "" ||
			iface.declaration != want.declaration || iface.name != want.name || iface.idPrefix != want.idPrefix {
			return
		}
		if applications[iface.className] == nil {
			applications[iface.className] = iface
			candidates = append(candidates, iface)
		}
	}
	seen := map[*ifaceLayout]bool{}
	var visit func(*ifaceLayout)
	visit = func(iface *ifaceLayout) {
		if iface == nil || seen[iface] {
			return
		}
		seen[iface] = true
		add(iface)
		for _, base := range iface.bases {
			visit(base)
		}
		for _, base := range iface.concreteBaseLayouts {
			visit(base)
		}
	}
	if value.kind == kindInterface {
		iface, err := interfaceValueLayout(value, g.structs, g.ifaces)
		if err != nil {
			return nil, err
		}
		visit(iface)
	} else {
		for _, dictionary := range value.dictionaries {
			visit(dictionary)
		}
		if len(applications) == 0 {
			if err := ensureInterfaceImpls(value, g.structs); err != nil {
				return nil, err
			}
			for _, layout := range implementationLayoutsFor(value, g.structs) {
				for _, method := range layout.methodImpls {
					if dictionaryAllows(value, method.iface) {
						visit(method.iface)
					}
				}
				for _, method := range layout.genericImpls {
					iface := method.via
					if iface == nil {
						iface = method.method.owner
					}
					if dictionaryAllows(value, iface) {
						visit(iface)
					}
				}
			}
		}
	}
	if name, named := member.(*ast.Identifier); len(candidates) > 1 && named && len(args) > 1 {
		selected, err := g.protocolMethod(value, want.name, name.Name, args[1:], member)
		if err != nil {
			return nil, err
		}
		if selected != nil && applications[selected.bound.iface.className] != nil {
			return selected.bound.iface, nil
		}
	}
	if len(candidates) > 1 {
		return nil, ambiguousImplementations(want.name, candidates)
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("missing implementation of %s for qualified receiver", want.name)
	}
	return candidates[0], nil
}

// openInterfaceNamed finds an interface used without arguments. An alias that
// passes its own parameters on in order (`type Add Rhs Output = KernelAdd Rhs
// Output`) names the same open interface.
func openInterfaceNamed(name string, ifaces map[string]*ifaceLayout, structs map[string]*structLayout) *ifaceLayout {
	for range 16 {
		if iface := ifaceNamed(name, ifaces, structs); iface != nil {
			return iface
		}
		alias := aliasTemplates[name]
		if alias == nil {
			return nil
		}
		target, ok := alias.target.(*ast.GenericTypeExpression)
		if !ok || len(target.Arguments) != len(alias.params) {
			return nil
		}
		for i, argument := range target.Arguments {
			if parameter, ok := typeNameOf(argument); !ok || parameter != alias.params[i] {
				return nil
			}
		}
		if name, ok = typeNameOf(target.Base); !ok {
			return nil
		}
		if alias.home != nil {
			previous := currentTypes()
			defer previous.activate()
			alias.home.types.activate()
			ifaces, structs = alias.home.ifaces, alias.home.structs
		}
	}
	return nil
}
