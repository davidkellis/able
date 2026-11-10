package interpreter

import (
	"reflect"
	"testing"
)

func TestImplicitReceiverFollowsParameterStorage(t *testing.T) {
	source := `struct Box {value:i32}
methods Box {fn reset(self:Self)->i32 {self=Box{value:13};#value}}
fn changed(first:Box)->i32 {
 old:=first
 first=Box{value:9}
 print(#value)
 #value=11
 print(first.value)
 print(old.value)
 do {first:=Box{value:99};print(first.value);print(#value)}
 #value
}
fn captured(first:Box)->i32 {change:=fn(){first=Box{value:17}};change();#value}
fn main(){
 print(changed(Box{value:3}))
 callback:=fn(first:Box)->i32 {first=Box{value:7};#value}
 print(callback(Box{value:2}))
 print(Box{value:3}.reset())
 print(captured(Box{value:1}))
}`
	want := []string{"9", "11", "3", "99", "11", "11", "7", "13", "17"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, source, mode)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("parameter storage: got %v, want %v, error %v", got, want, err)
			}
		})
	}
}
