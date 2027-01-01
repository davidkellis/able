package graal

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const spawnAbruptIssue = `struct Boom{code:i64}
impl Error for Boom{fn message(self:Self)->String{"boom"};fn cause(self:Self)->?Error{nil}}
`

func TestSpawnAbruptRequiredContexts(t *testing.T) {
	tests := []struct{ name, source string }{
		{"local", `fn main()->void{task:Future i64:=spawn do{raise Boom{code:7_i64}};print(task);print(task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
		{"field", `struct Holder{task:Future i64};fn main()->void{holder:=Holder{task:spawn do{raise Boom{code:7_i64}}};print(holder.task);print(holder.task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
		{"return", `fn make()->Future i64{spawn do{raise Boom{code:7_i64}}};fn main()->void{task:Future i64:=make();print(task);print(task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
		{"argument", `fn take(task:Future i64)->void{print(task);print(task.value()match{case _:Error=>"failed",case _=>"wrong"})};fn main()->void{take(spawn do{raise Boom{code:7_i64}})}`},
		{"array", `fn main()->void{tasks:Array(Future i64):=[spawn do{raise Boom{code:7_i64}}];task:Future i64:=tasks[0]or{e=>raise e};print(task);print(task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
		{"alias", `type Task=Future i64;fn main()->void{task:Task:=spawn do{raise Boom{code:7_i64}};print(task);print(task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
		{"generic_field", `struct Holder T{task:Future T};fn main()->void{holder:=Holder<i64>{task:spawn do{raise Boom{code:7_i64}}};print(holder.task);print(holder.task.value()match{case _:Error=>"failed",case _=>"wrong"})}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { runSpawnAbruptSource(t, spawnAbruptIssue+tt.source, "[future]\nfailed\n", false) })
	}
}

func TestSpawnAbruptRequiredPayloads(t *testing.T) {
	for _, typ := range []string{"void", "nil", "bool", "?i64", "!void", "Array i64", "Future i64", "i64->i64"} {
		t.Run(typ, func(t *testing.T) {
			source := spawnAbruptIssue + `struct Holder{task:Future (` + typ + `)};fn main()->void{holder:=Holder{task:spawn do{raise Boom{code:7_i64}}};print(holder.task);print(holder.task.value()match{case _:Error=>"failed",case _=>"wrong"})}`
			runSpawnAbruptSource(t, source, "[future]\nfailed\n", false)
		})
	}
}

func TestSpawnAbruptCapturedFailureIdentity(t *testing.T) {
	source := `import able.kernel.{Channel}
 ` + spawnAbruptIssue + `struct Count{n:i64};struct Holder{task:Future i64}
 fn main()->void{
 gate:Channel i64:=Channel.new(1);counter:=Count{n:0_i64};issue:=Boom{code:17_i64}
 holder:=Holder{task:spawn do{gate.receive();counter.n+=1_i64;raise issue}}
 print("stored");gate.send(1_i64)
 print(holder.task.value()match{case _:Error=>"failed",case _=>"wrong"});print(counter.n)
 print(holder.task.value()match{case _:Error=>"memoized",case _=>"wrong"});print(counter.n)
 do{value:i64:=holder.task.value()!!;print(value)}rescue{case err:Boom=>{print(err.code);err.code=19_i64}}
 print(issue.code)
 }`
	runSpawnAbruptSource(t, source, "stored\nfailed\n1\nmemoized\n1\n17\n19\n", false)
}

func TestSpawnAbruptKeepsKnownPayloadInvariance(t *testing.T) {
	for _, tt := range []struct{ name, payload, prefix, expr string }{
		{"void", "void", "", "spawn do{void}"},
		{"i32", "i32", "", "spawn do{7_i32}"},
		{"existing", "void", "source:=spawn do{void};", "source"},
		{"mixed", "void", "fails:=[1_i64].len()>3;", "spawn do{if fails{raise Boom{code:7_i64}}else{void}}"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			source := spawnAbruptIssue + `fn main()->void{` + tt.prefix + `print(do{task:Future i64:=` + tt.expr + `;"wrong"}rescue{case e:Error=>e.message()})}`
			runScopedSource(t, source, "Typed pattern mismatch in assignment: expected Future i64, got Future "+tt.payload+"\n", false)
		})
	}
}

func TestSpawnAbruptUncontextualizedHandle(t *testing.T) {
	source := spawnAbruptIssue + `fn main()->void{task:=spawn do{raise Boom{code:7_i64}};copy:Future void:=task;print(copy);print(copy.value()match{case _:Error=>"failed",case _=>"wrong"})}`
	runSpawnAbruptSource(t, source, "[future]\nfailed\n", false)
}

func TestSpawnAbruptRuntimeCompilationAndRedefinition(t *testing.T) {
	source := `fn main()->void{p:=dyn.def_package("spawn.abrupt.context")or{e=>raise e};p.def("fn make()->Future i64{spawn do{raise \"issue\"}}")or{e=>raise e};dynimport spawn.abrupt.context.{make};first:Future i64:=make();print(first);print(first.value()match{case _:Error=>"failed",case _=>"wrong"});p.def("fn make()->Future i64{spawn do{23_i64}}")or{e=>raise e};second:Future i64:=make();print(second.value()or{e=>raise e});print(first.value()match{case _:Error=>"memoized",case _=>"wrong"})}`
	runSpawnAbruptSource(t, source, "[future]\nfailed\n23\nmemoized\n", true)
}

// Check an independent AST before lowering; the compiler source must not be rewritten.
func runSpawnAbruptSource(t *testing.T, source, want string, retained bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	var diagnostics bytes.Buffer
	if err := checkCompilerSource(path, path, "strict", &diagnostics); err != nil {
		t.Fatalf("strict checking: %v\n%s", err, diagnostics.String())
	}
	runScopedSource(t, source, want, retained)
}
