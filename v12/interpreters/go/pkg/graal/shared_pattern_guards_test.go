package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestSharedPatternGuards(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"optional_assertion", `fn make(present:bool)->?i32{if present{7_i32}else{nil}};fn run_case(present:bool){x:=make(present);read:=fn()->bool{!x};if [n:i32]:=[x]{print(n)}else{print("nil")};x="now";print(read())};fn main(){run_case(false);run_case(true)}`, "nil\nfalse\n7\nfalse\n"},
		{"self_update", `fn main(){[x]:=[0_i32];read:=fn()->String{x match{case _:i32=>"i32",case _:i64=>"i64",case _=>"wrong"}};print(read());[x]=[x+1_i64];print(read())}`, "i32\ni64\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", test.name, dynamic), func(t *testing.T) {
				source := test.source
				if dynamic {
					body := strings.Replace(source, "fn main()", "fn run()", 1)
					quoted, _ := json.Marshal(body)
					source = `fn main(){p:=dyn.def_package("shared.pattern.guards")!;p.def(` + string(quoted) + `)!;dynimport shared.pattern.guards.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "shared_pattern_guards.able", source)); got != test.want {
					t.Fatalf("got %q, want %q", got, test.want)
				}
			})
		}
	}
}
