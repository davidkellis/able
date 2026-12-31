package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// nilCheckedType is the type of a read of a variable: its declared type, less
// nil where a condition established that it is not nil (spec 8.1.1).
func (g *gen) nilCheckedType(id *ast.Identifier, declared valType) (valType, error) {
	if id.NilCheck != ast.NilExcluded || activeGlobals != nil && activeGlobals.byID[id.Name] != nil {
		return declared, nil
	}
	if declared.kind != kindOption && declared.kind != kindUnion {
		return declared, nil
	}
	isNil := func(typ valType) bool { return typ.kind == kindNil }
	if declared.kind == kindOption && !slices.ContainsFunc(patternAlternatives(*declared.elem), isNil) {
		return *declared.elem, nil
	}
	alternatives := patternAlternatives(declared)
	rest := make([]valType, 0, len(alternatives))
	for _, alternative := range alternatives {
		if alternative.kind != kindNil {
			rest = append(rest, alternative)
		}
	}
	if len(rest) == 0 || len(rest) == len(alternatives) {
		return declared, nil
	}
	return g.unionOf(rest)
}

// emitNilChecked takes nil out of the variable's value on the stack.
func (g *gen) emitNilChecked(id *ast.Identifier, declared valType) (valType, error) {
	checked, err := g.nilCheckedType(id, declared)
	if err != nil || checked.same(declared) {
		return declared, err
	}
	if declared.kind == kindOption && checked.same(*declared.elem) {
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(checked)
		return checked, nil
	}
	return checked, g.emitResidualBinding(declared, checked)
}
