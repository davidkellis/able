package graal

import "testing"

func TestGenericCompletionReceiverArgumentsPreserveStoredErrors(t *testing.T) {
	source := "import able.collections.array.*\n" + genericCompletionProblem + `
fn check()->!void{
 items:Array<!void> :=[void]
 p:=Problem{code:7_i64}
 print(items.set(0,p)==void)
 items.set(0,p)!
 print("after")
 p.code=17_i64
 err:Error:=Problem{code:-1_i64}
 print(items.get(0)or{err=>err match{case failure:Error=>failure.message(),case nil=>"nil"}})
 void
}
fn main(){check()or{e=>raise e}}`
	runScopedSource(t, source, "true\nafter\n17\n", false)
}
