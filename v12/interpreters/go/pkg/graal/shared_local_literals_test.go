package graal

import "testing"

func TestSharedLocalLiteralStorage(t *testing.T) {
	prefix := `struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}};`
	for _, test := range []struct{ name, source, want string }{
		{"initial_and_assigned_value", `fn main(){x:=Stop {};read:=fn()->bool {x match{case _:Stop=>true,case _=>false}};print(read());r:=(x=11);print(r);print(read())}`, "true\n11\nfalse\n"},
		{"loop_join", `fn main(){x:=Stop {};read:=fn()->bool {x match{case _:Stop=>true,case _=>false}};i:=0;while i < 2 {x=11;i+=1};print(read())}`, "false\n"},
		{"shadowed_parameter", `fn main(){x:=Stop {};read:=fn()->String{x.message()};inner:=fn(x:i32)->i32{x=12;x};print(inner(3));print(read())}`, "12\nstop\n"},
		{"shadowed_block", `fn main(){x:=Stop {};read:=fn()->String{x.message()};do{x:="inner";x="changed";print(x)};print(read())}`, "changed\nstop\n"},
		{"numeric_width", `fn main(){x:=7_i64;read:=fn()->String{x match {case _:i64=>"i64",case _=>"wrong"}};if true{x=11};print(read())}`, "i64\n"},
		{"generic_logical_or", `fn main(){read:=@ || "fallback";print(read(false));print(read(3));print(read(nil));print(read(Stop {}))}`, "fallback\n3\nfallback\nstop\n"},
		{"generic_logical_and", `fn main(){read:=@ && "next";print(read(false));print(read(3));print(read(nil));print(read(Stop {}))}`, "false\nnext\nnil\nnext\n"},
		{"generic_logical_not", `fn main(){read:=!@;print(read(false));print(read(3));print(read(nil));print(read(Stop {}))}`, "true\nfalse\ntrue\nfalse\n"},
		{"captured", `fn main(){x:=Stop {};read:=fn()->bool {x match{case _:Stop=>true,case _=>false}};x=11;print(read())}`, "false\n"},
		{"placeholder", `fn main(){x:=Stop {};read:=@ || (x match{case _:Stop=>true,case _=>false});x=11;print(read(false))}`, "false\n"},
		{"conditional", `fn choose(flag:bool)->bool{x:=Stop {};if flag {x=11};x match{case _:Stop=>true,case _=>false}};fn main(){print(choose(false));print(choose(true))}`, "true\nfalse\n"},
		{"numeric_to_text", `fn main(){x:=7_i64;read:=fn(){x};x="now";print(read())}`, "now\n"},
		{"closure_write", `fn main(){x:=Stop {};write:=fn()->void {x=11};read:=fn()->bool {x match{case _:Stop=>true,case _=>false}};print(read());write();print(read())}`, "true\nfalse\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "shared_local_literals.able", prefix+test.source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestSharedLocalStorageFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_shared_local_storage/main.able", "true\n11\nfalse\ntrue\nfalse\ntrue\nfalse\ntrue\nfalse\n23\ni64\nnow\n12\nstop\nfallback\n3\nfallback\nfalse\nnext\nnil\nnext\n")
}
