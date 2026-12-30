package graal

import (
	"encoding/json"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) scopedMemberAvailable(plan *openMemberCallPlan, name string) bool {
	home := g.scopedMemberHome()
	if home == nil || lexicalUFCSName([]ast.Node{plan.member}) != "" || g.scopedMemberEntry() {
		return false
	}
	if home.dynamicSource {
		return !plan.hasFallback && genericImplementationMethod(home, name)
	}
	for _, method := range methodTargetsNamed(name) {
		if !method.static && g.methodSetVisible(method) && len(method.ownerParams) != 0 {
			return true
		}
	}
	function := freeFunctionName([]ast.Node{plan.member}, name)
	for _, declaration := range functionGroup(g.fns[function], g.generics[function]) {
		if !declaration.generic || declaration.fn == nil || len(declaration.fn.Params) == 0 {
			continue
		}
		if len(declaration.constraints) != 0 || len(declaration.dependentBounds) != 0 || len(declaration.fn.WhereClause) != 0 {
			return true
		}
		first, simple := typeNameOf(paramTypeExpr(declaration.fn.Params[0]))
		unrestricted := false
		for _, parameter := range declaration.typeParams {
			unrestricted = unrestricted || simple && first == parameter
		}
		if !unrestricted {
			return true
		}
	}
	return !plan.hasFallback && genericImplementationMethod(home, name)
}

// scopedMemberEntry reports the entry of a scoped member request. Its receiver
// is open only when this program cannot name the value's type, so asking for
// the call again would compile the same entry without end.
func (g *gen) scopedMemberEntry() bool {
	request := incomingDynamicGeneric
	return g.fn != nil && g.fn.exportedEntry && request != nil && request.Scope != "" && request.Polymorphic == nil && request.Captured == nil
}

// genericImplementationMethod reports an implementation for a family of types
// (`impl Map K V for HashMap K V`) in home's scope with a method of this name.
// Its receiver type is known only when the code runs, so the call is resolved
// then.
func genericImplementationMethod(home *pkgScope, name string) bool {
	for _, template := range interfaceImplTemplates {
		definition := template.definition
		if definition.ImplName != nil || len(definition.GenericParams) == 0 || template.iface == nil || template.home == nil {
			continue
		}
		if template.home != home && (definition.IsPrivate || !home.seesImplementation(template.home.types.globals, definition, template.iface.home)) {
			continue
		}
		if interfaceDeclares(template.iface, name, map[*ifaceLayout]bool{}) {
			return true
		}
	}
	return false
}

func interfaceDeclares(layout *ifaceLayout, name string, seen map[*ifaceLayout]bool) bool {
	return interfaceMembers(layout, seen, func(_ *ifaceLayout, sig *ast.FunctionSignature) bool { return sig.Name.Name == name })
}

// interfaceMembers visits the methods of an interface and of its bases until
// visit returns true, and reports whether it did.
func interfaceMembers(layout *ifaceLayout, seen map[*ifaceLayout]bool, visit func(*ifaceLayout, *ast.FunctionSignature) bool) bool {
	if layout == nil || seen[layout] {
		return false
	}
	seen[layout] = true
	for _, sig := range declaredSignatures(layout) {
		if sig.Name != nil && visit(layout, sig) {
			return true
		}
	}
	for _, base := range layout.bases {
		if interfaceMembers(base, seen, visit) {
			return true
		}
	}
	if layout.home == nil {
		return false
	}
	for _, expr := range append(append([]ast.TypeExpression(nil), layout.baseExprs...), layout.selfBases...) {
		if applied, ok := expr.(*ast.GenericTypeExpression); ok {
			expr = applied.Base
		}
		if base, ok := typeNameOf(expr); ok && interfaceMembers(layout.home.ifaces[base], seen, visit) {
			return true
		}
	}
	return false
}

func (g *gen) scopedMemberHome() *pkgScope {
	if g.fn != nil && g.fn.home != nil {
		return g.fn.home
	}
	if activeGlobals != nil {
		return activeGlobals.home
	}
	return nil
}

func (g *gen) emitScopedMemberCall(plan *openMemberCallPlan, spawnResult ...valType) (valType, error) {
	call := ast.FunctionCall{}
	if plan.call != nil {
		call = *plan.call
	}
	call.Arguments = append([]ast.Expression{ast.ID(plan.name)}, call.Arguments...)
	var types []valType
	g.load(plan.receiver.slot, fieldValueType())
	types = append(types, fieldValueType())
	for _, argument := range call.Arguments[1:] {
		if err := g.emitBoundaryValue(argument); err != nil {
			return valType{}, err
		}
		types = append(types, fieldValueType())
	}
	name := plan.member.Member.(*ast.Identifier).Name
	leave := func() {}
	if len(spawnResult) != 0 {
		leave = g.withoutValueContext()
		g.hint, g.hinted = spawnResult[0], spawnResult[0].kind != kindFieldValue
	}
	key, err := g.dynamicGenericCallRequest(&call, name, types)
	leave()
	if err != nil {
		return valType{}, err
	}
	record := dynamicGenericRequests[key]
	var request dynamicGenericRequest
	if err := json.Unmarshal([]byte(record.body), &request); err != nil {
		return valType{}, err
	}
	request.Scope = g.scopedMemberHome().full
	request.MemberValue = plan.call == nil
	body, err := json.Marshal(request)
	if err != nil {
		return valType{}, err
	}
	key = recordDynamicGenericRequest(body, record.open)
	scopedCallsNeeded = true
	result := fieldValueType()
	if len(spawnResult) != 0 {
		result = valType{kind: kindInterface, class: "java/util/concurrent/Callable"}
	}
	desc := methodDesc(types, result)
	if _, err := g.emitKernelOperation(func() (valType, error) {
		g.a.invokeDynamicIndex(g.a.pool.scopedCallIndex(desc, key, len(spawnResult) != 0), desc)
		return result, nil
	}); err != nil {
		return valType{}, err
	}
	return result, nil
}
