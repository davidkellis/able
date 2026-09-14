package compiler

import (
	"bytes"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func supportsStructNativeBridge(info *structInfo) bool {
	if info == nil ||
		info.Name == "Array" ||
		info.Name == "IteratorEnd" ||
		info.Kind == ast.StructKindSingleton ||
		isKernelRuntimeServiceStruct(info) ||
		len(info.Fields) == 0 {
		return false
	}
	return true
}

func (g *generator) renderStructNativeBridgeMethods(buf *bytes.Buffer, info *structInfo) {
	if !supportsStructNativeBridge(info) {
		return
	}

	fmt.Fprintf(buf, "func (value *%s) NativeStructCarrier() any { return value }\n\n", info.GoName)
	fmt.Fprintf(buf, "func (value *%s) LoadNativeStructField(view *runtime.StructInstanceValue, index int) (runtime.Value, bool) {\n", info.GoName)
	fmt.Fprintf(buf, "\tif value == nil || view == nil { return nil, false }\n")
	fmt.Fprintf(buf, "\tseen := map[any]runtime.Value{value: view}\n")
	fmt.Fprintf(buf, "\tswitch index {\n")
	for index, field := range info.Fields {
		fmt.Fprintf(buf, "\tcase %d:\n", index)
		fmt.Fprintf(buf, "\t\tcurrent := __able_any_to_value_seen(value.%s, seen)\n", field.GoName)
		fmt.Fprintf(buf, "\t\tview.Positional[%d] = current\n", index)
		fmt.Fprintf(buf, "\t\treturn current, true\n")
	}
	fmt.Fprintf(buf, "\tdefault:\n")
	fmt.Fprintf(buf, "\t\treturn nil, false\n")
	fmt.Fprintf(buf, "\t}\n")
	fmt.Fprintf(buf, "}\n\n")

	fmt.Fprintf(buf, "func (value *%s) StoreNativeStructField(view *runtime.StructInstanceValue, index int, fieldValue runtime.Value) bool {\n", info.GoName)
	fmt.Fprintf(buf, "\tif value == nil || view == nil || index < 0 || index >= %d { return false }\n", len(info.Fields))
	fmt.Fprintf(buf, "\tseen := map[any]runtime.Value{value: view}\n")
	for index, field := range info.Fields {
		fmt.Fprintf(buf, "\tview.Positional[%d] = __able_any_to_value_seen(value.%s, seen)\n", index, field.GoName)
	}
	fmt.Fprintf(buf, "\tview.Positional[index] = fieldValue\n")
	fmt.Fprintf(buf, "\tnative := view.Native\n")
	fmt.Fprintf(buf, "\tview.Native = nil\n")
	fmt.Fprintf(buf, "\tconverted, err := __able_struct_%s_from(view)\n", info.GoName)
	fmt.Fprintf(buf, "\tview.Native = native\n")
	fmt.Fprintf(buf, "\tif err != nil || converted == nil { return false }\n")
	fmt.Fprintf(buf, "\tswitch index {\n")
	for index, field := range info.Fields {
		fmt.Fprintf(buf, "\tcase %d:\n", index)
		fmt.Fprintf(buf, "\t\tvalue.%s = converted.%s\n", field.GoName, field.GoName)
		fmt.Fprintf(buf, "\t\treturn true\n")
	}
	fmt.Fprintf(buf, "\tdefault:\n")
	fmt.Fprintf(buf, "\t\treturn false\n")
	fmt.Fprintf(buf, "\t}\n")
	fmt.Fprintf(buf, "}\n\n")
}

func (g *generator) renderStructNativeBridge(
	buf *bytes.Buffer,
	info *structInfo,
	outName string,
	valueName string,
) {
	if supportsStructNativeBridge(info) {
		fmt.Fprintf(buf, "\t%s.Native = %s\n", outName, valueName)
	}
}

func isKernelRuntimeServiceStruct(info *structInfo) bool {
	if info == nil {
		return false
	}
	pkg := runtimeLookupPackageName(info.Package)
	if pkg != "able.kernel" && !strings.HasPrefix(pkg, "able.kernel.") {
		return false
	}
	switch info.Name {
	case "HashMap", "Channel", "Mutex", "AwaitWaker", "AwaitRegistration":
		return true
	default:
		return false
	}
}
