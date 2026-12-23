package graal

import "able/interpreter-go/pkg/ast"

// implementationGoal names the interface that a nested resolution asks of one
// value. While an implementation is being applied, proving one of its bounds
// needs only the implementations that can supply that bound; probing every
// other blanket implementation would re-enter all of them for each bound.
// Outside a resolution every implementation of a value is materialized,
// because later lookups find methods by name.
type implementationGoal struct {
	value string
	class string
	names map[string]bool // the goal's interface, or a composite's constituents
}

var currentImplementationGoal *implementationGoal

func seekImplementation(value valType, class string) func() {
	previous := currentImplementationGoal
	if len(implementationGuards) == 0 || class == errorClass {
		return func() {}
	}
	layout := allIfaces[class]
	if layout == nil {
		return func() {}
	}
	names := map[string]bool{}
	compositeConstituents(layout, names)
	currentImplementationGoal = &implementationGoal{value: implementationEligibilityKey(value), class: class, names: names}
	return func() { currentImplementationGoal = previous }
}

func compositeConstituents(layout *ifaceLayout, names map[string]bool) {
	if names[layout.name] {
		return
	}
	names[layout.name] = true
	if layout.composite {
		for _, base := range layout.bases {
			compositeConstituents(base, names)
		}
		for _, expr := range layout.selfBases {
			if applied, ok := expr.(*ast.GenericTypeExpression); ok {
				expr = applied.Base
			}
			if name, ok := typeNameOf(expr); ok && layout.home != nil && layout.home.ifaces[name] != nil {
				compositeConstituents(layout.home.ifaces[name], names)
			} else if ok {
				names[name] = true
			}
		}
	}
}

// canSupply reports whether an implementation of template's interface could
// supply the goal: its interface, or one it extends, has the goal's name.
func (template *interfaceImplTemplate) canSupply(goal *implementationGoal) bool {
	if template.supplies == nil {
		template.supplies = map[string]bool{}
		if !suppliedInterfaces(template.iface, template.supplies) {
			template.supplies = map[string]bool{"": true} // not resolved: may supply anything
		}
	}
	if template.supplies[""] {
		return true
	}
	for name := range goal.names {
		if template.supplies[name] {
			return true
		}
	}
	return false
}

func suppliedInterfaces(layout *ifaceLayout, names map[string]bool) bool {
	if layout == nil {
		return false
	}
	if names[layout.name] {
		return true
	}
	names[layout.name] = true
	for _, base := range layout.bases {
		if !suppliedInterfaces(base, names) {
			return false
		}
	}
	for _, expr := range append(append([]ast.TypeExpression(nil), layout.baseExprs...), layout.selfBases...) {
		if applied, ok := expr.(*ast.GenericTypeExpression); ok {
			expr = applied.Base
		}
		name, ok := typeNameOf(expr)
		if !ok {
			return false
		}
		base := allIfaces[name]
		if layout.home != nil {
			base = layout.home.ifaces[name]
		}
		if !suppliedInterfaces(base, names) {
			return false
		}
	}
	return true
}
