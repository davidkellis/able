package interpreter

import (
	"reflect"
	"testing"
)

func TestSpawnCallPreparationInBothModes(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         []string
	}{
		{"checked_union_literal", `fn keep(n:!u128)->!u128{n}
 fn main(){task:=spawn keep(340282366920938463463374607431768211455);print(task.value()or{e=>raise e})}`, []string{"340282366920938463463374607431768211455"}},
		{"checked_negative_union_literal", `fn keep(n:!i128)->!i128{n}
 fn main(){task:=spawn keep(-170141183460469231731687303715884105728);print(task.value()or{e=>raise e})}`, []string{"-170141183460469231731687303715884105728"}},
		{"explicit_negative_union_literal", `fn keep(n:i128|Error)->i128|Error{n}
 fn main(){task:=spawn keep(-170141183460469231731687303715884105728);print(task.value()or{e=>raise e})}`, []string{"-170141183460469231731687303715884105728"}},
		{"order", `fn main(){
 trace:="";pick:=fn()->fn(i64,i64)->i64 {trace=trace+"callee";return fn(x:i64,y:i64)->i64{x+y}}
 first:=fn()->i64 {trace=trace+" first";return 5_i64}
 second:=fn()->i64 {trace=trace+" second";return 7_i64}
 task:=spawn pick()(first(),second());print(trace);print(task.value()!)
 }`, []string{"callee first second", "12"}},
		{"callee_snapshot", `struct Holder {work:fn(i64)->i64}
 fn main(){holder:=Holder{work:fn(n:i64)->i64{n+5_i64}}
 argument:=fn()->i64{holder.work=fn(n:i64)->i64{n+100_i64};return 7_i64}
 task:=spawn holder.work(argument());print(task.value()!);print(holder.work(7_i64))
 }`, []string{"12", "107"}},
		{"argument_snapshot", `fn keep(n:i64)->i64{n}
 fn main(){n:=7_i64;task:=spawn keep(n);n=90_i64;print(task.value()!);print(n)}`, []string{"7", "90"}},
		{"argument_failure", `fn take(x:i64,y:i64)->i64{x+y}
 fn main(){later:=0_i64;bad:=fn()->i64{raise("argument");return 0_i64}
 second:=fn()->i64{later+=1_i64;return 7_i64}
 print(do {task:=spawn take(bad(),second());"wrong"} rescue {case _=>"caller"})
 print(later);print(future_pending_tasks())}`, []string{"caller", "0", "0"}},
		{"callee_failure", `fn main(){arguments:=0_i64
 bad:=fn()->fn(i64)->i64{raise("callee");return fn(n:i64)->i64{n}}
 argument:=fn()->i64{arguments+=1_i64;return 7_i64}
 print(do {task:=spawn bad()(argument());"wrong"} rescue {case _=>"caller"})
 print(arguments);print(future_pending_tasks())}`, []string{"caller", "0", "0"}},
		{"block_defers_arguments", `import able.kernel.{Channel}
 fn main(){gate:Channel bool:=Channel.new(1);calls:=0_i64
 read:=fn()->i64{calls+=1_i64;return 7_i64};work:=fn(n:i64)->i64{n+5_i64}
 task:=spawn do {gate.receive()!;work(read())}
 print(calls);gate.send(true);print(task.value()!);print(calls)}`, []string{"0", "12", "1"}},
		{"future_conversion_failure", `struct Problem {code:i32}
 impl Error for Problem{fn message(self:Self)->String{"original"};fn cause(self:Self)->?Error{nil}}
 fn bad()->i64{raise(Problem{code:77});0_i64}
 fn take(n:i64)->i64{n+1_i64}
 fn main(){failed:Future i64:=spawn bad()
 print(do {task:=spawn take(failed);0} rescue {case problem:Problem=>problem.code,case _=>-1})
 print(future_pending_tasks())}`, []string{"77", "0"}},
		{"generic_future_conversion", `fn take<T>(n:T)->T{n}
 fn main(){source:Future i64:=spawn do {future_yield();7_i64}
 task:=spawn take<i64>(source);print(task.value()!);print(source.value()!)}`, []string{"7", "7"}},
		{"owner_future_conversion_failure", `struct Box T {value:T}
 methods Box T {fn take(self:Self,n:T)->T{n}}
 fn bad()->i64{raise("argument");0_i64}
 fn main(){box:=Box{value:0_i64};failed:Future i64:=spawn bad()
 print(do {task:=spawn box.take(failed);"wrong"} rescue {case _=>"caller"})
 future_flush();print(future_pending_tasks())}`, []string{"caller", "0"}},
		{"future_handle_parameter", `fn observe(task:Future i64)->i64{task.value()!}
 fn main(){source:Future i64:=spawn do {future_yield();7_i64}
 task:=spawn observe(source);print(task.value()!);print(source.value()!)}`, []string{"7", "7"}},
		{"yielding_arguments", `fn sum(x:i64,y:i64)->i64{x+y}
 fn main(){calls:=0_i64
 argument:=fn(n:i64)->i64{calls+=1_i64;future_yield();return n}
 outer:=spawn do {task:=spawn sum(argument(5_i64),argument(7_i64));task.value()!}
 print(outer.value()!);print(calls)}`, []string{"12", "2"}},
		{"native_bound_partial", `fn main(){values:Array i64:=[]
 task:=spawn values.push();append:=task.value()!;append(7_i64);print(values[0]!)}`, []string{"7"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
				t.Run(string(mode), func(t *testing.T) {
					got, err := runStdlibExecSource(t, tc.source, mode)
					if err != nil || !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("got %q, %v; want %q", got, err, tc.want)
					}
				})
			}
		})
	}
}
