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

// `loop { if i >= n { break } ... }` steps without a check, like `while i < n`,
// but only where the exit test bounds the step.
func TestLoopExitTestBoundsStep(t *testing.T) {
	source := `fn caught(action:()->i64)->String {do {action();"no error"} rescue {case _:Error=>"overflow"}}
fn up(from:i64,to:i64)->i64 {i:=from;n:=0_i64;loop {if i>=to {break};n+=i%7_i64;i=i+1};i}
fn down(from:i64,to:i64)->i64 {i:=from;loop {if i<=to {return i};i=i-1};i}
fn inclusive(from:i64,to:i64)->i64 {i:=from;loop {if i>to {break};i=i+1};i}
fn twice(from:i64,to:i64)->i64 {i:=from;loop {if i>=to {break};i=i+1;i=i+1};i}
fn main() {
 top:=9223372036854775807_i64
 print(up(top-3,top));print(down(3-top,-top))
 print(caught(fn()->i64 {inclusive(top-3,top)}))
 print(caught(fn()->i64 {twice(top-1,top)}))
}`
	runScopedSource(t, source, "9223372036854775807\n-9223372036854775807\noverflow\noverflow\n", false)
}
