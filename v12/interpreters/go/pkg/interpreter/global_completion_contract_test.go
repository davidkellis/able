package interpreter

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestGlobalCompletionValuesAcrossExecutors(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_36_global_completion_contracts", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"print", "true", "or", "0", "bang", "after print", "true", "0", "after flush", "true", "0", "after yield"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		for _, scheduler := range []string{"serial", "goroutine"} {
			t.Run(string(mode)+"/"+scheduler, func(t *testing.T) {
				executor := selectFixtureExecutor(t, scheduler)
				defer closeFixtureExecutor(executor)
				got, err := runStdlibExecSourceWithExecutor(t, string(source), mode, executor)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("got %v, %v; want %v", got, err, want)
				}
			})
		}
	}
}

func TestRawSerialYieldFinalValueIsVoid(t *testing.T) {
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			executor := NewSerialExecutor(nil)
			defer executor.Close()
			interp := newTestInterpreter(t, mode, executor)
			body := ast.Block(ast.Int(17), ast.Call("future_yield"))
			env := runtime.NewEnvironment(interp.GlobalEnvironment())
			task := interp.makeAsyncTask(body, env)
			if mode == testExecBytecode {
				program, err := interp.lowerModuleToBytecode(ast.Mod([]ast.Statement{body}, nil, nil))
				if err != nil {
					t.Fatal(err)
				}
				task = func(ctx context.Context) (runtime.Value, error) {
					return interp.runAsyncBytecodeProgram(payloadFromContext(ctx), program, env)
				}
			}
			handle := executor.RunFuture(task)
			got := interp.futureValue(handle)
			if _, ok := got.(runtime.VoidValue); !ok {
				t.Fatalf("final yield returned %T (%v), want void", got, got)
			}
		})
	}
}
