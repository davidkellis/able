package typechecker

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

// ambiguousOverloadMessage is the §7.7 diagnostic for a call or method that
// several equally specific definitions match.
func ambiguousOverloadMessage(labels []string) string {
	return "typechecker: ambiguous overload; candidates: " + strings.Join(labels, ", ")
}

// functionTypeLabel renders a candidate's declared signature, or its type
// when it has no source definition.
func functionTypeLabel(name string, fn FunctionType) string {
	if fn.Definition != nil && fn.Definition.ID != nil {
		return ast.FunctionLabel(fn.Definition)
	}
	return name + formatTypeForReturnDiagnostic(fn)
}

func functionTypeLabels(name string, fns []FunctionType) []string {
	labels := make([]string, len(fns))
	for i, fn := range fns {
		labels[i] = functionTypeLabel(name, fn)
	}
	return labels
}

// tiedOverloadLabels lists the candidates no other candidate beats.
func tiedOverloadLabels(name string, candidates []overloadCandidate) []string {
	var tied []FunctionType
	for i, candidate := range candidates {
		beaten := false
		for j, other := range candidates {
			beaten = beaten || i != j && compareOverloadCandidates(other, candidate) > 0
		}
		if !beaten {
			tied = append(tied, candidate.fn)
		}
	}
	return functionTypeLabels(name, tied)
}

// methodSetLabel names a method with its owner: `pkg.Type.name(Self) -> R`.
func methodSetLabel(owner MethodSelection, pkg, name string, fn FunctionType) string {
	label := functionTypeLabel(name, fn)
	if owner.Target != nil {
		label = nominalBaseName(owner.Target) + "." + label
	}
	if pkg != "" {
		label = pkg + "." + label
	}
	return label
}
