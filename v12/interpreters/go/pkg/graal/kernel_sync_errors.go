package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// These are language kernel error-construction boundaries, not nominal-type
// lowering rules. Other declarations, including same-named user errors, retain
// ordinary nominal identity and method bodies.
type syncErrorProvider struct {
	module, name, message string
}

var syncErrorProviders = []syncErrorProvider{
	{"able.concurrency", "ChannelClosed", "channel already closed"},
	{"able.concurrency", "ChannelNil", "nil channel"},
	{"able.concurrency", "ChannelSendOnClosed", "send on closed channel"},
	{"able.concurrency", "ChannelTimeout", "channel operation timed out"},
	{"able.concurrency", "MutexUnlocked", "unlock of unlocked mutex"},
	{"able.concurrency", "MutexPoisoned", "mutex poisoned"},
}

func syncErrorProviderKind(module, name string) string {
	for _, provider := range syncErrorProviders {
		if provider.module == module && provider.name == name {
			return name
		}
	}
	return ""
}

func canonicalSyncMessage(class string) (string, bool) {
	for _, provider := range syncErrorProviders {
		if class == "able/prog/Canonical"+provider.name {
			return provider.message, true
		}
	}
	return "", false
}

// Only proven constant-message/nil-cause providers can share class bytes across
// loaders without calling an artifact-local Program. Custom implementations
// keep their normal source methods and loader-local nominal classes.
func canonicalSyncErrorClass(module, name string, tree *ast.Module) string {
	if syncErrorProviderKind(module, name) == "" {
		return ""
	}
	for _, statement := range tree.Body {
		if def, ok := statement.(*ast.StructDefinition); ok && def.ID != nil && def.ID.Name == name && len(def.Fields) != 0 {
			return ""
		}
	}
	class := "able/prog/Canonical" + name
	message, _ := canonicalSyncMessage(class)
	for _, statement := range tree.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || impl.InterfaceName.Name != "Error" || len(impl.Definitions) != 2 {
			continue
		}
		target, ok := typeNameOf(impl.TargetType)
		if !ok || target != name {
			continue
		}
		gotMessage, gotCause := false, false
		for _, fn := range impl.Definitions {
			if fn == nil || fn.ID == nil || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Body) != 1 {
				continue
			}
			value := fn.Body.Body[0]
			if returned, ok := value.(*ast.ReturnStatement); ok {
				value = returned.Argument
			}
			switch fn.ID.Name {
			case "message":
				literal, ok := value.(*ast.StringLiteral)
				gotMessage = ok && literal.Value == message
			case "cause":
				_, gotCause = value.(*ast.NilLiteral)
			}
		}
		if gotMessage && gotCause {
			return class
		}
	}
	return ""
}

func kernelSyncErrorLayouts() (map[string]*structLayout, error) {
	selected := map[string]*structLayout{}
	for _, name := range syncErrorNames {
		layout := allStructs["able/prog/"+name]
		if name == "FutureError" {
			layout = &structLayout{name: name, className: futureErrorClass, implementsError: true, fields: []structField{{name: "details", typ: stringType()}}}
		}
		for _, candidate := range allStructs {
			if candidate.kernelErrorKind == name {
				layout = candidate
			}
		}
		if layout == nil || !layout.implementsError {
			return nil, fmt.Errorf("kernel error provider %s must implement Error", name)
		}
		if len(layout.fields) > 1 || (len(layout.fields) == 1 && (layout.fields[0].typ.kind != kindString || (layout.fields[0].name != "message" && layout.fields[0].name != "details"))) {
			return nil, fmt.Errorf("kernel error provider %s has an unsupported payload shape", name)
		}
		selected[name] = layout
	}
	return selected, nil
}
