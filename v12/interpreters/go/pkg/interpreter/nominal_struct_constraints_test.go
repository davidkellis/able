package interpreter

import (
	"reflect"
	"strings"
	"testing"
)

func TestSourceStructBoundsInReferenceModes(t *testing.T) {
	for _, declaration := range []string{"struct Crate T {value:T} where T:Score", "struct Crate T:Score {value:T}"} {
		source := `interface Score for T {fn score(self:Self)->i64}
struct Key {value:i64}
impl Score for Key {fn score(self:Self)->i64 {self.value}}
` + declaration + `
fn make<T:Score>(value:T)->Crate T {Crate {value:value}}
fn main() {crate:=make(Key {value:7_i64});print(crate.value.score())}`
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(string(mode)+"/"+declaration, func(t *testing.T) {
				got, err := runStdlibExecSource(t, source, mode)
				if err != nil || !reflect.DeepEqual(got, []string{"7"}) {
					t.Fatalf("source nominal bound: %v, %v", got, err)
				}
			})
		}
	}
}

func TestSourceStructBoundsRejectMissingRuntimeProof(t *testing.T) {
	t.Setenv(fixtureTypecheckEnv, "off")
	for _, declaration := range []string{"struct Crate T {value:T} where T:Score", "struct Crate T:Score {value:T}"} {
		source := `interface Score for T {fn score(self:Self)->i64}
struct Key {value:i64}
` + declaration + `
fn main() {crate:=Crate {value:Key {value:7_i64}}}`
		for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
			t.Run(string(mode)+"/"+declaration, func(t *testing.T) {
				_, err := runStdlibExecSource(t, source, mode)
				if err == nil || !strings.Contains(err.Error(), "Score") {
					t.Fatalf("missing source nominal proof: %v", err)
				}
			})
		}
	}
}
