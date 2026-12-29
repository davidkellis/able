package graal

import "testing"

// A sum of small values needs no check; anything else still has one.
func TestSmallSumsAreExactAndLargeOnesStillChecked(t *testing.T) {
	source := `import able.kernel.{Array}
fn caught(action:()->i64)->String {do {action();"no error"} rescue {case _:Error=>"overflow"}}
fn last(xs:Array i64)->i64 {n:=xs.len();n-1}
fn spread(xs:Array i64,base:i32)->i64 {(xs.len() as i64)+base-xs.capacity()+9223372036854775807-9223372036854775807}
fn reassigned(xs:Array i64)->i64 {n:=xs.len();while n<9223372036854775806 {n=9223372036854775806};n+1+1}
fn shadowed(xs:Array i64,big:i64)->i64 {n:=xs.len();do {n:=big;n+n}}
fn main() {
 xs:=[5_i64,6_i64,7_i64]
 print(last(xs));print(last([]))
 print(caught(fn()->i64 {spread(xs,4)}))
 print(caught(fn()->i64 {reassigned(xs)}))
 print(caught(fn()->i64 {shadowed(xs,9223372036854775807)}))
}`
	runScopedSource(t, source, "2\n-1\noverflow\noverflow\noverflow\n", false)
}
