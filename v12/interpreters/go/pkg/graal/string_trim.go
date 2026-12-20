package graal

import "able/interpreter-go/pkg/ast"

// Resolve both calls normally. Only direct wrappers around the primitive
// String externs can omit the intermediate value. In particular a lexical
// callable with the same spelling must still run.
func (g *gen) trimWrapper(mem *ast.MemberAccessExpression, call *ast.FunctionCall, name, target string) (*pkgScope, *ast.FunctionCall) {
	c, found, err := g.memberCallable(stringType(), name, call.Arguments, nil, mem)
	if err != nil || !found || c == nil || c.declaration == nil || c.declaration.site == nil || c.sig == nil {
		return nil, nil
	}
	home := c.declaration.site.home
	if home == nil || home.full != "able.text.string" {
		return nil, nil
	}
	fn := c.declaration.fn
	if fn.Body == nil || len(fn.Body.Body) != 1 || len(fn.Params) != 1+len(call.Arguments) {
		return nil, nil
	}
	body, ok := fn.Body.Body[0].(*ast.FunctionCall)
	if !ok || len(body.Arguments) < len(fn.Params) || len(body.Using) != 0 || len(body.TypeArguments) != 0 {
		return nil, nil
	}
	id, ok := body.Callee.(*ast.Identifier)
	if !ok || id.Name != target || home.fnByName[target] == nil || home.fnByName[target].extern == nil {
		return nil, nil
	}
	for i, param := range fn.Params {
		p, ok := param.Name.(*ast.Identifier)
		a, arg := body.Arguments[i].(*ast.Identifier)
		if !ok || !arg || p.Name != a.Name {
			return nil, nil
		}
	}
	return home, body
}

func (g *gen) emitTrimmedAffix(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, bool, error) {
	name, ok := mem.Member.(*ast.Identifier)
	if !ok || (name.Name != "starts_with" && name.Name != "ends_with") || mem.Safe ||
		len(call.Arguments) != 1 || len(call.TypeArguments) != 0 || len(call.Using) != 0 {
		return valType{}, false, nil
	}
	inner, ok := mem.Object.(*ast.FunctionCall)
	if !ok || len(inner.Arguments) != 0 || len(inner.TypeArguments) != 0 || len(inner.Using) != 0 {
		return valType{}, false, nil
	}
	trim, ok := inner.Callee.(*ast.MemberAccessExpression)
	if !ok || trim.Safe {
		return valType{}, false, nil
	}
	method, ok := trim.Member.(*ast.Identifier)
	if !ok || (method.Name != "trim" && method.Name != "trim_start" && method.Name != "trim_end") {
		return valType{}, false, nil
	}
	receiver, err := g.inferMemberReceiver(trim, inner)
	if err != nil || receiver.kind != kindString {
		return valType{}, false, nil
	}
	home, slice := g.trimWrapper(trim, inner, method.Name, "string_trim")
	if home == nil || len(slice.Arguments) != 3 {
		return valType{}, false, nil
	}
	// Older text packages have no combined operation. Keep their original calls.
	helper := home.fnByName["__able_string_trim_matches"]
	if helper == nil || helper.extern == nil || helper.desc != "(Ljava/lang/String;Ljava/lang/String;ZZZ)Z" {
		return valType{}, false, nil
	}
	leading, left := slice.Arguments[1].(*ast.BooleanLiteral)
	trailing, right := slice.Arguments[2].(*ast.BooleanLiteral)
	owner, test := g.trimWrapper(mem, call, name.Name, "string_"+name.Name)
	if !left || !right || owner != home || len(test.Arguments) != 2 {
		return valType{}, false, nil
	}
	if _, err := g.emitMemberReceiver(trim, inner); err != nil {
		return valType{}, true, err
	}
	arg := call.Arguments[0]
	got, err := g.emitExpected(arg, stringType())
	if err != nil {
		return valType{}, true, err
	}
	if err := g.coerce(got, stringType(), arg); err != nil {
		return valType{}, true, err
	}
	g.a.iconst(boolInt(leading.Value))
	g.a.iconst(boolInt(trailing.Value))
	g.a.iconst(boolInt(name.Name == "starts_with"))
	g.a.invoke(0xb8, programClass, helper.jvm, helper.desc, false)
	return boolType(), true, nil
}
