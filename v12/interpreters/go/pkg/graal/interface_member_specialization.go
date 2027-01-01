package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Early discovery cannot infer every contextual literal. Demand the selected
// generic signature again once the typed member pool has concrete arguments.
// Of a value typed by a type parameter, only what its bounds declare counts.
func (g *gen) prepareGenericMember(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, bounds *typechecker.BoundReceiver) (map[string]bool, error) {
	templates, err := genericMethodsNamed(value, name, g.structs, g.ifaces)
	if err != nil {
		return nil, err
	}
	if bounds != nil && len(templates) != 0 {
		templates = slices.DeleteFunc(slices.Clone(templates), func(template ifaceMethod) bool {
			return !slices.Contains(bounds.Interfaces, boundMethodOwner(boundMethod{iface: template.owner, method: template}))
		})
		if len(templates) == 0 {
			return map[string]bool{}, nil
		}
	}
	return g.prepareGenericMethods(templates, value, args, explicit)
}

// Protocol-specific calls use the same inference/materialization without
// introducing unrelated interfaces with the same method name.
func (g *gen) prepareGenericMethods(templates []ifaceMethod, receiver valType, args []ast.Expression, explicit []ast.TypeExpression) (map[string]bool, error) {
	if len(templates) == 0 {
		return nil, nil
	}
	selected := map[string]bool{}
	var failure error
	for _, template := range templates {
		bound, err := g.inferInterfaceMemberArguments(receiverTemplate(template, receiver), args, explicit)
		if err != nil {
			failure = err
			continue
		}
		key := methodSpecKey(template.owner, template, bound)
		if _, ready := interfaceMethodContext(template).methodSpecs[key]; !ready {
			state := &specState{file: g.file, fn: g.fn, specs: allFunctionSpecs, structs: g.structs, ifaces: g.ifaces}
			if _, err := state.materializeMethod(template, bound); err != nil {
				return selected, err
			}
			blanketPending = append(blanketPending, state.fresh...)
			fresh, err := missingGenericImpls(g.file, allFunctionSpecs, g.structs, g.ifaces)
			if err != nil {
				return selected, err
			}
			blanketPending = append(blanketPending, fresh...)
		}
		selected[key] = true
	}
	if len(selected) == 0 {
		return selected, failure
	}
	return selected, nil
}
