package graal

import (
	"fmt"
	"strings"
	"testing"
)

func TestSafeGenericFactoryReceiverContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, test := range []struct{ name, source, want string }{
		{"plain", `struct Chain T {value:?T};methods Chain T {
fn empty()->Self{Chain{value:nil}};fn #push(value:T)->Self{Chain{value:value}}}
fn main(){value:=Chain.empty()?.push(7_i64);selected:=value or {Chain i64{value:nil}};print(selected.value or {0_i64})}`, "7\n"},
		{"optional", `struct Chain T {value:?T};methods Chain T {
fn empty(present:bool)->?Self{if present{Chain{value:nil}}else{nil}};fn #push(value:T)->Self{Chain{value:value}}}
fn event()->i64{print("argument");7_i64}
fn main(){value:=Chain.empty(true)?.push(event());selected:=value or {Chain i64{value:nil}};print(selected.value or {0_i64});print(Chain.empty(false)?.push(event())==nil)}`, "argument\n7\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, dynamic := range []bool{false, true} {
				t.Run(fmt.Sprintf("dynamic_%t", dynamic), func(t *testing.T) {
					source := test.source
					if dynamic {
						body := strings.Replace(source, "fn main()", "fn entry()", 1)
						source = fmt.Sprintf(`fn main(){p:=dyn.def_package("checked.safe_factory.%s")!;p.def(%q)!;dynimport checked.safe_factory.%s.{entry};entry()}`, test.name, body, test.name)
					}
					if got := runJar(t, graalJava(t), compileJar(t, "safe_factory_"+test.name+".able", source)); got != test.want {
						t.Fatalf("got %q, want %q", got, test.want)
					}
				})
			}
		})
	}
}
