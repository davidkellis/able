package interpreter

import (
	"reflect"
	"testing"
)

func TestInheritedDefaultDictionaryBindsTransitiveBaseArguments(t *testing.T) {
	source := `package demo
interface Parent T for Self {
 fn value(self:Self)->T
 fn read(self:Self)->T {self.value()}
}
interface Middle K V for Self : Parent V {}
interface Child X Y for Self : Middle Y X {}
struct Box {item:i32}
impl Child i32 String for Box {fn value(self:Self)->i32 {self.item}}
fn main() {
 child:Child i32 String:=Box {item:42}
 print(child.read())
 parent:Parent i32:=child
 print(parent.read())
}`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, source, mode)
			if err != nil || !reflect.DeepEqual(got, []string{"42", "42"}) {
				t.Fatalf("inherited default: stdout %v, error %v", got, err)
			}
		})
	}
}
