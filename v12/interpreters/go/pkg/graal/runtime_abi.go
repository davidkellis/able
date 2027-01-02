package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

const runtimeABIPath = "META-INF/able-jvm-runtime"
const kernelArrayABIPath = "META-INF/able-jvm-kernel-arrays"

// Compiler-owned runtime capabilities share identity. Ordinary nominal classes
// use the separate declaration, class image and dependency-closure proof.
func runtimeABIMetadata(classes map[string][]byte, structs map[string]*structLayout) []byte {
	names := map[string]bool{"able/prog/NativeProcess": true, "able/prog/Terminal": true, "able/prog/NativeOS": true, "able/prog/NativeOS$Failure": true, "able/prog/FileHandle": true, "able/prog/FileSystem": true, "able/prog/FileSystem$Removal": true, "able/prog/FileSystem$CopyTree": true, "able/prog/FileText": true, "able/prog/ProcessIO": true, "able/prog/ProcessIO$Identity": true, processStateClass: true, processStateClass + "$ResolvedPath": true, rawSyncClass: true, hostHandlesClass: true, hostHandlesClass + "$Handle": true, hostHandlesClass + "$IoHandle": true, hostHandlesClass + "$ProcHandle": true, raisedClass: true, errorClass: true, outcomeClass: true, unitClass: true, nominalFieldsClass: true, fieldValueClass: true, fieldTextClass: true}
	names[kernelErrorWrapperClass] = true
	names[limitsClass], names[sizesClass] = true, true
	names[parseSpanClass] = true
	names[graphemeClass] = true
	for _, name := range []string{truthClass, interfaceViewClass, semanticOwnerClass, semanticErrorViewClass,
		cellLongClass, cellFloatClass, cellDoubleClass, cellBoolClass, cellRefClass, globalErrorClass} {
		names[name] = true
	}
	for path := range dynClasses {
		if strings.HasSuffix(path, ".class") {
			names[strings.TrimSuffix(path, ".class")] = true
		}
	}
	for path := range classes {
		if (strings.HasPrefix(path, foreignInterfacesClass) || strings.HasPrefix(path, "able/prog/ForeignInterfaceCalls")) && strings.HasSuffix(path, ".class") {
			names[strings.TrimSuffix(path, ".class")] = true
		}
	}
	// Root bootstrap declarations and pending dependency runtime declarations
	// are separate inventories. Both must participate in loader identity checks.
	for _, scope := range []map[string]*structLayout{structs, allStructs} {
		for _, layout := range scope {
			if (layout.ambient || layout.runtimeErrorBoundary) && layout.implementsError {
				names[layout.className] = true
			}
		}
	}
	var ordered []string
	for name := range names {
		if _, emitted := classes[name+".class"]; emitted {
			ordered = append(ordered, name)
		}
	}
	sort.Strings(ordered)
	var out strings.Builder
	out.WriteString("ABLE-JVM-RUNTIME-1\n")
	for _, name := range ordered {
		fmt.Fprintf(&out, "%s\t%x\n", strings.ReplaceAll(name, "/", "."), sha256.Sum256(classes[name+".class"]))
	}
	return []byte(out.String())
}

// The inventory keeps its historical name. It lists every generated class whose
// identity is owned by the kernel: Array classes and anonymous union carriers
// built only from kernel-owned members.
func appendKernelArrayABI(classes map[string][]byte, arrays map[string]valType) {
	var ordered []string
	for name, elem := range arrays {
		if kernelArrayElement(elem) {
			ordered = append(ordered, name)
		}
	}
	if arrays[arrayClassName(fieldValueType())].kind == kindFieldValue {
		// The class that makes nil an element of an array of anything.
		if packer := (&gen{structs: allStructs}).semanticPackerClass(nilType()); classes[packer+".class"] != nil {
			ordered = append(ordered, packer)
		}
	}
	for name, layout := range allUnions {
		if _, emitted := classes[name+".class"]; emitted && kernelUnion(layout) {
			ordered = append(ordered, name)
		}
	}
	if len(ordered) == 0 {
		return
	}
	sort.Strings(ordered)
	var out strings.Builder
	out.WriteString("ABLE-JVM-KERNEL-ARRAYS-1\n")
	for _, name := range ordered {
		fmt.Fprintf(&out, "%s\t%x\n", strings.ReplaceAll(name, "/", "."), sha256.Sum256(classes[name+".class"]))
	}
	classes[kernelArrayABIPath] = []byte(out.String())
}

// These element identities belong to the kernel in every package. The JVM
// additionally verifies every generated class dependency before sharing it.
func kernelArrayElement(elem valType) bool {
	switch elem.kind {
	case kindLong, kindWide, kindBool, kindFloat, kindDouble, kindString, kindUnit, kindNil, kindHostHandle:
		return true
	case kindArray, kindOption, kindResult:
		return elem.elem != nil && kernelArrayElement(*elem.elem)
	case kindUnion:
		return kernelUnion(unionValueLayout(elem))
	case kindFieldValue:
		return true // anything
	default:
		return false
	}
}

// An anonymous union has no declaration identity: its carrier is named by its
// members alone. A named union keeps its declaration provenance and stays
// under the nominal proof rules.
func kernelUnion(layout *unionLayout) bool {
	if layout == nil || layout.source != "" || layout.declaration != nil || layout.template != "" || len(layout.variants) == 0 ||
		!(strings.HasPrefix(layout.name, "inline:") || strings.HasPrefix(layout.name, "inferred:")) {
		return false
	}
	for _, variant := range layout.variants {
		if !kernelArrayElement(variant) {
			return false
		}
	}
	return true
}
