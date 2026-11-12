package graal

import "able/interpreter-go/pkg/ast"

// Only the selected native/kernel delegate can be bypassed. An ordinary UFCS,
// inherent or interface body, default argument or ambiguity retains source code.
func (g *gen) appendNativeCall(call *ast.FunctionCall, array, result valType) bool {
	if !g.appendStaticCall(call) {
		return false
	}
	member := call.Callee.(*ast.MemberAccessExpression)
	name := member.Member.(*ast.Identifier).Name
	candidate, found, err := g.memberCallable(array, name, call.Arguments, nil, member)
	if err != nil {
		return false
	}
	if !found {
		return true // Proved Array syntax/kernel fallback, after ordinary lookup.
	}
	if candidate.closure != nil || candidate.field != nil || candidate.sig == nil || !candidate.sig.kernelDelegate || len(candidate.params) != len(call.Arguments)+1 || !candidate.params[0].same(array) {
		return false
	}
	if result.kind == kindVoid {
		return (candidate.ret.kind == kindVoid || candidate.ret.kind == kindUnit) && len(candidate.params) == 2 && candidate.params[1].same(*array.elem)
	}
	if !candidate.ret.same(result) {
		return false
	}
	return len(call.Arguments) == 0 || len(candidate.params) == 2 && candidate.params[1].same(integerType(32, false))
}

func (g *gen) appendGetter(call *ast.FunctionCall, array valType) bool {
	if !g.appendStaticCall(call) {
		return false
	}
	member := call.Callee.(*ast.MemberAccessExpression)
	candidate, found, err := g.memberCallable(array, "get", call.Arguments, nil, member)
	if err != nil {
		return false
	}
	if !found {
		return true // Native optional get has no effect for the proved valid index.
	}
	if candidate.closure == nil && candidate.field == nil && candidate.sig != nil && candidate.sig.kernelDelegate &&
		candidate.ret.kind == kindOption && candidate.ret.elem != nil && candidate.ret.elem.same(*array.elem) {
		return true // The kernel's Array.get lowers to the same native optional read.
	}
	if candidate.closure != nil || candidate.field != nil || candidate.sig == nil || candidate.sig.kernelDelegate || candidate.sig.importedProducer != nil ||
		candidate.sig.home != nil && candidate.sig.home.dynamicSource || candidate.ret.kind != kindOption || candidate.ret.elem == nil || !candidate.ret.elem.same(*array.elem) ||
		len(candidate.params) != 2 || !candidate.params[0].same(array) || !candidate.params[1].same(integerType(32, false)) || len(candidate.arguments) != 1 {
		return false
	}
	return g.appendGetterBody(candidate.sig, array)
}

func (g *gen) appendStaticCall(call *ast.FunctionCall) bool {
	return g.openMemberCalls[call] == nil && g.safeMemberCalls[call] == nil && g.wrappedFieldCalls[call] == nil && g.partials[call] == nil
}

func (g *gen) appendGetterBody(sig *fnSig, array valType) bool {
	if sig.fn == nil || sig.fn.Body == nil || len(sig.fn.Body.Body) != 4 || len(sig.fn.Params) != 2 || len(sig.captureNames) != 0 || len(sig.polyCaptures) != 0 {
		return false
	}
	defer enterFunctionTypes(sig)()
	context := &gen{file: g.file, fn: sig, fns: g.fns, bindings: map[string]binding{}, spawns: g.spawns,
		structs: g.structs, ifaces: g.ifaces, generics: g.generics, specs: g.specs, subst: sig.subst,
		aliases: aliasesOf(sig), arrays: g.arrays}
	if sig.home != nil {
		context.fns, context.structs, context.ifaces, context.generics, context.specs = sig.home.fnByName, sig.home.structs, sig.home.ifaces, sig.home.generics, sig.home.specs
	}
	if err := context.prescan(sig.fn); err != nil {
		return false
	}
	context.a = g.a
	self, ok := sig.fn.Params[0].Name.(*ast.Identifier)
	if !ok {
		return false
	}
	index, ok := sig.fn.Params[1].Name.(*ast.Identifier)
	if !ok {
		return false
	}
	body := sig.fn.Body.Body
	alias, arr := appendDeclaration(body[0])
	countDecl, count := appendDeclaration(body[1])
	if alias == nil || !appendIdentifier(alias.Right, self.Name) || countDecl == nil || !context.appendPrivateI32(count) {
		return false
	}
	length, ok := countDecl.Right.(*ast.FunctionCall)
	if !ok || !appendMember(length, arr, "len", 0) || !context.appendNativeCall(length, array, integerType(32, false)) {
		return false
	}
	guard, ok := body[2].(*ast.IfExpression)
	if !ok || !appendPlainIf(guard) || len(guard.IfBody.Body) != 1 {
		return false
	}
	condition, ok := guard.IfCondition.(*ast.BinaryExpression)
	if !ok || condition.Operator != "||" || !appendBinary(condition.Right, ">=", index.Name, count) {
		return false
	}
	lower, ok := condition.Left.(*ast.BinaryExpression)
	if !ok || lower.Operator != "<" || !appendIdentifier(lower.Left, index.Name) || !appendInteger(lower.Right, 0) {
		return false
	}
	absent, ok := guard.IfBody.Body[0].(*ast.ReturnStatement)
	if !ok {
		return false
	}
	if _, ok := absent.Argument.(*ast.NilLiteral); !ok {
		return false
	}
	read, ok := body[3].(*ast.FunctionCall)
	return ok && appendMember(read, arr, "read_slot", 1) && appendIdentifier(read.Arguments[0], index.Name) && context.appendNativeCall(read, array, *array.elem)
}
