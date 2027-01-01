package graal

import "testing"

func TestScopedGenericSpawnPreparesArgumentsInCaller(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self,n:i64)->i64{print("body");n}}
` + scopedArrayProducer + `
 task:Future i64:=spawn a.inspect(do{print("argument");7_i64})
 print(task.value()or{e=>raise e})
 do{wrong:=spawn a.inspect("wrong");print("submitted")}rescue{case _:Error=>print("caller")}
 spawn a.inspect(do{print("return");return;9_i64});print("wrong")
}`
	runScopedSource(t, source, "argument\nbody\n7\ncaller\nreturn\n", false)
}

func TestScopedGenericSpawnBodyFailureBelongsToFuture(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self)->i64{raise "body failure";0_i64}}
` + scopedArrayProducer + `
 task:=spawn a.inspect()
 print(task.value()or{e=>text:String:=e.message();text.contains("body failure")})
}`
	runScopedSource(t, source, "true\n", false)
}

func TestScopedGenericSpawnKeepsNestedFutureHandle(t *testing.T) {
	source := `methods Array T{fn inspect(self:Self)->Future i64{spawn do{17_i64}}}
` + scopedArrayProducer + `
 outer:Future(Future i64):=spawn a.inspect()
 inner:Future i64:=outer.value()or{e=>raise e}
 print(inner.value()or{e=>raise e})
}`
	runScopedSource(t, source, "17\n", false)
}

func TestScopedGenericSpawnUsesVirtualThreads(t *testing.T) {
	source := `extern java fn virtual_worker()->bool{return Thread.currentThread().isVirtual();}
methods Array T{fn inspect(self:Self)->bool{virtual_worker()}}
` + scopedArrayProducer + `
 task:Future bool:=spawn a.inspect()
 print(task.value()or{e=>raise e})
}`
	runScopedSource(t, source, "true\n", false)
}
