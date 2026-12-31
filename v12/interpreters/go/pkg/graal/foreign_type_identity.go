package graal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

// Class names describe one artifact's storage. Foreign identities instead use
// declaration provenance and logical arguments, independently of JVM prefixes.
func foreignIdentity(parts []string) string {
	encoded, _ := json.Marshal(parts)
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func foreignCarrierOrigin(layout *structLayout, seen map[string]bool) string {
	return foreignCarrierOriginBound(layout, nominalArguments(valType{}, layout), seen)
}

func foreignCarrierOriginBound(layout *structLayout, args []valType, seen map[string]bool) string {
	parts := []string{"struct", layout.declaration, layout.name}
	if !seen[layout.className] && layout.template != nil {
		seen[layout.className] = true
		defer delete(seen, layout.className)
		for _, arg := range args {
			parts = append(parts, foreignTypeIdentity(arg, seen))
		}
	}
	return foreignIdentity(parts)
}

func foreignInterfaceFamily(iface *ifaceLayout) string {
	declaration := iface.declaration
	for source := iface; declaration == "" && source != nil; {
		declaration = source.declaration
		if source.origin != nil {
			source = source.origin
		} else {
			source = source.template
		}
	}
	return foreignIdentity([]string{"interface", declaration, iface.name})
}

func foreignInterfaceIdentity(iface *ifaceLayout) string {
	return foreignInterfaceIdentitySeen(iface, map[string]bool{})
}

func foreignInterfaceIdentitySeen(iface *ifaceLayout, seen map[string]bool) string {
	parts := []string{}
	for source := iface; source != nil; {
		if len(source.args) != 0 {
			for _, arg := range source.args {
				parts = append(parts, foreignTypeIdentity(arg, seen))
			}
			break
		}
		if source.origin != nil {
			source = source.origin
		} else {
			source = source.template
		}
	}
	return foreignInterfaceFamily(iface) + ":" + foreignIdentity(parts)
}

func foreignTypeIdentity(value valType, seen map[string]bool) string {
	switch value.kind {
	case kindStruct:
		if layout := allStructs[value.class]; layout != nil {
			return "struct:" + foreignCarrierOriginBound(layout, nominalArguments(value, layout), seen)
		}
	case kindInterface:
		if iface := allIfaces[value.class]; iface != nil {
			if len(value.arguments) != 0 {
				copy := *iface
				copy.args = value.arguments
				iface = &copy
			}
			return "interface:" + foreignInterfaceIdentitySeen(iface, seen)
		}
	case kindUnion:
		if layout := unionValueLayout(value); layout != nil {
			parts := []string{"union", layout.source, layout.name}
			if template := layout.declaration; template != nil {
				parts[2] = template.name
				for _, arg := range unionArguments(value, layout) {
					parts = append(parts, foreignTypeIdentity(arg, seen))
				}
			} else if layout.source == "" {
				parts = []string{"union"}
				for _, member := range layout.variants {
					parts = append(parts, foreignTypeIdentity(member, seen))
				}
				sort.Strings(parts[1:])
			}
			return foreignIdentity(parts)
		}
	case kindFunc:
		shape := functionShape(value)
		parts := []string{"function"}
		for _, param := range shape.params {
			parts = append(parts, foreignTypeIdentity(param, seen))
		}
		parts = append(parts, foreignTypeIdentity(shape.ret, seen))
		return foreignIdentity(parts)
	}
	if value.elem != nil {
		return foreignIdentity([]string{fmt.Sprint(value.kind), foreignTypeIdentity(*value.elem, seen)})
	}
	return typeIdentity(value)
}

func foreignSelfReturnIdentity(slot ifaceMethod) string {
	if slot.selfRet {
		return foreignTypeIdentity(slot.ret, map[string]bool{})
	}
	return ""
}

// Namespace ownership follows a declaration slot, not each generated loader.
// Method bodies and privacy may replace that slot without retaining its history.
func foreignProofSymbol(iface *ifaceLayout) string {
	if iface.implementation == nil || iface.implementation.definition == nil {
		return iface.className
	}
	def := iface.implementation.definition
	header, _ := json.Marshal([]any{def.TargetType, def.InterfaceName, def.InterfaceArgs, def.GenericParams, def.WhereClause, def.ImplName})
	return iface.className + ":" + foreignIdentity([]string{string(header)})
}
