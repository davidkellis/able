package graal

import (
	"testing"
)

func TestResidualUnionBindingsPreserveAllRemainingValues(t *testing.T) {
	source := `struct Stop
 struct Issue{details:String}
 impl Error for Issue{fn message(self:Self)->String{self.details};fn cause(self:Self)->?Error{nil}}
 type Element=nil|void|bool|Issue
 fn keep(value:Element|Stop)->Element {value match {case Stop=>{raise Issue{details:"stop"}},case rest=>rest}}
 fn main()->void{e:=Issue{details:"element"};for x in [nil,void,false,true,e]{print(keep(x))};r:=keep(e);r match{case issue:Issue=>{issue.details="same"},case _=>{}};print(e.details)}
 `
	runScopedSource(t, source, "nil\nvoid\nfalse\ntrue\nelement\nsame\n", false)
}
func TestResidualUnionGuardsAndLiteralsRemainRefutable(t *testing.T) {
	for _, source := range []string{
		`struct Stop;fn use(value:bool|i64)->void{};fn fail(value:bool|i64|Stop)->void {value match{case Stop if false=>{},case rest=>use(rest)}};fn main()->void{}`,
		`fn use(value:bool)->void{};fn fail(value:bool|i64)->void {value match{case 0_i64=>{},case rest=>use(rest)}};fn main()->void{}`,
	} {
		if _, err := compileSource("residual_rejection.able", []byte(source)); err == nil {
			t.Fatal("refutable clause incorrectly removed a complete alternative")
		}
	}
}
