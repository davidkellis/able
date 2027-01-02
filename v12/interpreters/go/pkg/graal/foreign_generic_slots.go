package graal

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const foreignGenericSlotsPath = "META-INF/able-jvm-captured-generics"

type capturedGenericSlot struct {
	Value          dynamicGlobalType `json:"value"`
	Implementation string            `json:"implementation"`
	Method         string            `json:"method"`
}

// foreignPlainType reports a type whose use needs no evidence from its program.
// The runtime also compares the classes of both programs.
func foreignPlainType(value valType) bool { return dictionarySpecKey(value) == "" }

// Only signatures without evidence can currently cross this late boundary.
// The source snapshot owns the selected body; consumer code never supplies it.
func foreignGenericSlotRequest(slot ifaceMethod) []string {
	if slot.specialization == "" || slot.selfRet || !foreignPlainType(slot.ret) {
		return []string{"", ""}
	}
	for _, value := range slot.params {
		if !foreignPlainType(value) {
			return []string{"", ""}
		}
	}
	for _, template := range slot.owner.genericMethods {
		if template.name != slot.name || len(template.constraints) != 0 || len(template.dependentBounds) != 0 {
			continue
		}
		request := dynamicGenericRequest{Version: 1, Name: slot.name}
		for _, value := range slot.params {
			request.Args = append(request.Args, describeDynamicGlobalType(value))
		}
		for _, name := range template.typeParams {
			value, found := slot.methodSubst[name]
			if !found || !foreignPlainType(value) {
				return []string{"", ""}
			}
			request.Types = append(request.Types, describeDynamicGlobalType(value))
		}
		body, _ := json.Marshal(request)
		return []string{foreignDefaultKey(template), base64.RawStdEncoding.EncodeToString(body)}
	}
	return []string{"", ""}
}

func foreignGenericSlotMetadata(unit *unitBuild) []byte {
	// Merged definition generations also need their declaration-origin, prefix,
	// and original callable contexts. Do not advertise a source-only capability.
	if dynamicDeclarationContext != nil && (scopedProgram == nil || scopedProgram.Context == nil) {
		return []byte("ABLE-JVM-CAPTURED-GENERICS-1\n")
	}
	var rows []string
	for name, view := range interfaceViews {
		if unit != nil && !unit.kept[name] || view.value.kind != kindStruct || implementationIdentity(view.iface) == "" {
			continue
		}
		for _, impl := range view.layout.genericImpls {
			if impl.via != view.iface || len(impl.method.constraints) != 0 || len(impl.method.dependentBounds) != 0 {
				continue
			}
			captured := capturedGenericSlot{describeDynamicGlobalType(view.value), implementationIdentity(view.iface), foreignDefaultKey(impl.method)}
			body, _ := json.Marshal(captured)
			rows = append(rows, strings.Join([]string{strings.ReplaceAll(name, "/", "."), captured.Method, base64.RawStdEncoding.EncodeToString(body)}, "\t"))
			scopedCallsNeeded = true
		}
	}
	sort.Strings(rows)
	return []byte("ABLE-JVM-CAPTURED-GENERICS-1\n" + strings.Join(rows, "\n") + "\n")
}

func applyCapturedGenericSlot(request *dynamicGenericRequest, functions []*fnSig) ([]*fnSig, error) {
	if len(incomingScopedProgram) == 0 || request.MemberValue || request.Polymorphic != nil {
		return nil, fmt.Errorf("captured generic owner is unavailable")
	}
	var scope *pkgScope
	for _, fn := range functions {
		if fn.home != nil {
			scope = fn.home
			break
		}
	}
	if scope == nil {
		return nil, fmt.Errorf("captured generic scope is unavailable")
	}
	previous := currentTypes()
	defer previous.activate()
	scope.types.activate()
	value, err := request.Captured.Value.restore(scope)
	if err != nil {
		return nil, err
	}
	if value.kind != kindStruct {
		return nil, fmt.Errorf("captured generic receiver is not lowered")
	}
	layout := implementationLayout(value, scope.structs)
	if layout == nil {
		return nil, fmt.Errorf("captured generic layout is unavailable")
	}
	var selected *genericImpl
	for _, impl := range layout.genericImpls {
		if impl.via != nil && implementationIdentity(impl.via) == request.Captured.Implementation && foreignDefaultKey(impl.method) == request.Captured.Method && impl.method.name == request.Name {
			copy := impl
			selected = &copy
			break
		}
	}
	if selected == nil {
		return nil, fmt.Errorf("captured generic dictionary is unavailable")
	}
	template := selected.method
	if len(template.constraints) != 0 || len(template.dependentBounds) != 0 {
		return nil, fmt.Errorf("captured generic consumer proofs are not lowered")
	}
	var types []valType
	var explicit []ast.TypeExpression
	for _, wire := range request.Args {
		v, e := wire.restore(scope)
		if e != nil {
			return nil, e
		}
		if !foreignPlainType(v) {
			return nil, fmt.Errorf("captured generic argument is unavailable")
		}
		types = append(types, v)
	}
	for _, wire := range request.Types {
		v, e := wire.restore(scope)
		if e != nil {
			return nil, e
		}
		if !foreignPlainType(v) {
			return nil, fmt.Errorf("captured generic type argument is unavailable")
		}
		expr, ok := typeExprOf(v)
		if !ok {
			return nil, fmt.Errorf("captured generic type is unavailable")
		}
		explicit = append(explicit, expr)
	}
	g := &gen{file: scope.full, structs: scope.structs, ifaces: scope.ifaces}
	template.ifaceSubst = interfaceSelfBindings(template.owner, value, template.ifaceSubst)
	method, err := g.specializeExplicitMethod(template, explicit, types, template.sig)
	if err != nil {
		return nil, err
	}
	if method.selfRet || !foreignPlainType(method.ret) {
		return nil, fmt.Errorf("captured generic result is unavailable")
	}
	for _, bound := range layout.methodImpls {
		if bound.iface != selected.via || bound.method.name != request.Name || bound.method.specialization != method.specialization {
			continue
		}
		entry := *g.namedMethodAdapter(bound, value)
		entry.name, entry.jvm = "$dynamic_generic_entry", "$dynamic_generic_entry"
		entry.fn = &ast.FunctionDefinition{ID: ast.ID(entry.name), ReturnType: template.sig.ReturnType}
		entry.exportedEntry = true
		for index, param := range entry.params {
			annotation, _ := typeExprOf(param)
			entry.fn.Params = append(entry.fn.Params, ast.Param(fmt.Sprintf("arg%d", index), annotation))
		}
		return append(functions, &entry), nil
	}
	return nil, fmt.Errorf("captured generic specialization is unavailable")
}
