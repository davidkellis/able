package interpreter

import (
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestExplicitMapLiteralReferenceModes(t *testing.T) {
	source := `import able.kernel.{HashMap,Hash,Eq,Hasher}
struct Secret {value:i64}
impl Eq for Secret {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
impl Hash for Secret {fn hash(self:Self,state:Hasher)->void {state.write_i64(self.value)}}
methods Secret {fn singleton(self:Self)->HashMap Self u8 {#<Self,u8>{self:250}}}
type Byte=u8
type ByteMap=HashMap String Byte
fn wrap<T>(value:T)->HashMap String T {#<String,T>{"key":value}}
fn main() {
 empty:=#<String,Byte>{};empty.raw_set("a",255_u8);print(empty.raw_get("a"))
 map:=#<String,Byte>{"a":254,...#<String,u8>{"b":7}}
 print(map.raw_get("a"));print(map.raw_get("b"));print(wrap<i64>(9_i64).raw_get("key"))
 nested:=#<String,ByteMap>{"inner":#{"byte":253}}
 nested.raw_get("inner") match {case child:ByteMap=>print(child.raw_get("byte")),case nil=>print("missing")}
 source:=#<u8,u8>{7:8};widened:=#<u64,u64>{...source};print(widened.raw_get(7_u64))
 secrets:=#<Secret,u8>{Secret {value:1_i64}:251};print(secrets.raw_get(Secret {value:1_i64}))
 wrapped:=wrap<i64>(9_i64)
 wrapped match {case _:HashMap String i64=>print(true),case _=>print(false)}
 self_map:=(Secret {value:1_i64}).singleton()
 self_map match {case _:HashMap Secret u8=>print(true),case _=>print(false)}
}`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, source, mode)
			if err != nil || !reflect.DeepEqual(got, []string{"255", "254", "7", "9", "253", "8", "251", "true", "true"}) {
				t.Fatalf("explicit map reference: %v, %v", got, err)
			}
		})
	}
}

func TestExplicitMapRuntimeValidationWithoutChecker(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "off")
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, literal := range []string{`#<String>{}`, `#<String,u8>{"bad":"text"}`, `#<String,u8>{"bad":256}`, `#<String,u8>{"bad":7_i64}`, `#<String,u8>{...#<String,i64>{"bad":7}}`, `#<f64,i64>{}`} {
			t.Run(string(mode)+"/"+literal, func(t *testing.T) {
				_, err := runStdlibExecSource(t, "import able.kernel.{HashMap};fn main() {map:="+literal+"}", mode)
				if err == nil || !strings.Contains(err.Error(), "map literal") {
					t.Fatalf("explicit map runtime validation: %v", err)
				}
			})
		}
	}
}

func TestExplicitMapPrivateEmptyKeyProofUsesCallerPackage(t *testing.T) {
	source := `import able.kernel.{HashMap,Hash,Eq,Hasher}
struct Secret {value:i64}
private impl Eq for Secret {fn eq(self:Self,other:Self)->bool {self.value==other.value}}
private impl Hash for Secret {fn hash(self:Self,state:Hasher)->void {state.write_i64(self.value)}}
fn main() {map:=#<Secret,u8>{};print(map.raw_size())}
`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		got, err := runStdlibExecSource(t, source, mode)
		if err != nil || !reflect.DeepEqual(got, []string{"0"}) {
			t.Fatalf("private empty map key proof: %v, %v", got, err)
		}
	}
}

func TestExplicitEmptyMapRetainsConcreteGenericArguments(t *testing.T) {
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		interp := New()
		loadKernelModule(t, interp)
		seedHashMapStruct(t, interp, interp.GlobalEnvironment())
		literal := ast.MapLit(nil, ast.Ty("String"), ast.Ty("V"))
		definition := ast.Fn("typed_empty", nil, []ast.Statement{literal}, nil, []*ast.GenericParameter{ast.GenericParam("V", nil)}, nil, false, false)
		module := ast.Mod([]ast.Statement{definition, ast.CallTS("typed_empty", []ast.TypeExpression{ast.Ty("i64")})}, nil, nil)
		var value runtime.Value
		if mode == testExecTreewalker {
			value = mustEvalModule(t, interp, module)
		} else {
			value = runBytecodeModuleWithInterpreter(t, interp, module)
		}
		instance := value.(*runtime.StructInstanceValue)
		if len(instance.TypeArguments) != 2 || typeExpressionToString(instance.TypeArguments[1]) != "i64" {
			t.Fatalf("%s lost concrete map type arguments: %#v", mode, instance.TypeArguments)
		}
	}
}
