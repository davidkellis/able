package graal

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// dynamicName is a name that `dynimport` can ask a package for (spec 13.4).
type dynamicName struct {
	name    string
	private bool
	// What the name stands for when the package only exports it: a name of
	// another package, or with the name `*` every public name of that package.
	pkg, original string
}

// dynamicImportNames lists what the module declares and exports. Overloads
// are public when one of them is.
func dynamicImportNames(module *ast.Module) []dynamicName {
	var names []dynamicName
	add := func(id *ast.Identifier, private bool) {
		if id == nil {
			return
		}
		for i := range names {
			if names[i].name == id.Name && names[i].pkg == "" {
				names[i].private = names[i].private && private
				return
			}
		}
		names = append(names, dynamicName{name: id.Name, private: private})
	}
	for _, node := range module.Body {
		switch n := node.(type) {
		case *ast.FunctionDefinition:
			add(n.ID, n.IsPrivate)
		case *ast.ExternFunctionBody:
			if n.Signature != nil {
				add(n.Signature.ID, n.Signature.IsPrivate)
			}
		case *ast.StructDefinition:
			add(n.ID, n.IsPrivate)
		case *ast.UnionDefinition:
			add(n.ID, n.IsPrivate)
		case *ast.InterfaceDefinition:
			add(n.ID, n.IsPrivate)
		case *ast.TypeAliasDefinition:
			add(n.ID, n.IsPrivate)
		case *ast.ImplementationDefinition:
			add(n.ImplName, n.IsPrivate)
		case *ast.MethodsDefinition:
			for _, function := range n.Definitions {
				if !methodIsStatic(function, n.TargetType) {
					add(function.ID, function.IsPrivate)
				}
			}
		case *ast.AssignmentExpression:
			for _, name := range globalPatternNames(n.Left) {
				add(name, n.IsPrivate)
			}
		}
	}
	for _, export := range module.Exports {
		if export.IsWildcard {
			names = append(names, dynamicName{name: "*", pkg: joinPath(export.PackagePath), original: "*"})
		} else if export.Name != nil {
			names = append(names, exportedImports(module, export.Name.Name)...)
		}
	}
	return names
}

// exportedImports finds the packages that the exported name may come from: the
// one whose import lists it, else those imported whole and the kernel.
func exportedImports(module *ast.Module, name string) []dynamicName {
	open := []dynamicName{{name: name, pkg: kernelPackage, original: name}}
	for _, imp := range module.Imports {
		if imp == nil {
			continue
		}
		pkg := joinPath(imp.PackagePath)
		if imp.IsWildcard {
			open = append(open, dynamicName{name: name, pkg: pkg, original: name})
		}
		for _, selector := range imp.Selectors {
			if selector == nil || selector.Name == nil {
				continue
			}
			local := selector.Name
			if selector.Alias != nil {
				local = selector.Alias
			}
			if local.Name == name {
				return []dynamicName{{name: name, pkg: pkg, original: selector.Name.Name}}
			}
		}
	}
	return open
}

// mergeDynamicNames keeps the names of earlier definitions of the package that
// this one does not define again.
func mergeDynamicNames(prior, incoming []dynamicName) []dynamicName {
	defined := map[string]bool{}
	for _, name := range incoming {
		if name.pkg == "" {
			defined[name.name] = true
		}
	}
	seen := map[dynamicName]bool{}
	var merged []dynamicName
	for _, name := range append(append([]dynamicName(nil), prior...), incoming...) {
		if name.pkg == "" && defined[name.name] && !containsName(incoming, name) || seen[name] {
			continue
		}
		seen[name] = true
		merged = append(merged, name)
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].name < merged[j].name })
	return merged
}

func containsName(names []dynamicName, want dynamicName) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

func encodeDynamicNames(out *strings.Builder, names []dynamicName) {
	encode := base64.RawStdEncoding.EncodeToString
	for _, name := range names {
		access := "public"
		if name.private {
			access = "private"
		}
		fmt.Fprintf(out, "X\t%s\t%s\t%s\t%s\n", encode([]byte(name.name)), encode([]byte(access)), encode([]byte(name.pkg)), encode([]byte(name.original)))
	}
}

func decodeDynamicName(parts []string) (dynamicName, error) {
	var values [4]string
	for i := range values {
		value, err := base64.RawStdEncoding.DecodeString(parts[i+1])
		if err != nil {
			return dynamicName{}, fmt.Errorf("invalid dynamic name encoding: %w", err)
		}
		values[i] = string(value)
	}
	return dynamicName{name: values[0], private: values[1] == "private", pkg: values[2], original: values[3]}, nil
}
