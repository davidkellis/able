package graal

import "testing"

func TestOpenIndexAssignmentValuesAndExceptions(t *testing.T) {
	for _, test := range []struct{ name, producer, body, want string }{
		{"values", `struct Stop{code:i64};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
problem:=Stop{code:41_i64};fn issue()->Error{problem};fn bump()->void{problem.code+=1_i64;void}
fn make()->Array (nil|bool|Error|void){[nil]}`, `dynimport index.assign_values.producer.{issue,bump}
values:=make();print((values[0]=false)==false);print((values[0]=nil)==nil)
(values[0]=issue()) or{err=>print(err.message())};bump()
print((values[0] or{err=>err}).code);print(values[0]=void)
print(values[0] match{case _:void=>true,case _=>false})`, "true\ntrue\nstop\n42\nvoid\ntrue\n"},
		{"exceptions", `struct Stop{code:i64};impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
problem:=Stop{code:41_i64};fn fail()->i64{raise problem};fn later()->Future i64{spawn fail()}
fn make()->Array i64{[7_i64]};fn bump()->void{problem.code+=1_i64;void}
fn code(value:Error)->i64{value match{case err:Stop=>err.code,case _=>-1_i64}}`, `dynimport index.assign_exceptions.producer.{fail,later,bump,code}
values:=make()
do{(values[0]=fail()) or{err=>print("wrong handler")}}rescue{case err:Error=>do{print(code(err));bump();print(code(err))}}
do{(values[fail()]=13_i64) or{err=>print("wrong handler")}}rescue{case err:Error=>print(code(err))}
do{(values[0]=later()) or{err=>print("wrong handler")}}rescue{case err:Error=>print(code(err))}
print(values[0])`, "41\n42\n42\n42\n7\n"},
		{"future_order", `import able.kernel.{Channel}
gate:Channel i32:=Channel.new(1)
fn work()->i64{gate.receive();13_i64};fn later()->Future i64{spawn work()}
fn release()->void{gate.send(1);void};fn make()->Array i64{[7_i64]}`, `dynimport index.assign_future_order.producer.{later,release}
values:=make();fn receiver(){print("receiver");release();values}
print(receiver()[0]=later());print(values[0])`, "receiver\n13\n13\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			source := dynamicIndexProgram("assign_"+test.name, test.producer, test.body)
			if got := runJar(t, graalJava(t), compileJar(t, "index_values.able", source)); got != test.want {
				t.Fatalf("indexed values: %q, want %q", got, test.want)
			}
		})
	}
}

func TestOpenIndexAssignmentOperandReturns(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := dynamicIndexProgram("assign_returns", `fn make()->Array i64{[7_i64]}`, `
fn first()->i64{values:=make();values[0]=do{print("rhs");return 17_i64};99_i64}
fn second()->i64{values:=make();values[do{print("key");return 19_i64}]=13_i64;99_i64}
fn third()->i64{do{print("receiver");return 23_i64}[0]=13_i64;99_i64}
print(first());print(second());print(third())`)
	if got := runJar(t, graalJava(t), compileJar(t, "index_returns.able", source)); got != "rhs\n17\nkey\n19\nreceiver\n23\n" {
		t.Fatalf("assignment operand returns: %q", got)
	}
}
