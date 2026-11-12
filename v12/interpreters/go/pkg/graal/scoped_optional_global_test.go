package graal

import "testing"

func TestScopedGenericOptionalArrayGlobal(t *testing.T) {
	source := `import able.kernel.{Array}
store:Array ?String:=Array.with_capacity(0)
methods Array T{fn touch(self:Self)->?String{store.write_slot(2,"done");store.read_slot(0)}}
fn main(){
 p:=dyn.def_package("scoped.optional.global")or{e=>raise e}
 p.def("fn make()->Array i64{[7_i64]}")or{e=>raise e}
 dynimport scoped.optional.global.{make}
 print(make().touch()==nil);print(store.read_slot(2))
}`
	runScopedSource(t, source, "true\ndone\n", false)
}
