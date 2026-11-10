package interpreter

import (
	"reflect"
	"testing"
)

func TestLexicalUFCSReferenceModes(t *testing.T) {
	cases := []struct {
		name, source string
		want         []string
	}{
		{"alias", `fn plus(a:i32,b:i32)->i32{a+b};fn main(){copy:=plus;print(3.copy(4))}`, []string{"7"}},
		{"typed_bound", `fn plus(a:i32,b:i32)->i32{a+b};fn main(){copy:(i32,i32)->i32:=plus;held:=3.copy;print(held(4))}`, []string{"7"}},
		{"factory_bound", `fn plus(a:i32,b:i32)->i32{a+b};fn factory()->((i32,i32)->i32){plus};fn main(){copy:=factory();held:=3.copy;print(held(4))}`, []string{"7"}},
		{"generic", `fn main(){count:=0;fn choose<T>(a:T,b:T)->T{count+=1;b};print(3.choose(4));print("a".choose<String>("b"));print(count)}`, []string{"4", "b", "2"}},
		{"order", `fn old(a:i32,b:i32)->String{"old"};fn changed(a:i32,b:i32)->String{"new"};fn main(){call:=old;fn change()->i32{call=changed;3};print(1.call(change()));print(1.call(2))}`, []string{"old", "new"}},
		{"bound", `fn old(a:i32,b:i32)->String{"old"};fn changed(a:i32,b:i32)->String{"new"};fn main(){call:=old;held:=1.call;call=changed;print(held(4));print(1.call(4))}`, []string{"old", "new"}},
		{"parameter", `fn plus(a:i32,b:i32)->i32{a+b};fn invoke(call:(i32,i32)->i32)->i32{3.call(4)};fn main(){print(invoke(plus))}`, []string{"7"}},
		{"captured", `fn plus(a:i32,b:i32)->i32{a+b};fn main(){copy:=plus;fn invoke()->i32{3.copy(4)};print(invoke())}`, []string{"7"}},
		{"bound_partial", `struct Counter{value:i32};methods Counter{fn add(self:Self,a:i32,b:i32)->i32{self.value+a+b}};fn main(){counter:=Counter{value:20};held:=counter.add;partial:=held(3);print(partial(4));print(counter.add(3)(4))}`, []string{"27", "27"}},
	}
	for _, tc := range cases {
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(tc.name+"/"+string(mode), func(t *testing.T) {
				got, err := runStdlibExecSource(t, tc.source, mode)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v, %v; want %v", got, err, tc.want)
				}
			})
		}
	}
}
