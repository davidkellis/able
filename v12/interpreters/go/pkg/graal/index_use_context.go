package graal

import "able/interpreter-go/pkg/ast"

// indexUseOwner is the type that `name[index]` or `name[index] = value` gives a
// factory result (spec 5.1.2): the target of the implementation of Index or
// IndexMut that takes these arguments, as for the call the form stands for.
// Source compiled at run time has no checker to ask. An implementation whose
// parameters the arguments leave open says nothing.
func (g *gen) indexUseOwner(initializer ast.Expression, protocol, method string, args []ast.Expression) (valType, bool) {
	structure, union := g.receiverFactoryOwner(initializer)
	if structure == nil && union == nil {
		return valType{}, false
	}
	var owner valType
	found := false
	for _, template := range interfaceImplTemplates {
		definition := template.definition
		if definition.ImplName != nil || template.iface == nil || !interfaceHasProtocol(template.iface, protocol, map[*ifaceLayout]bool{}) {
			continue
		}
		var fn *ast.FunctionDefinition
		for _, candidate := range definition.Definitions {
			if candidate != nil && candidate.ID != nil && candidate.ID.Name == method && len(candidate.Params) == len(args)+1 {
				fn = candidate
			}
		}
		if fn == nil {
			continue
		}
		target := &methodTarget{file: template.filename, target: definition.TargetType, ownerParams: definition.GenericParams, fn: fn,
			types: template.types, structs: template.structs, ifaces: template.ifaces}
		if !target.hasGenericOwner(structure, union) {
			continue
		}
		inferred, err := g.inferMethodTargetArguments(target, 1, definition.GenericParams, map[string]valType{}, args, nil)
		if err != nil {
			continue
		}
		structs, ifaces, leave := target.enter()
		typ, err := resolveTypeEnv(target.target, structs, ifaces, inferred)
		leave()
		if err != nil {
			continue
		}
		if found && !owner.same(typ) {
			return valType{}, false
		}
		owner, found = typ, true
	}
	return owner, found
}

// indexAssignmentOwner is indexUseOwner for an assignment to an element of
// name. A value that reads name itself counts through the literal that fixes
// its type, as in selfFreeProbeCall.
func (g *gen) indexAssignmentOwner(name string, initializer ast.Expression, assignment *ast.AssignmentExpression) (valType, bool) {
	target, ok := assignment.Left.(*ast.IndexExpression)
	if !ok || !isIdentifierNamed(target.Object, name) {
		return valType{}, false
	}
	call := &ast.FunctionCall{Arguments: []ast.Expression{target.Index, assignment.Right}}
	if owner, found := g.indexUseOwner(initializer, "IndexMut", "set", call.Arguments); found {
		return owner, true
	}
	probe, ok := selfFreeProbeCall(call, name)
	if !ok {
		return valType{}, false
	}
	return g.indexUseOwner(initializer, "IndexMut", "set", probe.Arguments)
}

func isIdentifierNamed(expr ast.Expression, name string) bool {
	id, ok := expr.(*ast.Identifier)
	return ok && id != nil && id.Name == name
}
