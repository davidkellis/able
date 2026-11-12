package graal

import (
	"strconv"
	"strings"
	"testing"
)

func TestCheckedAssignmentFutureHandles(t *testing.T) {
	producer := `import able.kernel.{Channel}
gate:Channel i32:=Channel.new(1)
fn worker()->i64{gate.receive();7_i64}
fn pending()->Future i64{spawn worker()}
fn release()->void{gate.send(1);void}
struct Box{task:Future i64}
fn ready()->i64{1_i64}
fn make()->Box{Box{task:spawn ready()}}`
	consumer := `dynimport checked.future.producer.{pending,release,make}
struct Holder{task:Future i64}
fn ready()->i64{1_i64}
fn run()->void{
 INITIAL
 print("assigned")
 UNWRAP
 print(handle.status() match{case Pending=>true,case _=>false})
 release()
 print(handle.value() or{err=>raise err})
}`
	for _, location := range []struct{ name, initial string }{
		{"known", `box:=Holder{task:spawn ready()};result:=(box.task=pending())`},
		{"open", `box:=make();result:=(box.task=pending())`},
		{"binding", `task:Future i64:=spawn ready();result:=(task=pending())`},
	} {
		for _, operation := range []struct{ name, unwrap string }{
			{"propagate", `handle:=result!`},
			{"typed_propagate", `handle:Future i64:=result!`},
			{"or", `handle:=result or{err=>raise err}`},
		} {
			t.Run(location.name+"/"+operation.name, func(t *testing.T) {
				t.Setenv("ABLEGRAAL", buildAblegraal(t))
				body := strings.ReplaceAll(strings.ReplaceAll(consumer, "INITIAL", location.initial), "UNWRAP", operation.unwrap)
				source := `fn install()->!void{
 p:=dyn.def_package("checked.future.producer")!;p.def(` + strconv.Quote(producer) + `)!
 q:=dyn.def_package("checked.future.consumer")!;q.def(` + strconv.Quote(body) + `)!
 void
}
fn main()->void{install() or{err=>raise err};dynimport checked.future.consumer.{run};run()}`
				if got := runJar(t, graalJava(t), compileJar(t, "assignment_future.able", source)); got != "assigned\ntrue\n7\n" {
					t.Fatalf("assignment Future handle: %q", got)
				}
			})
		}
	}
}
