package graal

import (
	"strings"
	"testing"
)

func TestChannelConstructorOutcomeContexts(t *testing.T) {
	cases := []struct{ name, source, want string }{

		{"nominal_name", `struct Channel{value:i32};methods Channel{fn new(value:i32)->Self{Channel{value}}};fn main(){channel:?Channel:=Channel.new(47);print((channel or{raise "nil"}).value)}`, "47\n"},
		{"nested_union", `import able.kernel.{Channel}
union Maybe T = T | nil
type Pipe = Maybe(Maybe(Channel i32))
fn main(){channel:Pipe:=Channel.new(1);actual:=channel or{raise "nil"};actual.send(53);print(actual.receive() or{raise "empty"})}`, "53\n"},
		{"nullable", `import able.kernel.{Channel}
fn main(){channel:?Channel i32:=Channel.new(1);actual:=channel or{raise "nil"};actual.send(7);print(actual.receive() or{raise "empty"})}`, "7\n"},
		{"result", `import able.kernel.{Channel}
fn main(){channel:!Channel i32:=Channel.new(1);actual:=channel or{err=>raise err};actual.send(9);print(actual.receive() or{raise "empty"})}`, "9\n"},
		{"alias", `import able.kernel.{Channel::Queue}
type Pipe = ?(Queue String)
fn main(){channel:Pipe:=Queue.new(1);actual:=channel or{raise "nil"};actual.send("ok");print(actual.receive() or{raise "empty"})}`, "ok\n"},
		{"union", `import able.kernel.{Channel}
union Pipe = nil | Error | Channel i32
fn main(){channel:Pipe:=Channel.new(1);actual:=channel or{err=>raise err};actual.send(11);print(actual.receive() or{raise "empty"})}`, "11\n"},
		{"nested", `import able.kernel.{Channel}
fn main(){channel:!?(Channel i32):=Channel.new(1);actual:=channel or{raise "failure"};actual.send(13);print(actual.receive() or{raise "empty"})}`, "13\n"},
		{"return", `import able.kernel.{Channel}
fn create()->?Channel i32 {Channel.new(1)}
fn main(){actual:=create() or{raise "nil"};actual.send(17);print(actual.receive() or{raise "empty"})}`, "17\n"},

		{"returned_local", `import able.kernel.{Channel}
fn create()->?Channel i32 {channel:=Channel.new(1);channel}
fn main(){actual:=create() or{raise "nil"};actual.send(43);print(actual.receive() or{raise "empty"})}`, "43\n"},
		{"block", `import able.kernel.{Channel}
fn create()->?Channel i32 {do{Channel.new(1)}}
fn main(){actual:=create() or{raise "nil"};actual.send(19);print(actual.receive() or{raise "empty"})}`, "19\n"},
		{"argument", `import able.kernel.{Channel}
fn use(channel:?Channel i32)->i32 {actual:=channel or{raise "nil"};actual.send(23);actual.receive() or{raise "empty"}}
fn main(){print(use(Channel.new(1)))}`, "23\n"},
		{"field", `import able.kernel.{Channel}
struct Holder{channel:?Channel i32}
fn main(){holder:=Holder{channel:Channel.new(1)};actual:=holder.channel or{raise "nil"};actual.send(29);print(actual.receive() or{raise "empty"})}`, "29\n"},
		{"global", `import able.kernel.{Channel}
channel:?Channel i32:=Channel.new(1)
fn main(){actual:=channel or{raise "nil"};actual.send(31);print(actual.receive() or{raise "empty"})}`, "31\n"},
		{"overload", `import able.kernel.{Channel}
fn use(channel:?Channel i32,value:i32)->i32{value}
fn use(channel:?Channel String,value:String)->String{actual:=channel or{raise "nil"};actual.send(value);actual.receive() or{raise "empty"}}
fn capacity()->i32{print("capacity");1}
fn main(){print(use(Channel.new(capacity()),"ok"))}`, "capacity\nok\n"},
		{"future_payload", `import able.kernel.{Channel}
fn work(gate:Channel i32)->i32 {gate.receive();37}
fn main(){gate:Channel i32:=Channel.new(0);channel:?(Channel(Future i32)):=Channel.new(1);task:Future i32:=spawn work(gate);actual:=channel or{raise "nil"};actual.send(task);saved:Future i32:=actual.receive() or{raise "empty"};print(saved.status() match{case Pending=>true,case _=>false});gate.send(1);print(saved.value() or{err=>raise err})}`, "true\n37\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), hashKernelJar(t, tc.source)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestChannelConstructorContextRejectsAmbiguityAndMismatch(t *testing.T) {
	for _, source := range []string{
		`union Pipe = Channel i32 | Channel String;fn main(){channel:Pipe:=Channel.new(1)}`,
		`fn main(){channel:?Channel i32:=Channel.new("bad")}`,
		`fn main(){channel:?Channel i32:=Channel.new(1);actual:=channel or{raise "nil"};actual.send("bad")}`,
		`fn main(){channel:Future(Channel i32):=Channel.new(1)}`,
		`fn accept(channel:?Channel i32)->void{};fn main(){actual:Channel bool:=Channel.new(1);accept(actual)}`,
	} {
		if _, err := compileSource("invalid_channel_context.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid source %s: %v", source, err)
		}
	}
}

func TestDynamicChannelConstructorOutcomeContext(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main()->void {
 pkg:=dyn.def_package("contexts.channel") or{err=>raise err}
 pkg.def("import able.kernel.{Channel};fn create()->?Channel i32{Channel.new(1)};fn read()->i32{actual:=create() or{raise \"nil\"};actual.send(41);actual.receive() or{raise \"empty\"}}") or{err=>raise err}
 dynimport contexts.channel.{read}
 print(read())
 }`
	if got := runJar(t, graalJava(t), compileJar(t, "dynamic_channel_context.able", source)); got != "41\n" {
		t.Fatalf("got %q", got)
	}
}

func TestChannelConstructorSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_01_channel_constructor_contexts/main.able", "7\n9\n11\n13\n17\n")
}
