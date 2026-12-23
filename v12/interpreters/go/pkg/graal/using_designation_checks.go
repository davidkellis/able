package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkDesignations rejects `using` statements that name no visible named
// implementation, or two implementations that take effect at one point and
// could both apply to one type (§10.3.5).
func checkDesignations(source string, aliases map[string]*pkgScope, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	for _, region := range activeGlobals.designations {
		if len(region.names) == 0 {
			continue
		}
		file := sourceOrigins[region.names[0]]
		if file == "" {
			file = source
		}
		g := &gen{file: file, aliases: aliases, structs: structs, ifaces: ifaces}
		impls := make([]*namedImplementation, len(region.names))
		for i, name := range region.names {
			if impls[i] = g.designationImplementation(name); impls[i] == nil {
				return g.fail(name, "%s does not name a visible implementation", name.Name)
			}
			for j := range impls[:i] {
				if designationsOverlap(impls[j], impls[i]) {
					return g.fail(name, "using %s and %s designate overlapping implementations of %s",
						region.names[j].Name, name.Name, impls[i].definition.InterfaceName.Name)
				}
			}
		}
	}
	return nil
}

func designationsOverlap(a, b *namedImplementation) bool {
	if a == b {
		return true
	}
	if a.template == nil || b.template == nil || a.template.iface != b.template.iface {
		return false
	}
	return unifyShapes(a.targetShape("a:"), b.targetShape("b:"), map[string]callableShape{})
}

// targetShape is the implementation's target with its own parameters renamed
// apart, so that two targets unify as independent patterns.
func (impl *namedImplementation) targetShape(prefix string) callableShape {
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := impl.template.structs, impl.template.ifaces
	if home := impl.template.home; home != nil {
		home.types.activate()
		structs, ifaces = home.structs, home.ifaces
	}
	variables := map[string]callableShape{}
	for _, name := range implParameterNames(impl.definition) {
		variables[name] = callableShape{wild: true, variable: prefix + name}
	}
	return typeCallableShape(impl.definition.TargetType, variables, structs, ifaces, 0)
}

func unifyShapes(a, b callableShape, bound map[string]callableShape) bool {
	resolve := func(shape callableShape) callableShape {
		for shape.wild && shape.variable != "" {
			next, ok := bound[shape.variable]
			if !ok {
				break
			}
			shape = next
		}
		return shape
	}
	a, b = resolve(a), resolve(b)
	if b.wild {
		a, b = b, a
	}
	if a.wild {
		if !b.wild || a.variable != b.variable {
			bound[a.variable] = b
		}
		return true
	}
	if a.concrete != nil && b.concrete != nil {
		return a.concrete.same(*b.concrete)
	}
	if a.constructor == "" || a.constructor != b.constructor || len(a.children) != len(b.children) {
		return false
	}
	for i := range a.children {
		if !unifyShapes(a.children[i], b.children[i], bound) {
			return false
		}
	}
	return true
}

// label names the implementation as `ByX (Ord for Point)`.
func (impl *namedImplementation) label(name string) string {
	if impl == nil || impl.definition == nil || impl.definition.InterfaceName == nil {
		return name
	}
	return fmt.Sprintf("%s (%s for %s)", name, impl.definition.InterfaceName.Name, ast.TypeLabel(impl.definition.TargetType))
}
