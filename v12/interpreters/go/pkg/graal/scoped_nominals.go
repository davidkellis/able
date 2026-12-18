package graal

import (
	"fmt"
	"strings"
)

type scopedNominalImage struct {
	Identity string `json:"identity"`
	Digest   string `json:"digest"`
}

// Native owner capabilities retain executable nominal bodies only when the
// complete emitted representation is identical. Newly demanded ABI shapes keep
// the ordinary checked graph path rather than borrowing an incomplete class.
func scopedNominalMetadata(classes map[string][]byte) error {
	if !scopedCallsNeeded && len(incomingScopedProgram) == 0 {
		return nil
	}
	if scopedProgram == nil {
		return fmt.Errorf("scoped nominal owner is unavailable")
	}
	lines := strings.Split(string(classes[interfaceProofsPath]), "\n")
	if len(incomingScopedProgram) == 0 {
		scopedProgram.Nominals = map[string]scopedNominalImage{}
		native := scopedNativeNominals()
		for _, line := range lines {
			parts := strings.Split(line, "\t")
			if len(parts) == 4 && parts[0] == "C" && native[parts[1]] {
				scopedProgram.Nominals[parts[1]] = scopedNominalImage{parts[2], parts[3]}
			}
		}
		return nil
	}
	for index, line := range lines {
		parts := strings.Split(line, "\t")
		if len(parts) != 4 || parts[0] != "C" {
			continue
		}
		original, found := scopedProgram.Nominals[parts[1]]
		if found && original.Identity == parts[2] && original.Digest == parts[3] {
			parts[0] = "E"
			lines[index] = strings.Join(parts, "\t")
		}
	}
	classes[interfaceProofsPath] = []byte(strings.Join(lines, "\n"))
	return nil
}

func scopedNativeNominals() map[string]bool {
	classes, seen := map[string]bool{}, map[string]bool{}
	var visit func(valType)
	visit = func(value valType) {
		key := scopedNominalVisitKey(value)
		if seen[key] {
			return
		}
		seen[key] = true
		classes[strings.ReplaceAll(value.class, "/", ".")] = true
		if value.elem != nil {
			visit(*value.elem)
		}
		for _, arg := range value.arguments {
			visit(arg)
		}
		if layout := allStructs[value.class]; layout != nil {
			for _, field := range layout.fields {
				visit(field.typ)
			}
			for _, method := range layout.methodImpls {
				if method.iface != nil {
					visit(valType{kind: kindInterface, class: method.iface.className})
				}
			}
		}
		if iface := allIfaces[value.class]; iface != nil {
			for _, method := range iface.methods {
				for _, param := range method.params {
					visit(param)
				}
				visit(method.ret)
			}
		}
		if value.kind == kindUnion {
			if layout := unionValueLayout(value); layout != nil {
				for _, variant := range layout.variants {
					visit(variant)
				}
			}
		}
	}
	// Captured late slots need the concrete storage representation. Their
	// growing interface ABI stays in the specialization loader; recursively
	// borrowing unrelated dictionaries would also demand unused generator ABI.
	storageSeen := map[string]bool{}
	var storage func(valType)
	storage = func(value valType) {
		key := scopedNominalVisitKey(value)
		if storageSeen[key] {
			return
		}
		storageSeen[key] = true
		classes[strings.ReplaceAll(value.class, "/", ".")] = true
		if value.elem != nil {
			storage(*value.elem)
		}
		for _, arg := range value.arguments {
			storage(arg)
		}
		if layout := allStructs[value.class]; layout != nil {
			for _, field := range layout.fields {
				storage(field.typ)
			}
		}
	}
	for _, view := range interfaceViews {
		if view.captured && view.value.kind == kindStruct && len(view.layout.genericImpls) != 0 {
			storage(view.value)
		}
	}
	for _, field := range globalFields {
		if field.ready && field.emitted() {
			if field.dynamic == nil {
				visit(field.typ)
			} else {
				storage(field.typ)
			}
		}
	}
	for _, external := range javaExternDefinitions {
		for _, param := range external.sig.params {
			visit(param)
		}
		visit(external.sig.ret)
	}
	return classes
}

// scopedNominalVisitKey names everything a visit reads: two types with the
// same class but other elements or arguments (futures, arrays, unions) must
// both be visited, or the collected set depends on map iteration order.
func scopedNominalVisitKey(value valType) string {
	var b strings.Builder
	var write func(valType)
	write = func(value valType) {
		fmt.Fprintf(&b, "%d:%s", value.kind, value.class)
		if value.elem != nil {
			b.WriteByte('(')
			write(*value.elem)
			b.WriteByte(')')
		}
		for _, group := range [][]valType{value.arguments, value.variants} {
			b.WriteByte('<')
			for _, item := range group {
				write(item)
				b.WriteByte(',')
			}
			b.WriteByte('>')
		}
	}
	write(value)
	return b.String()
}
