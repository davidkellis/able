package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/parser"
	"able/interpreter-go/pkg/runtime"
)

func TestOrHandlesReturnedValuesOnly(t *testing.T) {
	const prefix = `struct Problem {code:i32}
impl Error for Problem {fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
problem:=Problem{code:7}
seen:=0
fn fail()->?i32 {raise problem}
fn returned()->!i32 {problem}
`
	for _, test := range []struct {
		name, source string
		want         int64
	}{
		{"raise", `result:=do{fail() or {seen=seen+1;9};1}rescue{case got:Problem=>got.code};result*10+seen`, 70},
		{"returned_error", `result:=returned() or {err=>seen=seen+1;err match {case got:Problem=>got.code,case _=>0}};result*10+seen`, 71},
		{"returned_nil", `result:=nil or {seen=seen+1;3};result*10+seen`, 31},
		{"success", `fn maybe()->?i32{7};result:=maybe() or {seen=seen+1;9};result*10+seen`, 70},
		{"handler_raise", `result:=do{nil or {seen=seen+1;raise problem};0}rescue{case got:Problem=>got.code};result*10+seen`, 71},
		{"ensure", `result:=do{(fail() ensure {seen=seen+10}) or {seen=seen+1;9};0}rescue{case got:Problem=>got.code};result*100+seen`, 710},
		{"rescued_value", `caught:=do{fail()}rescue{case got:Problem=>got};result:=caught or {err=>seen=seen+1;err match {case got:Problem=>got.code,case _=>0}};result*10+seen`, 71},
		{"return", `fn choose()->i32{do{return 7} or {seen=seen+1;9};99};choose()*10+seen`, 70},
		{"break", `loop{do{break} or {seen=seen+1;9};seen=seen+100};seen`, 0},
		{"continue", `for n in [1,2,3]{do{continue} or {seen=seen+1;9};seen=seen+100};seen`, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			moduleParser, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer moduleParser.Close()
			module, err := moduleParser.ParseModule([]byte(prefix + test.source))
			if err != nil {
				t.Fatal(err)
			}
			for mode, interp := range map[string]*Interpreter{"treewalker": New(), "bytecode": NewBytecode()} {
				value, _, err := interp.EvaluateModule(module)
				if err != nil {
					t.Fatalf("%s: %v", mode, err)
				}
				integer, ok := value.(runtime.IntegerValue)
				if !ok || integer.BigInt().Int64() != test.want {
					t.Fatalf("%s returned %#v, want %d", mode, value, test.want)
				}
			}
		})
	}
}
