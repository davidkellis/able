package graal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strconv"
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
	follows       bool // made from those of a union's members
	withdrawn     bool // made to decide about a recursive union that has none
}

// packageIdentity names the package compiled as name. A program without
// imports compiles under its file name, but packages defined at run time
// import it by its package name.
func packageIdentity(name string) string {
	if program := scopedProgram; program != nil && program.packageName != "" && name == program.Entry {
		return program.packageName
	}
	return name
}

func implementationInterface(iface *ifaceLayout, definition *ast.ImplementationDefinition, filename string, index int, target valType, contractKey string) *ifaceLayout {
	copyIface := *iface
	if copyIface.origin == nil {
		copyIface.origin = iface
	}
	declared := "p" + hex.EncodeToString([]byte(packageIdentity(filename))) + fmt.Sprintf("_%d", index)
	copyIface.implementation = &interfaceImplementation{
		id:            declared + dictionarySpecKey(target),
		declarationID: declared,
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
	evidenceReads++
	if iface == nil || iface.implementation == nil {
		return true
	}
	impl := iface.implementation
	if impl.name != "" {
		return false
	}
	if impl.follows {
		return true // the members' own, in its target's types, need not be
	}
	if structBoundCheck > 0 {
		return true
	}
	if visible, decided := constructorChoice(iface); decided {
		return visible
	}
	if activeGlobals == impl.site || slices.Contains(bodyEvidence.implementations, iface) {
		return true
	}
	if impl.private || activeGlobals == nil || activeGlobals.home == nil || impl.site == nil || impl.site.home == nil {
		return false
	}
	return activeGlobals.home.seesImplementation(impl.site, impl.definition, iface.home) || currentImportRegion().seesImplementation(impl.site, impl.definition, iface.home)
}

// programEntry is the package whose main the program runs.
var programEntry *pkgScope

func implementationIdentity(iface *ifaceLayout) string {
	if iface.isOpaqueProof {
		return "$opaque"
	}
	if iface.implementation != nil {
		return iface.implementation.id
	}
	return ""
}

// carriesDictionaries reports whether value or a part of it has any.
func carriesDictionaries(value valType) bool {
	return len(value.dictionaries) != 0 || slices.ContainsFunc(value.arguments, carriesDictionaries) ||
		slices.ContainsFunc(value.variants, carriesDictionaries) || value.elem != nil && carriesDictionaries(*value.elem)
}

func dictionarySpecKey(value valType) string {
	if !carriesDictionaries(value) {
		return ""
	}
	var keys []string
	for _, dictionary := range value.dictionaries {
		keys = append(keys, dictionary.className+":"+implementationIdentity(dictionary))
	}
	for index, argument := range value.arguments {
		if key := dictionarySpecKey(argument); key != "" {
			keys = append(keys, "argument:"+strconv.Itoa(index)+":"+key)
		}
	}
	for index, variant := range value.variants {
		if key := dictionarySpecKey(variant); key != "" {
			keys = append(keys, "variant:"+strconv.Itoa(index)+":"+key)
		}
	}
	if value.elem != nil {
		if key := dictionarySpecKey(*value.elem); key != "" {
			keys = append(keys, "element:"+key)
		}
	}
	slices.Sort(keys)
	digest := sha256.Sum256([]byte(strings.Join(slices.Compact(keys), "\n")))
	return "_dict_" + hex.EncodeToString(digest[:16])
}
