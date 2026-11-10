package interpreter

import (
	"os"
	"reflect"
	"testing"
)

func TestCompletionVoidAcrossGoRuntimes(t *testing.T) {
	source, readErr := os.ReadFile("../../../../fixtures/exec/11_05_completion_void/main.able")
	if readErr != nil {
		t.Fatal(readErr)
	}
	want := []string{"defined", "true", "true", "updated", "true", "true", "false", "99", "true", "true", "9", "9", "true", "false", "true", "99", "true", "true", "true", "returned failure ignored"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, string(source), mode)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, want %v; error %v", got, want, err)
			}
		})
	}
}

func TestCompletionVoidFutureAndReturnedFailureBoundaries(t *testing.T) {
	const source = `package completion_future
import able.collections.array
import able.core.errors.{IndexError}
fn done()->!void{void}
fn raised()->!void{raise "raised"}
fn main()->void{
 f:=spawn done()
 handle:Future (!void):=f
 print((handle.value() or{e=>raise e})==void)
 n:=spawn do{nil}
 saved:Future nil:=n
 print(saved.value() match{case nil=>true,case _=>false})
 print(do{raised() or{print("wrong");void};false}rescue{case _:Error=>true})
 print(false!);print(void! ==void)
 a:=[7]
 good:=spawn a.set(0,9)
 good.value() or{e=>raise e}
 print(good.value()==void)
 bad:=spawn a.set(99,7)
 bad.value() or{e=>print(e match{case i:IndexError=>i.index,case _=>0})}
 print(bad.status() match{case Resolved{}=>true,case _=>false})
}`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, source, mode)
			want := []string{"true", "true", "true", "false", "true", "true", "99", "true"}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %v, want %v; error %v", got, want, err)
			}
		})
	}
}
