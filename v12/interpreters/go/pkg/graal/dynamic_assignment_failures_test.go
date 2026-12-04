package graal

import "testing"

func TestDynamicFieldAssignmentFailuresSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_dynamic_field_assignment_failures/main.able", "handled\n7\nrhs\nreceiver\nraised\n7\n13\n13\n")
}

func TestDynamicFieldAssignmentFailureChannels(t *testing.T) {
	for _, test := range []struct{ name, producer, body, want string }{
		{"mismatch", `struct Box{value:i64};item:=Box{value:7_i64};fn make()->Box{item}`, `
 item:=make();alias:=item
 do{item.value="wrong"} rescue{case err:Error=>print(err.message())}
 print(alias.value)
 do{item.value=false} rescue{case _:MatchError=>print("caught")}
 print(item.value=13_i32);print(alias.value)`, "Typed pattern mismatch in assignment: expected i64, got String\n7\ncaught\n13\n13\n"},
		{"raised", `import able.kernel.{Channel}
 gate:Channel i32:=Channel.new(1)
 struct Fault{code:i64}
 impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 struct Box{value:i64};item:=Box{value:7_i64};failure:=Fault{code:17_i64}
 fn make()->Box{print("receiver");gate.send(1);item}
 fn rhs()->i64{print("rhs");raise failure}
 fn receiver()->Box{print("raised receiver");raise failure}
 fn worker()->i64{gate.receive();rhs()}
 fn task()->Future i64{spawn worker()}
 fn update(error:Error)->void{error match{case fault:Fault=>{fault.code=19_i64},case _=>{}}}
 fn inspect()->i64{failure.code}`, `
 dynimport index.assign_raised.producer.{rhs,receiver,task,inspect,update}
 do{(make().value=rhs()) or{err=>print("bad or")}}rescue{case err:Error=>{update(err);print(err.message())}}
 do{(receiver().value=1_i64) or{err=>print("bad or")}}rescue{case err:Error=>print(err.message())}
 do{(make().value=task()) or{err=>print("bad or")}}rescue{case err:Error=>print(err.message())}
 print(inspect());print(make().value)`, "rhs\nfault\nraised receiver\nfault\nreceiver\nrhs\nfault\n19\nreceiver\n7\n"},
		{"call_boundary", `struct Box{value:i64};item:=Box{value:7_i64}
 fn make()->Box{item};fn number(value:i64)->i64{value};fn bad()->String{"wrong"}`, `
 dynimport index.assign_call_boundary.producer.{number,bad}
 item:=make()
 do{(item.value=number(bad())) or{err=>print("bad or")}}rescue{case _:Error=>print("argument raised")}
 do{item.value=bad()} rescue{case _:MatchError=>print(true)}
 print(item.value)`, "argument raised\ntrue\n7\n"},
		{"generic_positional", `struct Box T{value:T};struct Pair{i64,String}
 item:=Box{value:7_i64};pair:=Pair{3_i64,"old"}
 fn make()->Box i64{item};fn other()->Pair{pair}`, `
 dynimport index.assign_generic_positional.producer.{other}
 item:=make();pair:=other()
 do{item.value="wrong"} rescue{case _:MatchError=>print(true)}
 do{pair.0=false} rescue{case _:MatchError=>print(true)}
 do{pair.1=3_i64} rescue{case _:MatchError=>print(true)}
 print(item.value);print(pair.0);print(pair.1)`, "true\ntrue\ntrue\n7\n3\nold\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("assign_"+test.name, test.producer, test.body)
			if got := runJar(t, graalJava(t), compileJar(t, "assignment_failure_"+test.name+".able", source)); got != test.want {
				t.Fatalf("assignment failure: %q, want %q", got, test.want)
			}
		})
	}
}
