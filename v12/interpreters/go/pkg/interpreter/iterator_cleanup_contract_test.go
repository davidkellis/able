package interpreter

import (
	"errors"
	"testing"

	"able/interpreter-go/pkg/runtime"
)

const iteratorCleanupPrelude = `struct IteratorEnd {}
struct Issue{code:i32}
impl Error for Issue{fn message(self:Self)->String{"cleanup"};fn cause(self:Self)->?Error{nil}}
failure:=Issue{code:17}
struct Cursor{index:i32,closed:i32}
methods Cursor{
 fn next(self:Self)->i32|IteratorEnd{self.index+=1;if self.index<=1{7}else{IteratorEnd{}}}
 fn close(self:Self)->void{self.closed+=1;raise failure}
}
cursor:=Cursor{index:0,closed:0}
`

func TestIteratorCleanupErrorsPropagateInBothModes(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       int64
	}{
		{"completion", `result:=(do{for value in cursor{void};99})rescue{case e:Issue=>e.code};result+cursor.closed*100`, 117},
		{"break", `result:=(do{for value in cursor{break};99})rescue{case e:Issue=>e.code};result+cursor.closed*100`, 117},
		{"body_failure", `result:=(do{for value in cursor{raise Issue{code:99}};99})rescue{case e:Issue=>e.code};result+cursor.closed*100`, 117},
		{"return", `fn read(c:Cursor)->i32{for value in c{return value};99};result:=read(cursor)rescue{case e:Issue=>e.code};result+cursor.closed*100`, 117},
		{"nested", `outer:=Cursor{index:0,closed:0};result:=(do{for x in outer{for y in cursor{break};break};99})rescue{case e:Issue=>e.code};result+outer.closed*100+cursor.closed*1000`, 1117},
		{"identity", `do{for value in cursor{break}}rescue{case e:Issue=>{e.code+=100}};failure.code+cursor.closed*1000`, 1117},
	} {
		for _, mode := range []string{"treewalker", "bytecode"} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				i := New()
				if mode == "bytecode" {
					i = NewBytecode()
				}
				got := mustEvalModule(t, i, mustParseModuleSource(t, iteratorCleanupPrelude+tc.body))
				n, ok := got.(runtime.IntegerValue)
				if !ok || n.BigInt().Int64() != tc.want {
					t.Fatalf("cleanup contract: %#v, want %d", got, tc.want)
				}
			})
		}
	}
}

func TestGeneratorCompletionUsesVoidAndReportsCleanupError(t *testing.T) {
	source := `struct Issue{code:i32}
 impl Error for Issue{fn message(self:Self)->String{"cleanup"};fn cause(self:Self)->?Error{nil}}
 checks:=0
 fn close_ok(it:Iterator i32)->!void{it.close()!;checks+=1;void}
 it:=Iterator i32{gen=>gen.yield(7)!;checks+=10}
 first:=it.next();it.next()
 close_ok(it)or{raise "wrong"}
 bad:=Iterator i32{gen=>do{gen.yield(3)}ensure{raise Issue{code:17}}}
 bad.next()
 do{bad.close();checks+=1000}rescue{case e:Issue=>{checks+=e.code}}
 checks`
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			i := New()
			if mode == "bytecode" {
				i = NewBytecode()
			}
			got := mustEvalModule(t, i, mustParseModuleSource(t, source))
			n, ok := got.(runtime.IntegerValue)
			if !ok || n.BigInt().Int64() != 28 {
				t.Fatalf("lost void completion or cleanup Error: %#v", got)
			}
		})
	}
}

func TestAwaitIterableCleanupFailurePreservesError(t *testing.T) {
	for _, mode := range []string{"treewalker", "bytecode"} {
		t.Run(mode, func(t *testing.T) {
			i := New()
			if mode == "bytecode" {
				i = NewBytecode()
			}
			sentinel := errors.New("await iterator close")
			closes := 0
			iter := runtime.NewIteratorValueFromHostDriver(runtime.IteratorHostDriver{
				Next:        func() (runtime.Value, bool, error) { return runtime.IteratorEnd, true, nil },
				FinalizeErr: func() error { closes++; return sentinel },
			}, false)
			arms, err := i.collectAwaitArms(iter, i.GlobalEnvironment())
			if err != sentinel || arms != nil || closes != 1 {
				t.Fatalf("lost await cleanup failure: %v %v %d", arms, err, closes)
			}
		})
	}
}
