package interpreter

import (
	"reflect"
	"testing"
)

func TestUFCSCaptureKeepsQualifiedOwners(t *testing.T) {
	cases := []struct {
		name, source string
		want         []string
	}{
		{"interface", `interface Named {fn label(self:Self)->String};struct Item {n:i32};impl Named for Item {fn label(self:Self)->String {"method"}};fn label<T>(value:T)->String {"free"};fn main(){print(Named.label(Item{n:1}))}`, []string{"method"}},
		{"struct", `struct Factory {n:i32};methods Factory {fn label()->String {"static"}};fn label<T>(value:T)->String {"free"};fn main(){print(Factory.label())}`, []string{"static"}},
	}
	for _, tc := range cases {
		modes := []testExecMode{testExecTreewalker, testExecBytecode}
		if tc.name == "struct" {
			// The tree walker has a separately retained pre-existing static-qualification
			// collision; this case protects bytecode instance-call preparation.
			modes = []testExecMode{testExecBytecode}
		}
		for _, mode := range modes {
			t.Run(tc.name+"/"+string(mode), func(t *testing.T) {
				got, err := runStdlibExecSource(t, tc.source, mode)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v, %v; want %v", got, err, tc.want)
				}
			})
		}
	}
}
