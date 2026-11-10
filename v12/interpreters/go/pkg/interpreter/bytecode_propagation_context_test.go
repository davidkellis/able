package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"testing"
)

func TestBytecodePropagationKeepsCallableContextInSubprograms(t *testing.T) {
	for _, body := range []string{
		`do {failure()!} rescue {case _=>19}; 27`,
		`true match {case true=>failure()!,case _=>19}; 27`,
		`do {failure()!} ensure {1}; 27`,
		`nil or {failure()!}; 27`,
		`breakpoint 'exit {failure()!}; 27`,
		`true match {case value if failure()! > 0=>19,case _=>21}; 27`,
	} {
		t.Run(body, func(t *testing.T) {
			module := mustParseModuleSource(t, `struct Problem {message:String}
impl Error for Problem {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
fn failure()->!i32 {Problem {message:"original"}}
fn outer()->!i32 {`+body+`}
outer() or {error=>error.message()}`)
			want := mustEvalModule(t, New(), module)
			got := runBytecodeModule(t, module)
			if !valuesEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
			if s, ok := got.(runtime.StringValue); !ok || s.Val != "original" {
				t.Fatalf("lost propagated Error: %#v", got)
			}
		})
	}
}

func TestBytecodePropagationContextDoesNotMutateCachedPrograms(t *testing.T) {
	interp := NewBytecode()
	env := interp.GlobalEnvironment()
	vm := interp.acquireBytecodeVM(env)
	defer interp.releaseBytecodeVM(vm)
	vm.expressionReturnType = ast.Result(ast.Ty("i32"))
	expression := &bytecodeProgram{}
	if vm.propagationReturnType(expression) != vm.expressionReturnType {
		t.Fatal("expression lost enclosing return type")
	}
	callable := &bytecodeProgram{returnTypeMetadataCached: true}
	if vm.propagationReturnType(callable) != nil {
		t.Fatal("unannotated nested callable inherited enclosing return type")
	}
	if expression.returnType != nil || expression.returnTypeMetadataCached {
		t.Fatal("shared expression metadata was changed")
	}
	vm.resetForRun(interp, env)
	if vm.expressionReturnType != nil {
		t.Fatal("pooled VM retained propagation context")
	}
}
