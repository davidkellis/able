package graal

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

const runtimeABIPath = "META-INF/able-jvm-runtime"

// Compiler-owned runtime capabilities share identity. Ordinary nominal classes
// use the separate declaration, class image and dependency-closure proof.
func runtimeABIMetadata(classes map[string][]byte, structs map[string]*structLayout) []byte {
	names := map[string]bool{"able/prog/NativeProcess": true, "able/prog/Terminal": true, "able/prog/NativeOS": true, "able/prog/NativeOS$Failure": true, "able/prog/FileHandle": true, "able/prog/FileSystem": true, "able/prog/FileSystem$Removal": true, "able/prog/FileSystem$CopyTree": true, "able/prog/FileText": true, "able/prog/ProcessIO": true, "able/prog/ProcessIO$Identity": true, processStateClass: true, processStateClass + "$ResolvedPath": true, rawSyncClass: true, hostHandlesClass: true, hostHandlesClass + "$Handle": true, hostHandlesClass + "$IoHandle": true, hostHandlesClass + "$ProcHandle": true, raisedClass: true, errorClass: true, outcomeClass: true, unitClass: true, nominalFieldsClass: true, fieldValueClass: true, fieldTextClass: true}
	names[kernelErrorWrapperClass] = true
	names[parseSpanClass] = true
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
