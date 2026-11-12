package graal

import "able/interpreter-go/pkg/ast"

// A copied definition retains its declaration, including generic arity. Its
// local value spelling is not a type name in the caller's type namespace.
type definitionFactory struct {
	structure *structTemplate
	union     *unionTemplate
}

var definitionFactories map[string]definitionFactory

func (g *gen) definitionFactoryTarget(name string) (definitionFactory, bool) {
	var typ valType
	if bound, ok := g.lookupBinding(name); ok {
		typ = bound.typ
	} else if activeGlobals != nil {
		if field := activeGlobals.byID[name]; field != nil && field.infer() == nil {
			typ = field.typ
		}
	}
	owner, ok := definitionFactories[typ.class]
	return owner, ok && typ.kind == kindDefinition
}

func (owner definitionFactory) parameters() []string {
	if owner.structure != nil {
		return owner.structure.typeParams
	}
	return owner.union.params
}

func (g *gen) applyDefinitionFactory(owner definitionFactory, explicit []ast.TypeExpression) (valType, error) {
	args := make([]valType, len(explicit))
	for i, argument := range explicit {
		typ, err := g.typeOf(argument)
		if err != nil {
			return valType{}, err
		}
		args[i] = typ
	}
	if owner.structure != nil {
		layout, err := instantiateStruct(owner.structure, args, g.structs, g.ifaces)
		if err != nil {
			return valType{}, err
		}
		return layoutSelfType(layout), nil
	}
	return instantiateUnion(owner.union, args, g.structs, g.ifaces)
}
