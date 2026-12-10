package graal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A dictionary's identity includes its implementation site. Two packages can
// capture different private implementations of the same nominal/interface pair.
type interfaceImplementation struct {
	id            string
	declarationID string
	filename      string
	family        *interfaceImplTemplate
	site          *globalScope
	private       bool
	name          string
	target        valType
	definition    *ast.ImplementationDefinition
	pattern       *callableShape
	generic       bool
	contextual    bool
}

func implementationInterface(iface *ifaceLayout, definition *ast.ImplementationDefinition, filename string, index int, target valType, contractKey string) *ifaceLayout {
	copyIface := *iface
	if copyIface.origin == nil {
		copyIface.origin = iface
	}
	copyIface.implementation = &interfaceImplementation{
		id:            "p" + hex.EncodeToString([]byte(filename)) + fmt.Sprintf("_%d", index) + dictionarySpecKey(target),
		declarationID: "p" + hex.EncodeToString([]byte(filename)) + fmt.Sprintf("_%d", index),
		filename:      filename,
		site:          activeGlobals, private: definition.IsPrivate,
		target:     target,
		definition: definition,
		contextual: contractKey != "",
	}
	if contractKey != "" {
		digest := sha256.Sum256([]byte(contractKey))
		copyIface.implementation.id += fmt.Sprintf("_%x", digest[:12])
	}
	if definition.ImplName != nil {
		copyIface.implementation.name = definition.ImplName.Name
	}
	return &copyIface
}

func implementationVisible(iface *ifaceLayout) bool {
	if iface == nil || iface.implementation == nil {
		return true
	}
	impl := iface.implementation
	if impl.name != "" {
		return false
	}
	if structBoundCheck > 0 {
		return true
	}
	if activeGlobals == impl.site || slices.Contains(bodyEvidence, iface) {
		return true
	}
	if impl.private || activeGlobals == nil || activeGlobals.home == nil || impl.site == nil || impl.site.home == nil {
		return false
	}
	want := impl.site.home
	seen := map[*pkgScope]bool{}
	var imported func(*pkgScope) bool
	imported = func(scope *pkgScope) bool {
		if scope == nil || seen[scope] {
			return false
		}
		seen[scope] = true
		if scope == want {
			return true
		}
		for _, dependency := range scope.imports {
			if imported(dependency) {
				return true
			}
		}
		return false
	}
	if imported(activeGlobals.home) {
		return true
	}
	// Stdlib generic code (an Enumerable default in able.core.iteration) is
	// compiled for types the program chose and needs the stdlib's own impls
	// for them (`impl Default for Array T` in able.collections.array), which
	// its package does not import. Those public stdlib impls count when the
	// program reaches them from one of its roots (the entry package, or a test
	// package the test runner loads without importing it). User packages keep
	// strict scoping.
	if !strings.HasPrefix(want.full, "able.") {
		return false
	}
	for _, root := range programRoots {
		if root != activeGlobals.home && imported(root) {
			return true
		}
	}
	return false
}

// programEntry is the package whose main the program runs.
var programEntry *pkgScope

// programRoots are the entry package and the loaded packages no other
// package imports.
var programRoots []*pkgScope

func unimportedPackages(order []*pkgScope, entry *pkgScope) []*pkgScope {
	importedBy := map[*pkgScope]bool{}
	for _, scope := range order {
		for _, dependency := range scope.imports {
			importedBy[dependency] = true
		}
	}
	roots := []*pkgScope{entry}
	for _, scope := range order {
		if scope != entry && !importedBy[scope] {
			roots = append(roots, scope)
		}
	}
	return roots
}

func implementationIdentity(iface *ifaceLayout) string {
	if iface.isOpaqueProof {
		return "$opaque"
	}
	if iface.implementation != nil {
		return iface.implementation.id
	}
	return ""
}

func dictionarySpecKey(value valType) string {
	set := map[string]bool{}
	for _, dictionary := range value.dictionaries {
		set[dictionary.className+":"+implementationIdentity(dictionary)] = true
	}
	for index, argument := range value.arguments {
		if key := dictionarySpecKey(argument); key != "" {
			set[fmt.Sprintf("argument:%d:%s", index, key)] = true
		}
	}
	for index, variant := range value.variants {
		if key := dictionarySpecKey(variant); key != "" {
			set[fmt.Sprintf("variant:%d:%s", index, key)] = true
		}
	}
	if value.elem != nil {
		if key := dictionarySpecKey(*value.elem); key != "" {
			set["element:"+key] = true
		}
	}
	if len(set) == 0 {
		return ""
	}
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	digest := sha256.Sum256([]byte(strings.Join(keys, "\n")))
	return "_dict_" + hex.EncodeToString(digest[:16])
}
