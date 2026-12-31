package graal

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// keptByCompile are the variables that resetCompileState leaves as they are,
// and why it may.
var keptByCompile = map[string]string{
	"evidenceReads": "a counter that only grows", "implementationGeneration": "a counter that only grows",
	"guardedGeneration": "says when the emptied guardedImplementationPasses was current",
	"scopeKey":          "belongs to the scope that it names",
	"classKeys":         "computed from the class name alone",
	"closedJar":         "reset by closeProgram",
	"lambdaInfos":       "reset when bodies are emitted", "lambdaClasses": "reset when bodies are emitted", "lambdaSerial": "reset when bodies are emitted",
}

// A compilation in a process that has compiled something else starts without
// anything of that: whether a union has an interface through its members was
// once remembered by the names of the types.
func TestCompileStartsWithoutTheLastOne(t *testing.T) {
	forgetCompilation()
	defer forgetCompilation()
	source := `interface Shown for T { fn shown(self: Self) -> String }
struct Dog {}
struct Cat { lives: i32 }
union Pet = Dog | Cat
impl Shown for Dog { fn shown(self: Self) -> String { "dog" } }
impl Shown for Cat { fn shown(self: Self) -> String { "cat" } }
fn show<T: Shown>(value: T) -> String { value.shown() }
fn main() -> void {
  pet: Pet := Cat { lives: 9 }
  print(show(pet))
  numbers := [1, 2]
  print({ i: i32 => i + numbers[0]!! }(2))
}
`
	path := filepath.Join(t.TempDir(), "main.able")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"-quiet", "-o", path + ".jar", path}); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if len(followedUnions) == 0 {
		t.Fatal("the program does not follow the members of a union")
	}
	resetCompileState()
	text, err := os.ReadFile("compiler_state.go")
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(text), "compilerState = []any{")
	list, _, _ = strings.Cut(list, "toolchainState = []any{&")
	names := regexp.MustCompile(`&(\w+)`).FindAllStringSubmatch(list, -1)
	if len(names) != len(compilerState) {
		t.Fatalf("%d names for %d variables", len(names), len(compilerState))
	}
	for i, variable := range compilerState {
		value := reflect.ValueOf(variable).Elem()
		if value.Kind() == reflect.Map && value.Len() == 0 || reflect.DeepEqual(value.Interface(), startValues[variable].Interface()) {
			continue
		}
		if name := names[i][1]; keptByCompile[name] == "" {
			t.Errorf("%s keeps what a compilation put there; reset it in resetCompileState or say why not", name)
		}
	}
}
