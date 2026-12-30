package graal

import "able/interpreter-go/pkg/ast"

type primitiveAppendPlan struct {
	source binding
	target binding
}

// Recognize an entire effect-free forward append loop, independently of the
// function's name or package. Actual member selection is checked separately.
func (g *gen) primitiveAppendProof() (primitiveAppendPlan, bool) {
	fn := g.fn
	if fn == nil || fn.fn == nil || fn.fn.Body == nil || len(fn.params) != 2 || len(fn.fn.Params) != 2 ||
		len(fn.captureNames) != 0 || len(fn.polyCaptures) != 0 || fn.kernelDelegate ||
		fn.ret.kind != kindVoid && fn.ret.kind != kindUnit || g.schedulerBudget < 0 ||
		g.inDynamicRealm() || fn.importedProducer != nil || len(g.dynNames) != 0 {
		return primitiveAppendPlan{}, false
	}
	array := fn.params[0]
	if array.kind != kindArray || array.elem == nil || !array.same(fn.params[1]) || dictionarySpecKey(array) != "" {
		return primitiveAppendPlan{}, false
	}
	switch array.elem.kind {
	case kindLong, kindBool, kindFloat, kindDouble:
	default:
		return primitiveAppendPlan{}, false
	}
	body := fn.fn.Body.Body
	if len(body) != 3 {
		return primitiveAppendPlan{}, false
	}
	countDecl, count := appendDeclaration(body[0])
	indexDecl, index := appendDeclaration(body[1])
	loop, ok := body[2].(*ast.LoopExpression)
	if countDecl == nil || indexDecl == nil || !appendInteger(indexDecl.Right, 0) || !ok || loop.Body == nil || len(loop.Body.Body) != 3 {
		return primitiveAppendPlan{}, false
	}
	length, ok := countDecl.Right.(*ast.FunctionCall)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	member, ok := length.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	source, ok := member.Object.(*ast.Identifier)
	if !ok || !appendMember(length, source.Name, "len", 0) || !g.appendPrivateCounter(count) || !g.appendPrivateCounter(index) {
		return primitiveAppendPlan{}, false
	}
	params := [2]string{}
	for i, parameter := range fn.fn.Params {
		id, ok := parameter.Name.(*ast.Identifier)
		if !ok {
			return primitiveAppendPlan{}, false
		}
		params[i] = id.Name
	}
	target := params[0]
	if source.Name == target {
		target = params[1]
	} else if source.Name != params[1] {
		return primitiveAppendPlan{}, false
	}
	if params[0] == params[1] || count == index || count == source.Name || count == target || index == source.Name || index == target {
		return primitiveAppendPlan{}, false
	}
	guard, ok := loop.Body.Body[0].(*ast.IfExpression)
	if !ok || !appendPlainIf(guard) || !appendBinary(guard.IfCondition, ">=", index, count) || len(guard.IfBody.Body) != 1 {
		return primitiveAppendPlan{}, false
	}
	stop, ok := guard.IfBody.Body[0].(*ast.BreakStatement)
	if !ok || stop.Label != nil || stop.Value != nil {
		return primitiveAppendPlan{}, false
	}
	match, ok := loop.Body.Body[1].(*ast.MatchExpression)
	if !ok || len(match.Clauses) != 2 {
		return primitiveAppendPlan{}, false
	}
	get, ok := match.Subject.(*ast.FunctionCall)
	if !ok || !appendMember(get, source.Name, "get", 1) || !appendIdentifier(get.Arguments[0], index) {
		return primitiveAppendPlan{}, false
	}
	absent, present := match.Clauses[0], match.Clauses[1]
	if absent == nil || present == nil || absent.Guard != nil || present.Guard != nil {
		return primitiveAppendPlan{}, false
	}
	nilPattern, ok := absent.Pattern.(*ast.LiteralPattern)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	if _, ok := nilPattern.Literal.(*ast.NilLiteral); !ok || !appendEmpty(absent.Body) {
		return primitiveAppendPlan{}, false
	}
	typed, ok := present.Pattern.(*ast.TypedPattern)
	if !ok {
		return primitiveAppendPlan{}, false
	}
	value, ok := typed.Pattern.(*ast.Identifier)
	if !ok || value.Name == count || value.Name == index || value.Name == source.Name || value.Name == target {
		return primitiveAppendPlan{}, false
	}
	element, err := resolveTypeEnv(typed.TypeAnnotation, g.structs, g.ifaces, g.subst)
	if err != nil || !valueType(element).same(*array.elem) {
		return primitiveAppendPlan{}, false
	}
	push, ok := present.Body.(*ast.FunctionCall)
	if !ok || !appendMember(push, target, "push", 1) || !appendIdentifier(push.Arguments[0], value.Name) || !appendIncrement(loop.Body.Body[2], index) {
		return primitiveAppendPlan{}, false
	}
	src, srcOK := g.lookupBinding(source.Name)
	dst, dstOK := g.lookupBinding(target)
	if !srcOK || !dstOK || src.slot < 0 || dst.slot < 0 || g.undefinedSlots[src.slot] != "" || g.undefinedSlots[dst.slot] != "" {
		return primitiveAppendPlan{}, false
	}
	if _, cell := g.cellSlot(src.slot); cell {
		return primitiveAppendPlan{}, false
	}
	if _, cell := g.cellSlot(dst.slot); cell {
		return primitiveAppendPlan{}, false
	}
	if !g.appendNativeCall(length, array, sizeType()) || !g.appendNativeCall(push, array, valType{kind: kindVoid}) || !g.appendGetter(get, array) {
		return primitiveAppendPlan{}, false
	}
	return primitiveAppendPlan{source: src, target: dst}, true
}

