package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestCallableTaskProofIsPerBody(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, local, function string
		pure                          bool
	}{
		{"arithmetic", "", "", `fn(n:i64)->i64{n+1_i64}`, true},
		{"wrapping", "", "", `fn(n:i64)->i64{n.wrapping_add(1_i64)}`, true},
		{"saturating", "", "", `fn(n:u8)->u8{n.saturating_add(1_u8)}`, true},
		{"boolean", "", "", `fn(n:bool)->bool{if n{false}else{true}}`, true},
		{"void", "", "", `fn()->void{}`, true},
		{"captured", "", "offset:=7_i64;", `fn(n:i64)->i64{n+offset}`, false},
		{"global", "offset:=7_i64;", "", `fn(n:i64)->i64{n+offset}`, false},
		{"helper", "fn helper(n:i64)->i64{n+1_i64};", "", `fn(n:i64)->i64{helper(n)}`, false},
		{"shadow", "fn helper(n:i64)->i64{n};fn other(n:i64)->i64{print(n);n};", "", `fn(n:i64)->i64{helper:=other;helper(n)}`, false},
		{"callback", "", "", `fn(f:i64->i64,n:i64)->i64{f(n)}`, false},
		{"nominal", "struct Box;methods Box{fn wrapping_add(self:Self,n:i64)->i64{print(n);n}};", "", `fn(b:Box)->i64{b.wrapping_add(7_i64)}`, false},
		{"context", "", "", `fn()->bool{future_cancelled()}`, false},
		{"pipe", "interface Apply A R{fn apply(self:Self,arg:A)->R};impl Apply i64 i64 for i64{fn apply(self:Self,arg:i64)->i64{print(arg);arg}};", "", `fn(n:i64)->i64{n |> 7_i64}`, false},
		{"divmod", "", "", `fn(n:i64)->i64{pair:=n /% 2_i64;n}`, false},
		{"loop", "", "", `fn(n:i64)->i64{while n > 0_i64{n-=1_i64};n}`, false},
		{"large", "", "", `fn(n:i64)->i64{` + strings.Repeat("n;", 1100) + "n}", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			image, err := compileSource("callable_proof_"+tc.name+".able", []byte(tc.prefix+`fn main(){`+tc.local+`work:=`+tc.function+`;void}`))
			if err != nil {
				t.Fatal(err)
			}
			archive, err := zip.NewReader(bytes.NewReader(image), int64(len(image)))
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, entry := range archive.File {
				if !strings.HasPrefix(entry.Name, "able/prog/Lam_") || !strings.HasSuffix(entry.Name, ".class") {
					continue
				}
				reader, err := entry.Open()
				if err != nil {
					t.Fatal(err)
				}
				data, err := io.ReadAll(reader)
				reader.Close()
				if err != nil {
					t.Fatal(err)
				}
				count++
				if got := bytes.Contains(data, []byte("able/prog/OpenSpawn$PureFunction")); got != tc.pure {
					t.Fatalf("closed pure body proof=%t, want %t", got, tc.pure)
				}
			}
			if count != 1 {
				t.Fatalf("expected one lambda implementation, got %d", count)
			}
		})
	}
}

func TestOpenCallableTaskProofResults(t *testing.T) {
	for _, tc := range []struct{ name, producer, body, want string }{
		{"wrapping", `fn make()->(u8->u8){fn(n:u8)->u8{n.wrapping_add(1_u8)}}`, `f:=make();task:=spawn f(255_u8);print(task.value()or{e=>raise e});task.cancel();print(task.value()or{e=>raise e})`, "0\n0\n"},
		{"wide", `fn make()->(u128->u128){fn(n:u128)->u128{n.wrapping_add(1_u128)}}`, `f:=make();task:=spawn f(340282366920938463463374607431768211455_u128);print(task.value()or{e=>raise e})`, "0\n"},
		{"false", `fn make()->(bool->bool){fn(n:bool)->bool{if n{false}else{true}}}`, `f:=make();task:=spawn f(true);print(task.value()or{true})`, "false\n"},
		{"void", `fn make()->(()->void){fn()->void{}}`, `f:=make();task:=spawn f();print((task.value()or{e=>raise e})==void)`, "true\n"},
		{"failure", `fn make()->(i64->i64){fn(n:i64)->i64{7_i64 // n}}`, `f:=make();task:=spawn f(0_i64);print("created");print(task.value()or{e=>text:String:=e.message();text.contains("division by zero")});print(task.value()or{e=>text:String:=e.message();text.contains("division by zero")});print(task.status()match{case Failed{error}=>true,case _=>false});do{value:=task.value()!!;print("wrong")}rescue{case _:DivisionByZeroError=>print("original")}`, "created\ntrue\ntrue\ntrue\noriginal\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("callable_proof_"+tc.name, tc.producer, tc.body)
			if got := runJar(t, graalJava(t), compileJar(t, "callable_proof_"+tc.name+".able", source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestOpenCallableTaskProofRelinksPerValue(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void{
 p:=dyn.def_package("proof.relink.producer")or{e=>raise e}
 p.def("import able.kernel.{Channel};gate:Channel i32:=Channel.new(0);fn make()->(i64->i64){fn(n:i64)->i64{n.wrapping_add(1_i64)}};fn release()->void{gate.send(1)}")or{e=>raise e}
 q:=dyn.def_package("proof.relink.consumer")or{e=>raise e}
 q.def("fn run(block:bool)->void{dynimport proof.relink.producer.{make,release};f:=make();task:=spawn f(7_i64);if block{print(task.status()match{case Pending=>true,case _=>false});release()};print(task.value()or{e=>raise e})}")or{e=>raise e}
 dynimport proof.relink.consumer.{run}
 run(false)
 p.def("fn make()->(i64->i64){fn(n:i64)->i64{gate.receive();n.wrapping_add(100_i64)}}")or{e=>raise e}
 run(true)
 p.def("fn make()->(i64->i64){fn(n:i64)->i64{n.wrapping_add(2_i64)}}")or{e=>raise e}
 run(false)
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "callable_proof_relink.able", source)); got != "8\ntrue\n107\n9\n" {
		t.Fatalf("proof crossed a changed body: %q", got)
	}
}

func TestCallableTaskProofSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_30_callable_task_proofs/main.able", "8\ntrue\n107\n9\n")
}
