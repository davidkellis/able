package interpreter

import (
	"fmt"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func lexicalConstraintEnvironments(t *testing.T) (*Interpreter, *runtime.Environment, *runtime.Environment, *runtime.StructInstanceValue, *runtime.StructInstanceValue) {
	t.Helper()
	i := New()
	declarations := `interface Valued {fn value(self:Self)->i64}
struct Item {n:i64}
private impl Valued for Item {fn value(self:Self)->i64{self.n}}
interface PublicValued {fn public_value(self:Self)->i64}
impl PublicValued for Item {fn public_value(self:Self)->i64{self.n}}
struct Wrap T:Valued {item:T}
seed:=Item{n:7_i64}
wrapped:=Wrap{item:seed}`
	source := fmt.Sprintf(`p:=dyn.def_package("lexical_constraint.owner")or{e=>raise e};p.def(%q)or{e=>raise e}`, declarations)
	mustEvalModule(t, i, mustParseModuleSource(t, source))
	owner := i.dynamicPackageEnvs["lexical_constraint.owner"]
	if owner == nil {
		t.Fatal("dynamic lexical environment unavailable")
	}
	consumer := runtime.NewEnvironment(i.global)
	i.packageNamesByEnv[consumer] = "lexical_constraint.consumer"
	seed, err := owner.Get("seed")
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := owner.Get("wrapped")
	if err != nil {
		t.Fatal(err)
	}
	return i, owner, consumer, seed.(*runtime.StructInstanceValue), wrapped.(*runtime.StructInstanceValue)
}

func lexicalValuedParameter() *ast.GenericParameter {
	return ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("Valued")))
}

func TestGenericConstraintCacheRetainsLexicalPackage(t *testing.T) {
	i, owner, consumer, seed, _ := lexicalConstraintEnvironments(t)
	declaration := ast.Fn("read", []*ast.FunctionParameter{ast.Param("item", ast.Ty("T"))}, []ast.Statement{ast.Ret(ast.Int(7))}, ast.Ty("i64"), []*ast.GenericParameter{lexicalValuedParameter()}, nil, false, false)
	call := ast.CallT(ast.ID("read"), []ast.TypeExpression{i.typeExpressionFromValue(seed)}, ast.ID("seed"))
	for repeat := 0; repeat < 2; repeat++ {
		if err := i.enforceGenericConstraintsIfAny(declaration, call, owner); err != nil {
			t.Fatalf("owner proof rejected: %v", err)
		}
		if err := i.enforceGenericConstraintsIfAny(declaration, call, consumer); err == nil {
			t.Fatal("consumer reused a cached private proof")
		}
	}
}

func TestMethodSetConstraintCacheRetainsLexicalPackage(t *testing.T) {
	i, owner, consumer, _, wrapped := lexicalConstraintEnvironments(t)
	fn := &runtime.FunctionValue{MethodSet: &runtime.MethodSet{TargetType: ast.NewGenericTypeExpression(ast.Ty("Wrap"), []ast.TypeExpression{ast.Ty("T")}), GenericParams: []*ast.GenericParameter{lexicalValuedParameter()}}}
	for repeat := 0; repeat < 2; repeat++ {
		if err := i.enforceMethodSetConstraints(fn, wrapped, owner); err != nil {
			t.Fatalf("owner method constraint rejected: %v", err)
		}
		if err := i.enforceMethodSetConstraints(fn, wrapped, consumer); err == nil {
			t.Fatal("consumer reused a cached private method-set proof")
		}
	}
}

func TestBoundMethodCacheRetainsLexicalPackage(t *testing.T) {
	i, owner, consumer, seed, _ := lexicalConstraintEnvironments(t)
	definition, err := owner.Get("Item")
	if err != nil {
		t.Fatal(err)
	}
	consumer.Define("Item", definition)
	for repeat := 0; repeat < 2; repeat++ {
		method, err := i.resolveMethodFromPool(owner, "value", seed, "Valued")
		if err != nil || method == nil {
			t.Fatalf("owner method unavailable: %v", err)
		}
		method, err = i.resolveMethodFromPool(consumer, "value", seed, "Valued")
		if err == nil && method != nil {
			t.Fatal("consumer reused a cached private bound method")
		}
	}
}

func TestStructConstraintUsesLexicalPackage(t *testing.T) {
	i, owner, consumer, _, wrapped := lexicalConstraintEnvironments(t)
	for _, context := range []struct {
		env     *runtime.Environment
		allowed bool
	}{{owner, true}, {consumer, false}, {owner, true}} {
		err := i.enforceStructConstraints(wrapped.Definition.Node, wrapped.TypeArguments, "Wrap", context.env)
		if (err == nil) != context.allowed {
			t.Fatalf("constructor constraint allowed=%v: %v", context.allowed, err)
		}
	}
}

func TestHostPublicMethodScopePreservesPrivateIsolation(t *testing.T) {
	i, _, consumer, seed, _ := lexicalConstraintEnvironments(t)
	for repeat := 0; repeat < 2; repeat++ {
		public, err := i.resolveMethodFromPool(consumer, "public_value", seed, "PublicValued")
		if err != nil || public == nil {
			t.Fatalf("host-loaded public method unavailable: %v", err)
		}
		private, err := i.resolveMethodFromPool(consumer, "value", seed, "Valued")
		if err == nil && private != nil {
			t.Fatal("host public scope exposed a private implementation")
		}
	}

	i.currentPackage = "lexical_constraint.unrelated"
	if public, err := i.resolveMethodFromPool(consumer, "public_value", seed, "PublicValued"); err == nil && public != nil {
		t.Fatal("host-only public fallback was reused at a non-host import site")
	}
}

func TestHostConstraintCachesRespectInvocationScope(t *testing.T) {
	i, _, consumer, seed, wrapped := lexicalConstraintEnvironments(t)
	parameter := ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("PublicValued")))
	declaration := ast.Fn("read", []*ast.FunctionParameter{ast.Param("item", ast.Ty("T"))}, []ast.Statement{ast.Ret(ast.Int(7))}, ast.Ty("i64"), []*ast.GenericParameter{parameter}, nil, false, false)
	call := ast.CallT(ast.ID("read"), []ast.TypeExpression{i.typeExpressionFromValue(seed)}, ast.ID("seed"))
	method := &runtime.FunctionValue{MethodSet: &runtime.MethodSet{TargetType: ast.NewGenericTypeExpression(ast.Ty("Wrap"), []ast.TypeExpression{ast.Ty("T")}), GenericParams: []*ast.GenericParameter{parameter}}}
	for _, scope := range []struct {
		pkg     string
		allowed bool
	}{{"", true}, {"unrelated.nonhost", false}, {"", true}} {
		i.currentPackage = scope.pkg
		if err := i.enforceGenericConstraintsIfAny(declaration, call, consumer); (err == nil) != scope.allowed {
			t.Fatalf("function scope %q, allowed %v: %v", scope.pkg, scope.allowed, err)
		}
		if err := i.enforceMethodSetConstraints(method, wrapped, consumer); (err == nil) != scope.allowed {
			t.Fatalf("method scope %q, allowed %v: %v", scope.pkg, scope.allowed, err)
		}
	}
}
