package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestCanonicalCallableABI(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"record_argument", `struct Box T{value:T};fn use(b:Box ((void|i64)->String))->String{b.value(7_i64)};fn main(){b:=Box{value:fn(x:i64|void)->String{x match{case void=>"unit",case n:i64=>"integer"}}};print(use(b))}`, "integer\n"},
		{"record_mutation", `type A=(i64|void)->(i64|void);type B=(void|i64)->(void|i64);struct Box T{value:T};fn replace(b:Box B){b.value=fn(x:void|i64)->(void|i64){x}};fn main(){b:=Box{value:fn(x:i64|void)->(i64|void){void}};alias:=b;replace(b);print((alias.value(11_i64)) match{case void=>"unit",case n:i64=>n});print((b.value(void)) match{case void=>"unit",case n:i64=>n});alias.value=fn(x:i64|void)->(i64|void){13_i64};print((b.value(void)) match{case void=>"unit",case n:i64=>n})}`, "11\nunit\n13\n"},
		{"factory_method", `struct Box T{value:T};methods Box T{fn get(self:Self)->T{self.value}};fn make<T>(x:T)->Box T{Box{value:x}};fn use(b:Box ((void|i64)->(void|i64))){print((b.get()(17_i64)) match{case void=>"unit",case n:i64=>n});print((b.get()(void)) match{case void=>"unit",case n:i64=>n})};fn main(){f:=fn(x:i64|void)->(i64|void){x};use(make(f));use(make<((void|i64)->(void|i64))>(f))}`, "17\nunit\n17\nunit\n"},
		{"array_alias", `type B=(void|i64)->String;fn use(xs:Array B)->void{print((xs[0]!!)(19_i64));xs[0]=fn(x:void|i64)->String{"changed"}};fn main(){xs:=[fn(x:i64|void)->String{"original"}];alias:=xs;use(xs);print((alias[0]!)(void))}`, "original\nchanged\n"},
		{"outcomes", `struct Box T{value:T};fn use(b:Box ((?(void|i64))->?(void|i64))){print((b.value(23_i64)) match{case void=>"unit",case n:i64=>n});print((b.value(void)) match{case void=>"unit",case n:i64=>n});print(b.value(nil))};fn main(){b:=Box{value:fn(x:?(i64|void))->?(i64|void){x}};use(b)}`, "23\nunit\nnil\n"},
		{"result", `struct Box T{value:T};fn use(b:Box ((!(void|i64))->!(void|i64))){print((b.value(29_i64)) match{case void=>"unit",case n:i64=>n});print((b.value(void)) match{case void=>"unit",case n:i64=>n})};fn main(){b:=Box{value:fn(x:!(i64|void))->!(i64|void){x}};use(b)}`, "29\nunit\n"},
		{"nested", `struct Box T{value:T};fn use(b:Box (((void|i64)->(void|i64))->(void|i64))){print(b.value(fn(x:void|i64)->(void|i64){x}))};fn main(){b:=Box{value:fn(f:(i64|void)->(i64|void))->(i64|void){f(31_i64)}};use(b)}`, "31\n"},
		{"wide_effects", `struct Box T{value:T};fn use(b:Box ((i64,void|i64,f64)->(void|i64))){print((b.value(37_i64,void,2.0)) match{case void=>"unit",case n:i64=>n});print((b.value(41_i64,43_i64,3.0)) match{case void=>"unit",case n:i64=>n})};fn main(){count:=0_i64;b:=Box{value:fn(a:i64,x:i64|void,z:f64)->(i64|void){count+=1_i64;print(a);print(z);x}};use(b);print(count)}`, "37\n2.0\nunit\n41\n3.0\n43\n2\n"},
		{"named_partial", `struct Box T{value:T};fn echo(x:i64|void)->(i64|void){x};fn pair(a:i64,x:i64|void)->(i64|void){print(a);x};fn use(b:Box ((void|i64)->(void|i64))){print(b.value(47_i64))};fn main(){use(Box{value:echo});f:=pair(53_i64);use(Box{value:f})}`, "47\n53\n47\n"},
		{"spawn", `fn main(){f:=fn(x:i64|void)->(i64|void){x};task:=spawn f(59_i64);print(task.value()!)}`, "59\n"},
		{"generic_closure", `struct Box T{value:T};fn use(b:Box ((void|i64)->(void|i64))){print(b.value(61_i64))};fn main(){f:=fn<T>(x:T)->T{x};typed:((i64|void)->(i64|void)):=f;use(Box{value:typed})}`, "61\n"},
		{"semantic_transport", `fn main(){f:=fn(x:i64|void)->(i64|void){x};h:=__able_channel_new(1);__able_channel_send(h,f);value:=__able_channel_receive(h);print(value match{case g:((void|i64)->(void|i64))=>g(67_i64),case _=>0_i64});__able_channel_close(h)}`, "67\n"},
		{"nested_union", `struct Box T{value:T};fn invoke(b:Box ((String|((void|i64)->i64))->i64))->i64{b.value(fn(x:void|i64)->i64{97_i64})};fn main(){f:=fn(value:(((i64|void)->i64)|String))->i64{value match{case cb:((i64|void)->i64)=>cb(void),case _:String=>0_i64}};print(f(fn(x:i64|void)->i64{89_i64}));print(invoke(Box{value:f}))}`, "89\n97\n"},
		{"destructure_copy", `struct Box T{value:T};fn use(b:Box ((void|i64)->(void|i64))){ {value::f}:=b;print(f(71_i64));copy:=Box{...b,value:fn(x:void|i64)->(void|i64){73_i64}};print(copy.value(void));print(b.value(79_i64))};fn main(){b:=Box{value:fn(x:i64|void)->(i64|void){x}};use(b)}`, "71\n73\n79\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := tc.source
				if dynamic {
					quoted, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("callable.abi")!;p.def(` + string(quoted) + `)!;dynimport callable.abi.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "callable_abi.able", source)); got != tc.want {
					t.Fatalf("callable ABI: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

// A function in an existing container never converts (spec 4.1.7), nor does one
// in a new container whose signature does not fit (7.2.4).
func TestCanonicalCallableABIRejectsVariantSignatures(t *testing.T) {
	for _, source := range []string{
		`struct Box T{value:T};fn use(b:Box ((void|i64)->String)){};fn main(){use(Box{value:fn(x:i32|void)->String{"wrong"}})}`,
		`struct Box T{value:T};fn use(b:Box ((void|i64)->String)){print(b.value(2_i64))};fn main(){b:=Box{value:fn(x:i64|bool|void)->String{"x"}};use(b)}`,
		`struct Box T{value:T};fn use(b:Box ((void|i64)->String)){};fn main(){use(Box{value:fn(x:i64|void)->void{void}})}`,
		`union A=i64|void;union B=i64|void;struct Box T{value:T};fn use(b:Box (A->String)){print(b.value(4_i64))};fn main(){b:=Box{value:fn(x:B)->String{"x"}};use(b)}`,
		`fn use(xs:Array ((void|i64)->String)){};fn main(){xs:=[fn(x:i32|void)->String{"wrong"}];use(xs)}`,
	} {
		if _, err := compileSource("invalid_callable_abi.able", []byte(source)); err == nil {
			t.Fatalf("variant callback accepted: %s", source)
		}
	}
}

func TestCanonicalCallableABIImportedGenerics(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, dynamic := range []bool{false, true} {
		t.Run(fmt.Sprintf("dynamic=%t", dynamic), func(t *testing.T) {
			body := `import collisions.contracts.{Holder,identity,consume}
fn run(){b:=Holder{value:fn(x:i64|void)->(i64|void){x}};print(consume(identity(b)));print(consume(b))}`
			main := body + ";fn main(){run()}"
			if dynamic {
				quoted, _ := json.Marshal(body)
				main = `fn main(){p:=dyn.def_package("imported.callable.abi")!;p.def(` + string(quoted) + `)!;dynimport imported.callable.abi.{run};run()}`
			}
			entry := writeReexportPackage(t, map[string]string{
				"contracts.able": `package contracts
struct Holder T{value:T};fn identity<T>(value:T)->T{value};fn consume(b:Holder ((void|i64)->(void|i64)))->(void|i64){b.value(83_i64)}`,
				"main.able": main,
			})
			runImplementationEntry(t, entry, "83\n83\n")
		})
	}
}

func TestCanonicalCallableABIPrivateImplementations(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T{fn score(self:Self)->i64}
struct Box T{value:T}
fn make<T:Score>(value:T)->Box ((T|void)->i64){Box{value:fn(x:T|void)->i64{x match{case v:T=>v.score(),case void=>value.score()}}}}`,
		"values.able": `package values
struct Key{value:i64}`,
		"main.able": `package main
import collisions.a.{test::first}
import collisions.b.{test::second}
fn main(){print(first());print(second());print(first());print(second())}`,
	}
	for _, name := range []string{"a", "b"} {
		result := "self.value"
		if name == "b" {
			result = "100_i64+self.value"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts.{Box,Score,make}
import collisions.values.{Key}
private impl Score for Key{fn score(self:Self)->i64{` + result + `}}
fn use(box:Box ((void|Key)->i64))->i64{box.value(Key{value:7_i64})+box.value(void)}
fn test()->i64{box:=make(Key{value:9_i64});use(box)}`
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "16\n216\n16\n216\n")
}

func TestCallableABIContainerConversionsRetainProofGuards(t *testing.T) {
	if _, err := compileSource("callback_proof_shapes.able", []byte(`fn main(){a:=fn(x:i64|void)->i64{0_i64};b:=fn(x:void|i64)->i64{0_i64}}`)); err != nil {
		t.Fatal(err)
	}
	first := allUnions["able/prog/Ui_i64_or_void"]
	if first == nil || allUnions["able/prog/Ui_void_or_i64"] != nil {
		t.Fatal("both spellings of a union share one layout")
	}
	// Inferred unions can still have a layout of their own for the same members.
	second := &unionLayout{name: "reordered", className: "able/prog/Ui_reordered", variants: []valType{first.variants[1], first.variants[0]}}
	registerUnion(second.name, second)
	a := funcType([]valType{unionType(first)}, longType())
	b := funcType([]valType{unionType(second)}, longType())
	if a.same(b) || !equivalentFunctionCarrier(a, b, nil) {
		t.Fatal("probe requires equivalent callbacks with distinct semantic layouts")
	}
	leftFunction, rightFunction := a, b
	leftFunction.dictionaries = []*ifaceLayout{{className: "test/Proof"}}
	rightFunction.dictionaries = []*ifaceLayout{{className: "test/Proof"}}
	bound := map[string]valType{"T": leftFunction}
	parameter := &ast.SimpleTypeExpression{Name: ast.ID("T")}
	if err := bindTypeExpr(parameter, rightFunction, bound, map[string]bool{"T": true}, nil, nil, nil); err == nil {
		t.Fatal("generic inference merged conflicting callback owner proofs")
	}
	for _, kind := range []kindTag{kindArray, kindFuture} {
		left := valType{kind: kind, class: "test/SharedStorage", elem: &a}
		right := valType{kind: kind, class: "test/SharedStorage", elem: &b}
		left.dictionaries = []*ifaceLayout{{className: "test/Proof"}}
		right.dictionaries = []*ifaceLayout{{className: "test/Proof"}}
		if equivalentCallableMember(left, right, nil) {
			t.Fatal("container conversion discarded conflicting captured proofs")
		}
		left.dictionaries[0].isOpaqueProof = true
		if equivalentCallableMember(left, right, nil) {
			t.Fatal("container conversion narrowed an opaque captured proof")
		}
	}
}

func TestCanonicalCallableABIFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_01_canonical_callable_abi/main.able", "integer\n11\nunit\n13\n17\nunit\n17\nunit\noriginal\nchanged\n23\nunit\nnil\n29\nunit\n31\n37\n2.0\nunit\n41\n3.0\n43\n2\n47\n53\n47\n59\n61\n67\n89\n97\ninteger\n11\nunit\n13\n17\nunit\n17\nunit\noriginal\nchanged\n23\nunit\nnil\n29\nunit\n31\n37\n2.0\nunit\n41\n3.0\n43\n2\n47\n53\n47\n59\n61\n67\n89\n97\n")
}
