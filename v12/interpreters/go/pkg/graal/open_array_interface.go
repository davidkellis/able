package graal

import (
	"encoding/json"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An open value can be an array of a type this program never named, so no
// class here views it as an interface, and a generic implementation
// (`impl Display for Array T`) has to be built for it. That happens when the
// first such array arrives: a request compiles `value match { case view: I =>
// view, case _ => nil }` for its type in the scope of the conversion.

const openViewResult = "view" // the local that holds the matched interface

// openArrayViewRequest returns the request for views as target, "" where the
// conversion cannot ask for one.
func (g *gen) openArrayViewRequest(target valType) (string, error) {
	home := g.scopedMemberHome()
	if home == nil || g.scopedMemberEntry() || !home.dynamicSource && !activeDeadCode.keepsEntries() {
		return "", nil
	}
	if _, named := typeExprOf(target); !named {
		return "", nil
	}
	result := describeDynamicGlobalType(target)
	value := describeDynamicGlobalType(fieldValueType())
	request := dynamicGenericRequest{Version: 1, Name: openViewResult, Scope: home.full, View: true,
		Args: []dynamicGlobalType{value}, Literals: []string{""}, Result: &result}
	request.Nominals = saveDynamicNominals(map[string]dynamicGlobal{"0": {Type: value}, "result": {Type: result}})
	body, err := json.Marshal(request)
	if err != nil {
		return "", err
	}
	scopedCallsNeeded = true
	return recordDynamicGenericRequest(body, []int{0}), nil
}

// emitOpenArrayView returns the view of an array in local 0, and falls through
// for any other value.
func (g *gen) emitOpenArrayView(target valType, key string) {
	a := g.a
	entry := append([]vinfo(nil), a.locals...)
	other, absent := g.fresh("view_no_array"), g.fresh("view_absent")
	a.aload(0)
	a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
	a.ldcString(fmt.Sprintf("%d:", kindArray))
	a.invoke(0xb6, "java/lang/String", "startsWith", "(Ljava/lang/String;)Z", true)
	a.ifBranch(0x99, other)
	a.aload(0)
	desc := methodDesc([]valType{fieldValueType()}, fieldValueType())
	a.invokeDynamicIndex(a.pool.scopedCallIndex(desc, key, false), desc)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	a.dup()
	a.instanceof(target.class)
	a.ifBranch(0x99, absent)
	a.checkcast(target.class)
	g.packSuccess(target)
	a.areturn()
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Object"}})
	a.locals = append([]vinfo(nil), entry...)
	a.label(absent)
	a.popCat1()
	g.packNil()
	a.areturn()
	a.setStack(nil)
	a.locals = append([]vinfo(nil), entry...)
	a.label(other)
}

// openViewEntry is the body of a view request.
func openViewEntry(value ast.Expression, target ast.TypeExpression) ast.Expression {
	return ast.NewMatchExpression(value, []*ast.MatchClause{
		ast.NewMatchClause(ast.NewTypedPattern(ast.ID(openViewResult), target), ast.ID(openViewResult), nil),
		ast.NewMatchClause(ast.NewWildcardPattern(), ast.NewNilLiteral(), nil),
	})
}
