package graal

import (
	"strings"
	"testing"
)

func TestCallOperandTransfers(t *testing.T) {
	for _, tc := range []struct{ name, prefix, body, want string }{
		{"direct", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b}`, `print(work(do{print("first");1_i64},do{print("second");raise "stop"})rescue{case e:Error=>e.message()})`, "first\nsecond\nstop\n"},
		{"spawn", `struct Box;methods Box{fn work(self:Self,a:i64,b:i64)->i64{print("wrong body");a+b}}`, `box:=Box;do{spawn box.work(do{print("argument");raise "stop"},do{print("later");2_i64});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument\nstop\n"},
		{"return", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b};fn run()->i64{work(do{print("prefix");7_i64},do{return 41_i64});99_i64}`, `print(run())`, "prefix\n41\n"},
		{"break", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b}`, `value:=breakpoint 'done{work(1_i64,do{break 'done 42_i64});99_i64};print(value)`, "42\n"},
		{"continue", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b}`, `n:=0;while n < 2 {n+=1;work(1_i64,do{continue});print("wrong")};print(n)`, "2\n"},
		{"ensure", `fn work(a:i64)->i64{print("wrong body");a};fn run()->i64{do{work(do{do{return 43_i64}ensure{print("inner")}})}ensure{print("outer")};99_i64}`, `print(run())`, "inner\nouter\n43\n"},
		{"short_circuit", `fn work(n:i64)->bool{print("wrong body");true}`, `print(false&&work(do{raise "stop"}));print(true||work(do{raise "stop"}));print((true&&work(do{raise "stop"}))rescue{case e:Error=>false})`, "false\ntrue\nfalse\n"},
		{"condition", `fn work(n:i64)->bool{print("wrong body");true}`, `for ok in [true,false]{print((if ok{7_i64}elsif work(do{raise "stop"}){8_i64}else{9_i64})rescue{case e:Error=>10_i64})}`, "7\n10\n"},
		{"safe", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{print("wrong body");n}}`, `for box:?Box in [nil,Box]{print(box?.work(do{raise "stop"})rescue{case e:Error=>e.message()})}`, "nil\nstop\n"},
		{"safe_spawn", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{print("wrong body");n}}`, `for box:?Box in [nil,Box]{do{task:=spawn box?.work(do{raise "stop"});print(task.value())}rescue{case e:Error=>print(e.message())}}`, "nil\nstop\n"},
		{"typed_rescue", `fn work(n:i64)->i64{print("wrong body");n};fn text()->String{work(do{raise "stop"})rescue{case e:Error=>"handled"}}`, `print(text())`, "handled\n"},
		{"variable_logic", `fn work(n:i64)->bool{print("wrong body");true};fn run(ok:bool)->i64{print(ok&&work(do{return 44_i64}));5_i64}`, `print(run(false));print(run(true))`, "false\n5\n44\n"},
		{"while_condition", `fn work(n:i64)->bool{print("wrong body");true}`, `do{do{while work(do{raise "stop"}){print("wrong")}}ensure{print("cleanup")}}rescue{case e:Error=>print(e.message())}`, "cleanup\nstop\n"},
		{"match_guard", `fn work(n:i64)->bool{print("wrong body");true}`, `for n in [1,2]{print((n match{case 1 if work(do{raise "stop"})=>7_i64,case _=>8_i64})rescue{case e:Error=>9_i64})}`, "9\n8\n"},
		{"rescue_guard", `fn work(n:i64)->bool{print("wrong body");true}`, `print((do{raise "first"}rescue{case e:Error if work(do{raise "stop"})=>7_i64,case _=>8_i64})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"array", `fn work(n:i64)->i64{print("wrong body");n}`, `do{items:Array i64:=[do{print("first");1_i64},work(do{raise "stop"})];print("wrong")}rescue{case e:Error=>print(e.message())}`, "first\nstop\n"},
		{"struct", `struct Pair{a:i64,b:i64};fn work(n:i64)->i64{print("wrong body");n}`, `do{Pair{a:do{print("first");1_i64},b:work(do{raise "stop"})};print("wrong")}rescue{case e:Error=>print(e.message())}`, "first\nstop\n"},
		{"or_handler", `fn work(n:i64)->i64{print("wrong body");n};fn run(value:?i64)->i64{value or{work(do{return 45_i64})}}`, `print(run(7_i64));print(run(nil))`, "7\n45\n"},
		{"void_return", `fn work(n:i64)->i64{print("wrong body");n};fn run()->void{work(do{return});print("wrong")}`, `run();print("returned")`, "returned\n"},
		{"placeholder", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b}`, `f:i64->i64:=work(@,do{print("argument");raise "stop"});print("constructed");print(f(1_i64)rescue{case e:Error=>e.message()})`, "constructed\nargument\nstop\n"},
		{"interface", `interface Use{fn work(self:Self,n:i64)->i64};struct Box;impl Use for Box{fn work(self:Self,n:i64)->i64{print("wrong body");n}}`, `box:Use:=Box;print(box.work(do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"apply", `interface Apply A R{fn apply(self:Self,n:A)->R};struct Box;impl Apply i64 i64 for Box{fn apply(self:Self,n:i64)->i64{print("wrong body");n}}`, `box:=Box;print(box(do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"function_value", ``, `f:i64->i64:=fn(n:i64)->i64{print("wrong body");n};print(f(do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"partial", `fn work(a:i64,b:i64)->i64{print("wrong body");a+b}`, `do{f:=work(do{print("argument");raise "stop"});print("wrong")}rescue{case e:Error=>print(e.message())}`, "argument\nstop\n"},
		{"match_body", `fn work(n:i64)->i64{print("wrong body");n}`, `for n in [1,2]{print((n match{case 1=>work(do{raise "stop"}),case _=>7_i64})rescue{case e:Error=>8_i64})}`, "8\n7\n"},
		{"typed_condition", `fn work(n:i64)->bool{print("wrong body");true};fn text(ok:bool)->String{if ok{"yes"}elsif work(do{raise "stop"}){7_i64}else{false}}`, `print(text(true));print(text(false)rescue{case e:Error=>e.message()})`, "yes\nstop\n"},
		{"typed_condition_no_else", `fn work(n:i64)->bool{print("wrong body");true};fn run()->i64{if work(do{return 46_i64}){99_i64}}`, `print(run())`, "46\n"},
		{"generic_explicit", `fn identity<T>(n:T)->T{print("wrong body");n}`, `print(identity<i64>(do{raise "stop"})rescue{case e:Error=>e.message()})`, "stop\n"},
		{"generic_sibling", `fn first<T>(a:T,b:T)->T{print("wrong body");a}`, `print(first(do{raise "stop"},7_i64)rescue{case e:Error=>e.message()})`, "stop\n"},
		{"generic_context", `fn identity<T>(n:T)->T{print("wrong body");n}`, `do{n:i64:=identity(do{raise "stop"});print("wrong")}rescue{case e:Error=>print(e.message())}`, "stop\n"},
		{"statement_match_prefix", `fn sum(a:i64,b:i64)->i64{a+b};fn predicate(n:i64)->bool{true};fn run(n:i64)->i64{sum(5_i64,do{n match{case 1 if predicate(do{raise "stop"})=>print("wrong"),case _=>void};2_i64})}`, `print(run(2_i64));print(run(1_i64)rescue{case _:Error=>9_i64})`, "7\n9\n"},
		{"safe_sequence", `struct Box;methods Box{fn work(self:Self,n:i64)->i64{n}}`, `do{do{Box?.work(do{raise "stop"});99_i64}ensure{print("cleanup")}}rescue{case e:Error=>print(e.message())}`, "cleanup\nstop\n"},
		{"logic_sequence", `fn work(n:i64)->bool{true}`, `do{do{true&&work(do{raise "stop"});99_i64}ensure{print("cleanup")}}rescue{case e:Error=>print(e.message())}`, "cleanup\nstop\n"},
		{"match_sequence", `fn work(n:i64)->i64{n}`, `do{do{1 match{case _=>work(do{raise "stop"})};99_i64}ensure{print("cleanup")}}rescue{case e:Error=>print(e.message())}`, "cleanup\nstop\n"},
		{"binding_sequence", `fn work(n:i64)->i64{n}`, `do{do{x:=work(do{raise "stop"});99_i64}ensure{print("cleanup")}}rescue{case e:Error=>print(e.message())}`, "cleanup\nstop\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "operand_"+tc.name+".able", tc.prefix+`;fn main(){`+tc.body+`}`)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCallOperandTransfersKeepDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, source string }{
		{"unknown", `fn main(){missing(do{raise "stop"})}`},
		{"wrong_arity", `fn work(n:i64)->i64{n};fn main(){work(do{raise "stop"},1_i64)}`},
		{"wrong_earlier_type", `fn work(a:i64,b:i64)->i64{a+b};fn main(){work("wrong",do{raise "stop"})}`},
		{"wrong_later_type", `fn work(a:i64,b:i64)->i64{a+b};fn main(){work(do{raise "stop"},"wrong")}`},
		{"wrong_return", `fn work(n:i64)->i64{n};fn run()->i64{work(do{return "wrong"})};fn main(){}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := compileSource("operand_diagnostic_"+tc.name+".able", []byte(tc.source))
			if err == nil {
				t.Fatal("invalid source was accepted after a non-returning operand")
			}
			if strings.Contains(err.Error(), transferredOperand.Error()) {
				t.Fatalf("internal transfer notification escaped: %v", err)
			}
		})
	}
}

func TestDynamicCallOperandTransfers(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"call", `f:=p.eval("fn(a:i64,b:i64)->i64{print(\"wrong body\");a+b}")or{e=>raise e};print(f(do{print("first");7_i64},do{raise "stop"})rescue{case e:Error=>e.message()})`, "first\nstop\n"},
		{"spawn", `f:=p.eval("fn(a:i64,b:i64)->i64{print(\"wrong body\");a+b}")or{e=>raise e};do{task:=spawn f(do{raise "stop"},do{print("later");7_i64});print("wrong")}rescue{case e:Error=>print(e.message())}`, "stop\n"},
		{"known_dynamic", `p.def("fn work(a:i64,b:i64)->i64{a+b};fn run()->i64{work(do{raise \"stop\"},\"wrong\")}")or{e=>raise e};print("defined");dynimport operand.known_dynamic.{run};print(run()rescue{case e:Error=>e.message()})`, "defined\nstop\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := `fn main()->void{p:=dyn.def_package("operand.` + tc.name + `")or{e=>raise e};` + tc.body + `}`
			if got := runJar(t, graalJava(t), compileJar(t, "dynamic_operand_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCallOperandTransfersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_31_call_operand_transfers/main.able", "first\nsecond\nstop\nspawn\ncaller\nprefix\ncleanup\n43\n44\nnil\nsafe\n9\n8\nfalse\ntrue\ngeneric\n7\n9\ndynamic\n")
}

func TestDynamicGuardedOperandTransfers(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"call", `for ok in [false,true]{box:=make(ok);print(box?.work(do{raise "stop"})rescue{case e:Error=>e.message()})}`, "nil\nstop\n"},
		{"spawn", `for ok in [false,true]{box:=make(ok);do{task:=spawn box?.work(do{raise "stop"});print(task.value())}rescue{case e:Error=>print(e.message())}}`, "nil\nstop\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			producer := `struct Box{work:i64->i64};fn make(ok:bool)->?Box{if ok{Box{work:fn(n:i64)->i64{print("wrong body");n}}}else{nil}}`
			source := dynamicIndexProgram("operand_safe_"+tc.name, producer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "dynamic_guard_operand_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
