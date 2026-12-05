package interpreter

import (
	"reflect"
	"testing"
)

func TestUsingSelectsMethodGenericBounds(t *testing.T) {
	source := `package demo
interface Rank { fn rank(self: Self) -> i32; }
struct Item { value: i32 }
ByValue = impl Rank for Item {
  fn rank(self: Self) -> i32 { self.value }
}
struct Picker { bias: i32 }
methods Picker {
  fn judge<T: Rank>(self: Self, value: T) -> i32 { value.rank() + self.bias }
  fn plain<T: Rank>(value: T) -> i32 { value.rank() }
}
fn main() -> void {
  item := Item { value: 7 }
  picker := Picker { bias: 2 }
  print(picker.judge(item) using ByValue)
  print(Picker.plain(item) using ByValue)
  absent: ?Picker := nil
  print((absent?.judge(item) using ByValue) == nil)
}
`
	want := []string{"9", "7", "true"}
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSource(t, source, mode)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("selected method dispatch: got %q, want %q", got, want)
			}
		})
	}
}
