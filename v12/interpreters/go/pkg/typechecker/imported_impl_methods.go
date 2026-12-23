package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func importedPackageNames(imports []*ast.ImportStatement) []string {
	var names []string
	for _, imp := range imports {
		if imp != nil {
			names = append(names, joinImportPath(imp.PackagePath))
		}
	}
	return names
}

// implementationImported reports an implementation declared here or by a
// package imported here (§13.5); others reach a module only through the
// packages its imports import.
func (c *Checker) implementationImported(spec ImplementationSpec) bool {
	if spec.Package == "" || spec.Package == c.packageName || spec.Package == kernelPackageName || slices.Contains(c.importedPackages, spec.Package) {
		return true
	}
	for _, frame := range c.blockImports {
		if slices.Contains(frame.packages, spec.Package) {
			return true
		}
	}
	return false
}

// selectImportedMethod decides between equally specific implementations by
// the ones in scope at the call (§9.4 step 2).
func (c *Checker) selectImportedMethod(contenders []implementationMethodCandidate, object Type, name string) (FunctionType, int, bool, string) {
	var imported []implementationMethodCandidate
	for _, candidate := range contenders {
		if c.implementationImported(candidate.match.spec) {
			imported = append(imported, candidate)
		}
	}
	if len(imported) == 1 {
		selected := imported[0]
		c.lastMethodSelection = methodSelectionForImplementation(selected.match.spec)
		return selected.method, selected.score, true, ""
	}
	if len(imported) == 0 {
		var packages []string
		for _, candidate := range contenders {
			packages = append(packages, "`import "+candidate.match.spec.Package+"`")
		}
		return FunctionType{}, -1, false, fmt.Sprintf("method '%s' of %s is not in scope; add %s", name, formatType(object), strings.Join(uniqueSortedStrings(packages), " or "))
	}
	matches := make([]implementationMatch, len(imported))
	sameInterface := true
	for i, candidate := range imported {
		matches[i] = candidate.match
		matches[i].substitution, matches[i].actualArgs = nil, nil
		sameInterface = sameInterface && candidate.match.spec.InterfaceName == imported[0].match.spec.InterfaceName
	}
	if !sameInterface {
		var labels []string
		for _, match := range matches {
			labels = append(labels, formatImplementationCandidateLabelForAmbiguity(match.spec, object, nil))
		}
		return FunctionType{}, -1, false, fmt.Sprintf("ambiguous method '%s' for %s: %s; call it through its interface, as in `%s.%s(value, ...)`",
			name, formatType(object), strings.Join(uniqueSortedStrings(labels), ", "), matches[0].spec.InterfaceName, name)
	}
	iface := InterfaceType{InterfaceName: matches[0].spec.InterfaceName}
	if res := c.interfaceFromName(iface.InterfaceName); res.err == "" && res.iface.InterfaceName != "" {
		iface = res.iface
	}
	return FunctionType{}, -1, false, formatAmbiguousImplementationDetail(iface, object, matches)
}

// onlyImportedMatch is the one match in scope among equally specific ones.
func (c *Checker) onlyImportedMatch(matches []implementationMatch) *implementationMatch {
	var chosen *implementationMatch
	for i := range matches {
		if !c.implementationImported(matches[i].spec) {
			continue
		}
		if chosen != nil {
			return nil
		}
		chosen = &matches[i]
	}
	return chosen
}
