package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func outcomeDefinition(source string) string {
	quoted, _ := json.Marshal(source)
	return `pkg:=dyn.def_package("outcome.consumer")!;pkg.def(` + string(quoted) + `)!;`
}

func TestDynamicOutcomePropagationUsesActualVariants(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Failure{message:String}
impl Error for Failure{fn message(self:Self)->String{self.message};fn cause(self:Self)->?Error{nil}}
fn result(n:i64)->!i64{if n < 0_i64{Failure{message:"result-error"}}else{n}}
fn option(n:i64)->?i64{if n < 0_i64{nil}else{n}}
fn mixed(n:i64)->!(?i64){if n < 0_i64{Failure{message:"mixed-error"}}elsif n == 0_i64{nil}else{n}}
fn forward(n:i64)->!i64{print("before");value:=result(n)!;print("after");value+1_i64}
fn optional(n:i64)->?i64{value:=option(n)!;value+2_i64}
fn composite(n:i64)->!(?i64){value:=mixed(n)!;value+3_i64}
fn raised()->!i64{raise Failure{message:"raised-error"}}
fn raised_forward()->!i64{raised()!}
`
	source := `fn show(value:!i64){print(value match{case n:i64=>n,case err:Error=>err.message()})}
fn show_mixed(value:!(?i64)){print(value match{case nil=>"nil",case n:i64=>n,case err:Error=>err.message()})}
fn external(n:i64)->!i64{dynimport outcome.consumer.{result};100_i64+result(n)!}
fn external_option(n:i64)->?i64{dynimport outcome.consumer.{option};100_i64+option(n)!}
fn main(){` + outcomeDefinition(producer) + `
 dynimport outcome.consumer.{forward,optional,composite,raised_forward}
 show(forward(7_i64));show(forward(-1_i64))
 print(optional(7_i64));print(optional(-1_i64))
 show_mixed(composite(7_i64));show_mixed(composite(0_i64));show_mixed(composite(-1_i64))
 show(external(7_i64));show(external(-1_i64))
 print(external_option(7_i64));print(external_option(-1_i64))
 print(do{raised_forward() or {99_i64};"returned"}rescue{case _:Error=>"raised"})
 pkg.def("fn result(n:i64)->?i64{nil}")!
 print(do{external(7_i64);false}rescue{case _:Error=>true})
 pkg.def("fn option(n:i64)->!i64{Failure{message:\"wrong-variant\"}}")!
 print(do{external_option(7_i64);false}rescue{case _:Error=>true})
}`
	want := "before\nafter\n8\nbefore\nresult-error\n9\nnil\n10\nnil\nmixed-error\n107\nresult-error\n107\nnil\nraised\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_outcome_propagation.able", source)); got != want {
		t.Fatalf("dynamic propagation: %q, want %q", got, want)
	}
}

func TestStaticOutcomePropagationRequiresCompatibleReturn(t *testing.T) {
	for _, types := range [][2]string{{"!i64", "i64"}, {"?i64", "i64"}, {"!(?i64)", "!i64"}, {"!(?i64)", "?i64"}} {
		t.Run(types[0]+"_to_"+types[1], func(t *testing.T) {
			source := fmt.Sprintf("fn forward(value:%s)->%s{value!};fn main(){print(forward(7_i64))}", types[0], types[1])
			_, err := compileSource("static_outcome_contract.able", []byte(source))
			if err == nil || !strings.Contains(err.Error(), "must accept propagated") {
				t.Fatalf("static propagation contract: %v", err)
			}
		})
	}
}

func TestDynamicOutcomePropagationRetainsRedefinition(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `struct Failure{message:String}
impl Error for Failure{fn message(self:Self)->String{self.message};fn cause(self:Self)->?Error{nil}}
fn value()->!i64{7_i64}
fn forward()->!i64{value()!+1_i64}
fn inspect()->!String{value()! match{case n:i64=>"integer",case text:String=>text,case _=>"other"}}
`
	source := `fn show(value:!i64){print(value match{case n:i64=>n,case err:Error=>err.message()})}
fn text(value:!String){print(value match{case text:String=>text,case err:Error=>err.message()})}
fn main(){` + outcomeDefinition(producer) + `
 dynimport outcome.consumer.{forward,inspect}
 show(forward());text(inspect())
 pkg.def("fn value()->!i64{Failure{message:\"replaced\"}}")!
 show(forward());text(inspect())
 pkg.def("fn value()->!String{\"new-text\"}")!
 text(inspect());print(do{forward();false}rescue{case _:Error=>true})
 pkg.def("fn value()->!i64{9_i64}")!
 show(forward());text(inspect())
}`
	want := "8\ninteger\nreplaced\nreplaced\nnew-text\ntrue\n10\ninteger\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_outcome_redefinition.able", source)); got != want {
		t.Fatalf("dynamic propagation redefinition: %q, want %q", got, want)
	}
}

func TestDynamicOutcomePropagationKeepsFutureLayers(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `import able.kernel.{Channel}
fn awaited(n:i64)->Future !i64{spawn{value:!i64:=n;value}}
fn wrapped(gate:Channel i64)->!(Future i64){task:=spawn{gate.receive() or{raise "closed"}};task}
`
	source := `import able.kernel.{Channel}
fn read(n:i64)->!i64{dynimport outcome.consumer.{awaited};awaited(n).value()!+1_i64}
fn handle(gate:Channel i64)->!(Future i64){dynimport outcome.consumer.{wrapped};wrapped(gate)!}
fn main(){` + outcomeDefinition(producer) + `
 print(read(7_i64) or {err=>raise err})
 gate:Channel i64:=Channel.new(0)
 task:Future i64:=handle(gate) or {err=>raise err}
 print(task.status() match{case Pending{}=>"pending",case _=>"wrong"})
 gate.send(11_i64)
 print(task.value() or {err=>raise err})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_outcome_futures.able", source)); got != "8\npending\n11\n" {
		t.Fatalf("dynamic propagation future layers: %q", got)
	}
}

func TestDynamicOutcomeMatchUsesActualVariants(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	producer := `import able.kernel.{Channel}
struct Failure{label:String}
impl Error for Failure{fn message(self:Self)->String{self.label};fn cause(self:Self)->?Error{nil}}
gate:Channel i64:=Channel.new(0)
fn value()->!i64{7_i64}
fn pending()->!(Future i64){task:=spawn{gate.receive() or{raise "closed"}};task}
fn release()->void{gate.send(11_i64)}
`
	source := `fn inspect()->String{dynimport outcome.consumer.{value};value() match{
 case nil=>"nil",case _:i64=>"integer",case text:String=>text,case err:Error=>err.message(),case _=>"other"}}
fn state()->String{dynimport outcome.consumer.{pending};pending() match{
 case task:Future i64=>task.status() match{case Pending{}=>"pending",case _=>"wrong"},case _=>"wrong"}}
fn main(){` + outcomeDefinition(producer) + `
 dynimport outcome.consumer.{release}
 print(inspect())
 pkg.def("fn value()->!i64{Failure{label:\"match-error\"}}")!
 print(inspect())
 pkg.def("fn value()->?i64{nil}")!
 print(inspect())
 pkg.def("fn value()->!String{\"new-text\"}")!
 print(inspect())
 pkg.def("fn value()->i64{9_i64}")!
 print(inspect())
 print(state());release()
}`
	want := "integer\nmatch-error\nnil\nnew-text\ninteger\npending\n"
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_outcome_match.able", source)); got != want {
		t.Fatalf("dynamic result match: %q, want %q", got, want)
	}
}
