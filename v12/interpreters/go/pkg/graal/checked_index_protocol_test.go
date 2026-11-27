package graal

import (
	"strconv"
	"strings"
	"testing"
)

const checkedIndexProtocol = `interface Index K V{fn get(self:Self,key:K)->!V}
interface IndexMut K V{fn set(self:Self,key:K,value:V)->!void}
struct Stop{code:i64}
impl Error for Stop{fn message(self:Self)->String{"stop"};fn cause(self:Self)->?Error{nil}}
problem:=Stop{code:41_i64}
struct Cell{value:i64}
impl Index u8 i64 for Cell{fn get(self:Self,key:u8)->!i64{self.value}}
impl IndexMut u8 i64 for Cell{fn set(self:Self,key:u8,value:i64)->!void{
 print("set");if key==1_u8{return problem};if key==2_u8{raise problem};self.value=value;void}}
methods Cell{fn set(self:Self,key:u8,value:i64)->!void{raise "wrong inherent setter"}}
fn make()->Cell{Cell{value:7_i64}}
fn bump()->void{problem.code+=1_i64;void}
fn code(value:!i64)->i64{value match{case err:Stop=>err.code,case _=>-1_i64}}
`

func TestCheckedIndexProtocolResults(t *testing.T) {
	for _, open := range []bool{false, true} {
		name := "known"
		if open {
			name = "open"
		}
		t.Run(name, func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			body := `value:=make()
 do{value[0]="wrong"}rescue{case _:MatchError=>print("returned")};print(value.value)
 print(value[0]=13_i32);print(value.value)
 failed:=(value[1]=19_i64);print(code(failed));bump();print(code(failed));print(value.value)
 do{value[2]=23_i64}rescue{case err:Error=>print(err.message())};print(value.value)`
			var source string
			if open {
				source = dynamicIndexProgram("assign_protocol", checkedIndexProtocol, `dynimport index.assign_protocol.producer.{bump,code};`+body)
			} else {
				source = checkedAssignmentProgram("indexed_protocol", checkedIndexProtocol+"\nfn run()->void{"+body+"}")
			}
			want := "returned\n7\nset\n13\n13\nset\n41\n42\n13\nset\nstop\n13\n"
			if got := runJar(t, graalJava(t), compileJar(t, "index_protocol.able", source)); got != want {
				t.Fatalf("indexed protocol: %q, want %q", got, want)
			}
		})
	}
}

func TestCheckedIndexFutureHandles(t *testing.T) {
	producer := `import able.kernel.{Channel}
gate:Channel i32:=Channel.new(1)
fn work()->i64{gate.receive();7_i64}
fn pending()->Future i64{spawn work()}
fn ready()->i64{1_i64}
fn make()->Array (Future i64){[spawn ready()]}
fn release()->void{gate.send(1);void}`
	consumer := `dynimport checked.index.producer.{pending,release,make}
fn ready()->i64{1_i64}
fn run()->void{INITIAL
 result:=(values[0]=pending());print("assigned")
 UNWRAP
 print(handle.status() match{case Pending=>true,case _=>false})
 release();print(handle.value() or{err=>raise err})}`
	for _, location := range []struct{ name, initial string }{{"known", `values:Array (Future i64):=[spawn ready()]`}, {"open", `values:=make()`}} {
		for _, op := range []struct{ name, unwrap string }{{"propagate", `handle:=result!`}, {"typed", `handle:Future i64:=result!`}, {"or", `handle:=result or{err=>raise err}`}} {
			t.Run(location.name+"/"+op.name, func(t *testing.T) {
				t.Setenv("ABLEGRAAL", buildAblegraal(t))
				body := strings.ReplaceAll(strings.ReplaceAll(consumer, "INITIAL", location.initial), "UNWRAP", op.unwrap)
				source := `fn install()->!void{p:=dyn.def_package("checked.index.producer")!;p.def(` + strconv.Quote(producer) + `)!;q:=dyn.def_package("checked.index.consumer")!;q.def(` + strconv.Quote(body) + `)!;void}
fn main()->void{install() or{err=>raise err};dynimport checked.index.consumer.{run};run()}`
				if got := runJar(t, graalJava(t), compileJar(t, "index_future.able", source)); got != "assigned\ntrue\n7\n" {
					t.Fatalf("assigned Future: %q", got)
				}
			})
		}
	}
}
