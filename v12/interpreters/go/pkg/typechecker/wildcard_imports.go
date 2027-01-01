//go:build !(js && wasm)

package typechecker

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Spec 13.4: two wildcard imports may bring one name with different meanings.
// Neither binds it; only a use of it is an error. The package's own names and
// the names of selective imports come before wildcards.

// wildcardNames are the names that wildcard imports do not bind, and among them
// those that several bring, with the packages.
type wildcardNames struct {
	hidden    map[string]bool
	ambiguous map[string][]string
}

func (pc *ProgramChecker) wildcardNames(imports []*ast.ImportStatement, own map[string]bool) wildcardNames {
	names := wildcardNames{hidden: map[string]bool{}}
	for name := range own {
		names.hidden[name] = true
	}
	wildcards := 0
	for _, imp := range imports {
		if imp == nil {
			continue
		}
		if imp.IsWildcard {
			wildcards++
		}
		for _, name := range ast.SelectedNames(imp) {
			names.hidden[name] = true
		}
	}
	if wildcards < 2 {
		return names
	}
	bound := map[string]string{}
	seen := map[string]bool{}
	for _, imp := range imports {
		pkg := ""
		if imp != nil {
			pkg = joinImportPath(imp.PackagePath)
		}
		export := pc.exports[pkg]
		if imp == nil || !imp.IsWildcard || export == nil || seen[pkg] {
			continue
		}
		seen[pkg] = true
		symbols := make(map[string]Type, len(export.symbols))
		for name, typ := range export.symbols {
			symbols[name] = typ
		}
		pc.addReexportsToSymbols(pkg, symbols)
		for name := range symbols {
			if len(names.ambiguous[name]) != 0 {
				names.ambiguous[name] = append(names.ambiguous[name], pkg)
			} else if names.hidden[name] {
				continue
			} else if other, taken := bound[name]; !taken {
				bound[name] = pkg
			} else if pc.wildcardsDisagree(name, other, pkg) {
				if names.ambiguous == nil {
					names.ambiguous = map[string][]string{}
				}
				names.ambiguous[name] = []string{other, pkg}
			}
		}
	}
	for name := range names.ambiguous {
		names.hidden[name] = true
	}
	return names
}

func (pc *ProgramChecker) wildcardsDisagree(name, left, right string) bool {
	a, b := explicitImport{left, name}, explicitImport{right, name}
	first, _ := pc.symbolType(a)
	second, _ := pc.symbolType(b)
	if isNamedImplementationNamespaceType(first) || isNamedImplementationNamespaceType(second) {
		return !sameNamedImplementation(first, second)
	}
	if one, other := pc.exports[left].methodFunctions[name], pc.exports[right].methodFunctions[name]; one != nil && other != nil {
		if _, ok := combineMethodFunctions(one, other); ok {
			return false // one overloaded name (spec 7.7)
		}
	}
	return pc.differentDefinitions(a, b)
}

// AmbiguousImportMessage names the packages that bring name, and how to choose.
func AmbiguousImportMessage(name string, packages []string) string {
	packages = slices.Clone(packages)
	slices.Sort(packages)
	last := packages[len(packages)-1]
	return fmt.Sprintf("'%s' comes from the wildcard imports of %s; import the one you mean by name (`import %s.{%s}`), or import the package and write `%s.%s`",
		name, strings.Join(packages, " and "), last, name, last[strings.LastIndex(last, ".")+1:], name)
}

var unknownNameMessage = regexp.MustCompile(`\b(?:undefined|unknown) [a-z ]*'([^']+)'`)

// explainAmbiguousImports rewrites the reports about names that no import binds
// because two wildcard imports bring them.
func explainAmbiguousImports(diags []Diagnostic, ambiguous map[string][]string) {
	if len(ambiguous) == 0 {
		return
	}
	for i := range diags {
		if match := unknownNameMessage.FindStringSubmatch(diags[i].Message); match != nil && len(ambiguous[match[1]]) != 0 {
			diags[i].Message = "typechecker: " + AmbiguousImportMessage(match[1], ambiguous[match[1]])
		}
	}
}
