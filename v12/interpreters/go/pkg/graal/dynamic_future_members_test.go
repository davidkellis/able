package graal

import "testing"

func TestOpenFutureHandleMethodsSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/12_04_open_future_handle_methods/main.able", "created\ntrue\n7\ntrue\n")
}

func TestOpenFutureMethodsSurviveProducerReplacement(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	program := dynamicIndexProgram("future_replacement", `gate:=__able_channel_new(2)
 fn make()->Future i64{spawn{__able_channel_receive(gate);7_i64}}
 fn release()->void{__able_channel_send(gate,1_i32)}`, `
 dynimport index.future_replacement.producer.{release}
 fn status<T>(value:T)->String{"wrong UFCS"}
 fn inspect(callback:()->FutureStatus)->bool{callback() match{case Pending=>true,case _=>false}}
 first:=make();old_status:=first.status;old_value:=first.value
 print(inspect(old_status));print(first.status() match{case Pending=>true,case _=>false})
 p:=dyn.package("index.future_replacement.producer") or{err=>raise err}
 p.def("fn make()->Future String{spawn{__able_channel_receive(gate);\"new\"}}") or{err=>raise err}
 second:=make();print(second.status() match{case Pending=>true,case _=>false});print(inspect(old_status))
 release();release();print(old_value() or{err=>raise err});print(second.value() or{err=>raise err})
 print(first.status() match{case Resolved=>true,case _=>false})`)
	if got := runJar(t, graalJava(t), compileJar(t, "open_future_replacement.able", program)); got != "true\ntrue\ntrue\ntrue\n7\nnew\ntrue\n" {
		t.Fatalf("open Future replacement: %q", got)
	}
}

func TestOpenFutureVoidAndNilMethods(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	program := dynamicIndexProgram("future_unit", `gate:=__able_channel_new(1)
 fn work()->void{__able_channel_receive(gate);void}
 fn make()->Future void{spawn work()}
 fn absent()->Future nil{spawn{nil}}
 fn release()->void{__able_channel_send(gate,1_i32)}`, `
 dynimport index.future_unit.producer.{release,absent}
 task:=make();saved:=task?.status
 print(saved() match{case Pending=>true,case _=>false})
 release();print((task?.value() or{err=>raise err})==void)
 print(task.cancel()==void);print(task.status() match{case Resolved=>true,case _=>false})
 missing:=absent();print(missing.value()==nil);print(missing.status() match{case Resolved=>true,case _=>false})`)
	if got := runJar(t, graalJava(t), compileJar(t, "open_future_unit.able", program)); got != "true\ntrue\ntrue\ntrue\ntrue\ntrue\n" {
		t.Fatalf("open Future void/nil: %q", got)
	}
}

func TestOpenFutureHandleMethods(t *testing.T) {
	for _, test := range []struct{ name, producer, body, want string }{
		{"bound_safe", `gate:=__able_channel_new(0)
 fn make()->Future i64{spawn{__able_channel_receive(gate);7_i64}}
 fn release()->void{__able_channel_send(gate,1_i32)}`, `
 dynimport index.future_bound_safe.producer.{release}
 task:=make();status:=task.status;value:=task.value;cancel:=task.cancel
 print(status() match{case Pending=>true,case _=>false})
 print(task?.status() match{case Pending=>true,case _=>false})
 release();print(value() or{err=>raise err})
 print(task.status() match{case Resolved=>true,case _=>false})
 print(cancel()==void);print(value() or{err=>raise err})`, "true\ntrue\n7\ntrue\ntrue\n7\n"},
		{"raised", `fn work()->i64{raise "broken"};fn make()->Future i64{spawn work()}`, `
 task:=make();print(task.value() or{err=>err.message()})
 print(task.status() match{case Failed{error}=>error.message(),case _=>"wrong"})
 do{print(task.value()!!+1_i64)}rescue{case err:Error=>print(err.message())}`, "broken\nbroken\nbroken\n"},
		{"returned_error", `struct Fault{code:i64}
 impl Error for Fault{fn message(self:Self)->String{"fault"};fn cause(self:Self)->?Error{nil}}
 error:=Fault{code:7_i64};fn work()->!i64{error};fn make()->Future (!i64){spawn work()}
 fn change()->void{error.code=19_i64}`, `
 dynimport index.future_returned_error.producer.{change}
 task:=make();failure:=task.value();print(failure match{case _:Error=>true,case _=>false})
 print(task.status() match{case Resolved=>true,case _=>false})
 change();print(failure.code);print(task.value().code)`, "true\ntrue\n19\n19\n"},
		{"cancel", `gate:=__able_channel_new(0)
 fn make()->Future i64{spawn{__able_channel_receive(gate);7_i64}}`, `
 task:=make();cancel:=task.cancel;print(cancel()==void);print(task.cancel()==void)
 print(task.status() match{case Cancelled=>true,case _=>false})
 print(task.value() match{case _:FutureError=>true,case _=>false})
 do{print(task.value()!!+1_i64)}rescue{case _:FutureError=>print("cancelled")}`, "true\ntrue\ntrue\ntrue\ncancelled\n"},
		{"payload_members", `gate:=__able_channel_new(0)
 struct Box{status:()->String}
 fn make()->Future Box{spawn{__able_channel_receive(gate);Box{status:fn()->String{"field"}}}}
 fn release()->void{__able_channel_send(gate,1_i32)}
 fn absent()->?Future Box{nil}`, `
 dynimport index.future_payload_members.producer.{release,absent}
 task:=make();print(task.status() match{case Pending=>true,case _=>false})
 print(absent()?.status()==nil)
 release();box:=task.value() or{err=>raise err};print(box.status())
 print(task.status() match{case Resolved=>true,case _=>false})`, "true\ntrue\nfield\ntrue\n"},
		{"nested", `gate:=__able_channel_new(0)
 fn make()->Future (Future i64){spawn{spawn{__able_channel_receive(gate);23_i64}}}
 fn release()->void{__able_channel_send(gate,1_i32)}`, `
 dynimport index.future_nested.producer.{release}
 outer:=make();inner:=outer.value() or{err=>raise err}
 print(inner.status() match{case Pending=>true,case _=>false})
 print(outer.status() match{case Resolved=>true,case _=>false})
 release();print(inner.value() or{err=>raise err});print(inner.value() or{err=>raise err})`, "true\ntrue\n23\n23\n"},
		{"argument_order", `gate:=__able_channel_new(0)
 fn make()->Future i64{spawn{__able_channel_receive(gate);7_i64}}
 fn argument()->i64{print("argument");3_i64}`, `
 dynimport index.future_argument_order.producer.{argument}
 task:=make()
 do{task.status(argument())}rescue{case _:Error=>print("arity")}
 do{task.value(argument())}rescue{case _:Error=>print("arity")}
 print(task.status() match{case Pending=>true,case _=>false});task.cancel()`, "argument\narity\nargument\narity\ntrue\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			program := dynamicIndexProgram("future_"+test.name, test.producer, test.body)
			if got := runJar(t, graalJava(t), compileJar(t, "open_future_"+test.name+".able", program)); got != test.want {
				t.Fatalf("open Future methods: %q, want %q", got, test.want)
			}
		})
	}
}
