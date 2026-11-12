package graal

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestDynamicForwardedTaskProofRejectsEffects(t *testing.T) {
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, tc := range []struct {
		name, body, argument string
		pure                 bool
	}{
		{"primitive", "n+1_i64", "value", true},
		{"global", "n+offset", "value", false},
		{"live_helper", "helper(n)", "value", false},
		{"output", "print(n);n", "value", false},
		{"context", "future_yield();n", "value", false},
		{"loop", "while n>0_i64{n-=1_i64};n", "value", false},
		{"substitution", "n+1_i64", "7_i64", false},
		{"conversion", "n+1_i64", "value", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetCompileState()
			module, err := p.ParseModule([]byte("fn work(n:i64)->i64{" + tc.body + "};fn entry(value:i64)->i64{work(" + tc.argument + ")}"))
			if err != nil {
				t.Fatal(err)
			}
			integer := integerType(64, false)
			target := &fnSig{fn: module.Body[0].(*ast.FunctionDefinition), params: []valType{integer}, ret: integer}
			entry := &fnSig{fn: module.Body[1].(*ast.FunctionDefinition), params: []valType{integer}, ret: integer, exportedEntry: true, exportedTarget: target}
			if tc.name == "conversion" {
				entry.params[0] = integerType(32, false)
			}
			if got := (&gen{}).dynamicPreparedSpawnIsPure(entry); got != tc.pure {
				t.Fatalf("task proof=%t, want %t", got, tc.pure)
			}
		})
	}
}

func TestDynamicConcreteOverloadTaskProofRelinks(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void{
 p:=dyn.def_package("proof.concrete.producer")or{e=>raise e}
 p.def("import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn work(n:i64)->i64{n+1_i64};fn work(n:bool)->bool{n};fn release()->void{gate.send(1)}")or{e=>raise e}
 q:=dyn.def_package("proof.concrete.consumer")or{e=>raise e}
 q.def("fn run(block:bool)->void{dynimport proof.concrete.producer.{work,release};task:=spawn work(7_i64);if block{print(task.status()match{case Pending=>true,case _=>false});release()};print(task.value()or{e=>raise e})}")or{e=>raise e}
 dynimport proof.concrete.consumer.{run}
 run(false)
 p.def("fn work(n:i64)->i64{gate.receive();n+100_i64};fn work(n:bool)->bool{n}")or{e=>raise e}
 run(true)
 p.def("fn work(n:i64)->i64{n+2_i64};fn work(n:bool)->bool{n}")or{e=>raise e}
 run(false)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "concrete_proof_relink.able", source)); got != "8\ntrue\n107\n9\n" {
		t.Fatalf("task proof crossed a replaced overload body: %q", got)
	}
}
