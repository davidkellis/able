package typechecker

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestApplyPartialCallRetainsRemainingSignature(t *testing.T) {
	iface := ast.Iface("Apply", []*ast.FunctionSignature{
		ast.FnSig("apply", []*ast.FunctionParameter{
			ast.Param("self", ast.Ty("Self")), ast.Param("x", ast.Ty("A")), ast.Param("y", ast.Ty("A")),
		}, ast.Ty("R"), nil, nil, nil),
	}, []*ast.GenericParameter{ast.GenericParam("A", nil), ast.GenericParam("R", nil)}, nil, nil, nil, false)
	box := ast.StructDef("Box", []*ast.StructFieldDefinition{ast.FieldDef(ast.Ty("i32"), "value")}, ast.StructKindNamed, nil, nil, false)
	method := ast.Fn("apply", []*ast.FunctionParameter{
		ast.Param("self", ast.Ty("Self")), ast.Param("x", ast.Ty("i32")), ast.Param("y", ast.Ty("i32")),
	}, []ast.Statement{ast.Ret(ast.Bin("+", ast.Bin("+", ast.ImplicitMember("value"), ast.ID("x")), ast.ID("y")))}, ast.Ty("i32"), nil, nil, false, false)
	impl := ast.Impl("Apply", ast.Ty("Box"), []*ast.FunctionDefinition{method}, nil, nil, []ast.TypeExpression{ast.Ty("i32"), ast.Ty("i32")}, nil, false)
	prefix := ast.CallExpr(ast.ID("box"), ast.Int(4))
	complete := ast.CallExpr(ast.ID("partial"), ast.Int(5))
	module := ast.Mod([]ast.Statement{iface, box, impl,
		ast.Assign(ast.ID("box"), ast.StructLit([]*ast.StructFieldInitializer{ast.FieldInit(ast.Int(3), "value")}, false, "Box", nil, nil)),
		ast.Assign(ast.ID("partial"), prefix), complete,
	}, nil, nil)
	checker := New()
	if diags, err := checker.CheckModule(module); err != nil || len(diags) != 0 {
		t.Fatalf("partial Apply: %v, %v", err, diags)
	}
	integer := IntegerType{Suffix: "i32"}
	partialType, _ := checker.infer.get(prefix)
	if !exactTypeEquivalent(partialType, FunctionType{Params: []Type{integer}, Return: integer}) {
		t.Fatalf("partial signature: %v", partialType)
	}
	resultType, _ := checker.infer.get(complete)
	if !exactTypeEquivalent(resultType, integer) {
		t.Fatalf("invocation result: %v", resultType)
	}
}
