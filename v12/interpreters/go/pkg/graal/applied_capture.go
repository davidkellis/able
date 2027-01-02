package graal

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// A struct's bound on a type made with its parameters (`struct Shelf T where
// Array T: Label`) is kept by its values like the others (spec 10.3.6): the
// choice for it follows those for the parameters in the stored key.

const structWherePrefix = appliedWherePrefix + "struct "

type appliedBound struct {
	value   valType
	classes []string
}

// layoutAppliedBounds are those bounds of a struct for its type arguments.
func layoutAppliedBounds(layout *structLayout) []appliedBound {
	tmpl := layout.template
	_, applied := splitWhere(tmpl.where, tmpl.typeParams)
	if len(applied) == 0 {
		return nil
	}
	if bounds, ok := appliedBoundCache[layout.className]; ok {
		return bounds
	}
	structs, ifaces := captureTemplateScope(tmpl)
	var bounds []appliedBound
	for _, clause := range applied {
		subst, constraints := copyEnv(layout.subst), map[string][]string{}
		if err := appliedDeclarationConstraints(tmpl.home, tmpl.typeParams, []*ast.WhereClauseConstraint{clause}, subst, constraints, structs, ifaces); err != nil {
			return nil // not lowered yet; ask again later
		}
		label := ast.TypeLabel(clause.TypeParam)
		bounds = append(bounds, appliedBound{value: subst[label], classes: constraints[label]})
	}
	appliedBoundCache[layout.className] = bounds
	return bounds
}

// structAppliedValues are the types of those bounds with what was proved for
// them in a method's or an implementation's bindings.
func structAppliedValues(bound map[string]valType) []valType {
	var values []valType
	for {
		value, ok := bound[structWherePrefix+strconv.Itoa(len(values))]
		if !ok {
			return values
		}
		values = append(values, value)
	}
}

func bindStructAppliedValues(bound map[string]valType, values []valType) {
	for i, value := range values {
		bound[structWherePrefix+strconv.Itoa(i)] = value
	}
}

// keptApplied is what a value keeps for those bounds while an implementation
// is applied for its choice.
var keptApplied struct {
	template *interfaceImplTemplate
	values   []valType
}

func (route *implCaptureRoute) withKeptApplied(values []valType) func() {
	previous := keptApplied
	keptApplied.template, keptApplied.values = route.template, values
	return func() { keptApplied = previous }
}