func (g *gen) appendPrivateCounter(name string) bool {
	b, found := g.lookupBinding(name)
	if !found || b.slot < 0 || !b.typ.same(integerType(32, false)) && !b.typ.same(sizeType()) || g.undefinedSlots[b.slot] != "" {
		return false
	}
	_, captured := g.cellSlot(b.slot)
	return !captured
}

func appendDeclaration(statement ast.Statement) (*ast.AssignmentExpression, string) {
	a, ok := statement.(*ast.AssignmentExpression)
	if !ok || a.Operator != ast.AssignmentDeclare {
		return nil, ""
	}
	id := scalarDeclaredName(a.Left)
	if id == nil {
		return nil, ""
	}
	return a, id.Name
}

func appendMember(call *ast.FunctionCall, receiver, name string, argc int) bool {
	m, ok := call.Callee.(*ast.MemberAccessExpression)
	return ok && !m.Safe && len(call.TypeArguments) == 0 && len(call.Arguments) == argc && appendIdentifier(m.Object, receiver) && appendIdentifier(m.Member, name)
}

func appendIdentifier(expression ast.Expression, name string) bool {
	id, ok := expression.(*ast.Identifier)
	return ok && id.Name == name
}

func appendInteger(expression ast.Expression, value int64) bool {
	number := integerLiteralValue(expression)
	return number != nil && number.IsInt64() && number.Int64() == value
}

func appendBinary(expression ast.Expression, op, left, right string) bool {
	binary, ok := expression.(*ast.BinaryExpression)
	return ok && binary.Operator == op && appendIdentifier(binary.Left, left) && appendIdentifier(binary.Right, right)
}

func appendPlainIf(guard *ast.IfExpression) bool {
	return guard.IfBody != nil && len(guard.ElseIfClauses) == 0 && guard.ElseBody == nil
}

func appendEmpty(expression ast.Expression) bool {
	body, ok := expression.(*ast.BlockExpression)
	return ok && len(body.Body) == 0
}

func appendIncrement(statement ast.Statement, name string) bool {
	a, ok := statement.(*ast.AssignmentExpression)
	if !ok || !appendIdentifierTarget(a.Left, name) {
		return false
	}
	if a.Operator == ast.AssignmentAdd {
		return appendInteger(a.Right, 1)
	}
	binary, ok := a.Right.(*ast.BinaryExpression)
	return a.Operator == ast.AssignmentAssign && ok && binary.Operator == "+" && appendIdentifier(binary.Left, name) && appendInteger(binary.Right, 1)
}

func appendIdentifierTarget(target ast.AssignmentTarget, name string) bool {
	id, ok := target.(*ast.Identifier)
	return ok && id.Name == name
}
