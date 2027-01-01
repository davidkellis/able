package graal

import "testing"

func TestNativeReadOutcomeTruthUsesPayload(t *testing.T) {
	source := `fn bool_truth(value:!bool)->i64 {if value {1} else {0}}
fn optional_truth(value:?bool)->i64 {if value {1} else {0}}
fn nested_truth(value:!(?bool))->i64 {if value {1} else {0}}
fn main(){
 values:Array bool:=[false,true]
 print(if values[0] {1} else {0});print(if values[1] {1} else {0});print(if values[99] {1} else {0})
 print(if (values[0]=false) {1} else {0});print(if (values[0]=true) {1} else {0});print(if (values[99]=true) {1} else {0})
 print(bool_truth(false));print(bool_truth(true));print(optional_truth(false));print(optional_truth(true));print(optional_truth(nil))
 print(nested_truth(false));print(nested_truth(true));print(nested_truth(nil))
 options:Array ?bool:=[false,true,nil]
 print(if options[0] {1} else {0});print(if options[1] {1} else {0});print(if options[2] {1} else {0});print(if options[99] {1} else {0})
 print(50_i64 + (if values[0] {1_i64} else {0_i64}))
}`
	want := "0\n1\n1\n0\n1\n1\n0\n1\n0\n1\n0\n0\n1\n0\n0\n1\n0\n1\n51\n"
	if got := runJar(t, graalJava(t), compileJar(t, "outcome_truth.able", source)); got != want {
		t.Fatalf("truth %q, want %q", got, want)
	}
}
