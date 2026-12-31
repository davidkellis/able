package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// Reuse a parent representation only when its declaration, full logical type
// and emitted class agree. The loader also verifies its dependency closure.
func appendForeignNominalMetadata(classes map[string][]byte, arrays map[string]valType) {
	identities := map[string]map[string]bool{}
	note := func(value valType) {
		if _, emitted := classes[value.class+".class"]; !emitted {
			return
		}
		if identities[value.class] == nil {
			identities[value.class] = map[string]bool{}
		}
		identities[value.class][nominalClassIdentity(value)] = true
	}
	for _, layout := range allStructs {
		if layout.primitiveType == nil {
			note(layoutSelfType(layout))
		}
	}
	for _, iface := range allIfaces {
		note(valType{kind: kindInterface, class: iface.className, arguments: iface.args})
	}
	for _, layout := range allUnions {
		note(unionType(layout))
	}
	for _, value := range funcIfaces {
		note(value)
	}
	for class, elem := range arrays {
		copy := elem
		note(valType{kind: kindArray, class: class, elem: &copy})
	}
	for _, family := range generatorFamilies {
		note(family.typ)
		note(family.end)
	}
	// Dynamic globals retain their native representations across compilations.
	// Iterators and ranges can occur here without a source nominal declaration.
	for _, field := range globalFields {
		if field.dynamic != nil && field.ready && field.emitted() {
			note(field.typ)
		}
	}
	// Checked projection methods are compiler-owned executable dependencies of
	// native field setters. Sharing still requires identical images and a fully
	// verified graph; a Program reference continues to reject reuse.
	for class := range semanticProjectionClasses {
		if _, emitted := classes[class+".class"]; emitted {
			identities[class] = map[string]bool{"semantic-projection:" + class: true}
		}
	}
	for name := range classes {
		if class, _ := strings.CutSuffix(name, ".class"); strings.HasPrefix(class, slotClassPrefix) {
			identities[class] = map[string]bool{"interface-slot:" + class: true}
		}
	}
	lines := strings.Split(strings.TrimSuffix(string(classes[interfaceProofsPath]), "\n"), "\n")
	header, rows := lines[0], lines[1:]
	for _, layout := range allStructs {
		if layout.foreignImage != "" {
			identity := foreignTypeIdentity(layoutSelfType(layout), map[string]bool{})
			rows = append(rows, strings.Join([]string{"E", strings.ReplaceAll(layout.className, "/", "."), identity, layout.foreignImage}, "\t"))
		}
	}
	for class, names := range identities {
		if len(names) != 1 {
			continue // A shared storage shape alone cannot establish logical identity.
		}
		for identity := range names {
			digest := fmt.Sprintf("%x", sha256.Sum256(classes[class+".class"]))
			rows = append(rows, strings.Join([]string{"C", strings.ReplaceAll(class, "/", "."), identity, digest}, "\t"))
		}
	}
	sort.Strings(rows)
	classes[interfaceProofsPath] = []byte(header + "\n" + strings.Join(rows, "\n") + "\n")
}

// Shared outer helpers do not establish the identity of nested nominal leaves.
func foreignSlotClasses(slot ifaceMethod) string {
	seen := map[string]bool{}
	classes := map[string]bool{}
	var visit func(valType)
	visit = func(value valType) {
		key := fmt.Sprint(value.kind) + ":" + value.class
		if seen[key] {
			return
		}
		seen[key] = true
		switch value.kind {
		case kindStruct, kindInterface, kindUnion, kindFunc, kindArray, kindIter:
			classes[strings.ReplaceAll(value.class, "/", ".")] = true
		}
		if value.elem != nil {
			visit(*value.elem)
		}
		for _, arg := range value.arguments {
			visit(arg)
		}
		if value.kind == kindUnion {
			if layout := unionValueLayout(value); layout != nil {
				for _, variant := range layout.variants {
					visit(variant)
				}
			}
		}
	}
	for _, param := range slot.params {
		visit(param)
	}
	if !slot.selfRet {
		visit(slot.ret)
	}
	var ordered []string
	for class := range classes {
		ordered = append(ordered, class)
	}
	sort.Strings(ordered)
	return strings.Join(ordered, ",")
}

// nominalClassIdentity is the logical identity an emitted class proves. A
// function interface class is an erased ABI shape (`?String -> void` and
// `?Error -> void` are both Fn1_Outcome_void), and its image pins that shape,
// so its identity is the shape: the logical type that registered it depends on
// lowering order, which differs between an owner and its scoped helpers.
func nominalClassIdentity(value valType) string {
	if value.kind == kindFunc {
		if _, shape := funcIfaces[value.class]; shape {
			return "function-abi:" + value.class
		}
	}
	return foreignTypeIdentity(value, map[string]bool{})
}
