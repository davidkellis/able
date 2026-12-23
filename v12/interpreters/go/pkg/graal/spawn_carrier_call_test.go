package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpawnCarrierCalls(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"array", `fn main(){a:Array i64:=[7_i64];f:Future void:=spawn a.push(9_i32);print(f.value()! ==void);n:=spawn a.size();print(n.value()!);p:=spawn a.pop();print(p.value() or {0_i64})}`, "true\n2\n9\n"},
		{"array_callback", `fn main(){a:Array(i64->i64):=[];f:=spawn a.push(fn(n){n+5_i64});f.value()!;cb:=a.get(0) or {raise "missing"};print(cb(7_i64))}`, "12\n"},
		{"array_future", `fn work()->i64{7_i64};fn main(){a:Array(Future i64):=[];inner:=spawn work();f:=spawn a.push(inner);f.value()!;saved:Future i64:=a.get(0) or {raise "missing"};print(saved.value()!)}`, "7\n"},
		{"array_safe", `fn arg()->i64{raise "wrong"};fn main(){a:?Array i64:=[7_i64];f:=spawn a?.push(9_i64);print(f.value()! ==void);b:?Array i64:=nil;g:=spawn b?.push(arg());print(g.value() match{case nil=>true,case _=>false});h:=spawn a?.size();print(h.value() or {0_u64})}`, "true\ntrue\n2\n"},
		{"array_snapshot", `fn main(){a:Array i64:=[1_i64];saved:=a;arg:=fn()->i64{a=[100_i64];7_i64};f:=spawn a.push(arg());f.value()!;print(saved.size());print(a.size())}`, "2\n1\n"},
		{"string", `fn main(){text:="abc";a:=spawn text.len_bytes();print(a.value()!);b:=spawn text.contains("b");print(b.value()!);c:=spawn text.replace("b","x");print(c.value()!);d:=spawn text.substring_chars(1);print(d.value() or {"wrong"})}`, "3\ntrue\naxc\nbc\n"},
		{"string_safe", `fn arg()->String{raise "wrong"};fn main(){s:?String:="abc";f:=spawn s?.contains("b");print(f.value() or {false});s=nil;g:=spawn s?.contains(arg());print(g.value() match{case nil=>true,case _=>false})}`, "true\ntrue\n"},
		{"integer", `fn main(){n:=255_u8;f:=spawn n.wrapping_add(1);print(f.value()!);g:=spawn n.checked_add(1_u8);print(g.value() match{case nil=>true,case _=>false});big:=170141183460469231731687303715884105727_i128;h:=spawn big.saturating_add(1);print(h.value()!)}`, "0\ntrue\n170141183460469231731687303715884105727\n"},
		{"channel_receive", `fn main(){gate:Channel i64:=Channel.new(0);f:=spawn gate.receive();print("submitted");gate.send(7_i64);print(f.value() or {0_i64})}`, "submitted\n7\n"},
		{"channel_send", `fn arg()->i64{print("argument");7_i64};fn main(){gate:Channel i64:=Channel.new(0);f:=spawn gate.send(arg());print("submitted");print(gate.receive() or {0_i64});print(f.value()! ==void)}`, "argument\nsubmitted\n7\ntrue\n"},
		{"channel_future", `fn work()->i64{7_i64};fn main(){gate:Channel(Future i64):=Channel.new(1);inner:=spawn work();f:=spawn gate.send(inner);f.value()!;saved:Future i64:=gate.receive() or {raise "missing"};print(saved.value()!)}`, "7\n"},
		{"body_failure", `fn main(){gate:Channel i64:=Channel.new(0);gate.close();f:=spawn gate.send(7_i64);print(f.value() match{case _:FutureError=>false,case _:Error=>true,case _=>false});print(f.value() match{case _:FutureError=>false,case _:Error=>true,case _=>false});m:=Mutex.new();g:=spawn m.unlock();print(g.value() match{case _:FutureError=>false,case _:Error=>true,case _=>false})}`, "true\ntrue\ntrue\n"},
	})
}

func TestSpawnCarrierCallerPreparation(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"order", `fn receiver(gate:Channel String)->String{print("receiver");"abc"};fn left()->String{print("left");"b"};fn right()->String{print("right");"x"};fn main(){gate:Channel String:=Channel.new(0);f:=spawn receiver(gate).replace(left(),right());print(f.value()!)}`, "receiver\nleft\nright\naxc\n"},
		{"argument_failure", `fn arg()->i64{print("argument");raise "failed"};fn main(){a:Array i64:=[];do{f:=spawn a.push(arg());print("wrong")}rescue{case _:Error=>print("caller")};print(a.size())}`, "argument\ncaller\n0\n"},
		{"receiver_failure", `fn receiver()->String{print("receiver");raise "failed"};fn arg()->String{print("wrong");"b"};fn main(){do{f:=spawn receiver().contains(arg());print("wrong")}rescue{case _:Error=>print("caller")}}`, "receiver\ncaller\n"},
	})
}

func TestSpawnMethodsBesideNonCallableFields(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"inherent", `struct Box{work:i64};interface Work for Self{fn work(self:Self,n:i64)->i64};impl Work for Box{fn work(self:Self,n:i64)->i64{self.work+n}};fn main(){b:=Box{work:5_i64};f:=spawn b.work(7_i64);print(f.value()!);print(b.work)}`, "12\n5\n"},
		{"partial", `struct Box{work:i64};interface Work for Self{fn work(self:Self,a:i64,b:i64)->i64};impl Work for Box{fn work(self:Self,a:i64,b:i64)->i64{self.work+a+b}};fn main(){b:=Box{work:5_i64};f:=spawn b.work(3_i64);c:=f.value()!;print(c(4_i64));print(b.work)}`, "12\n5\n"},
		{"ufcs", `fn main(){utf8_len:=fn(s:String)->i64{7_i64};s:="abc";f:=spawn s.utf8_len();print(f.value()!);print(s.utf8_len)}`, "7\n3\n"},
	})
}

func TestSpawnCarrierContracts(t *testing.T) {
	for _, source := range []string{
		`fn main(){a:Array i64:=[];f:=spawn a.push("wrong")}`,
		`fn main(){a:Array i64:=[];f:=spawn a.push(1_i64,2_i64)}`,
		`fn main(){n:=7_i64;f:=spawn n.wrapping_add(1_i32)}`,
		`fn main(){f:=spawn "abc".contains(7_i64)}`,
		`fn main(){f:=spawn "abc".len_bytes<i64>()}`,
		`fn invalid()->Future i64{a:Array i64:=[];spawn a.push(7_i64)};fn main(){}`,
		`fn main(){gate:Channel i64:=Channel.new(0);f:=spawn gate.send("wrong")}`,
	} {
		if _, err := compileSource("spawn_carrier_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid carrier spawn contract: %v", err)
		}
	}
}

func TestSpawnImportedKernelCallables(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	source := `import able.kernel.{Array}
import able.text.string.*
fn main(){a:Array i64:=[1_i64];push:=a.push;f:=spawn push(7_i32);f.value()!
write:=a.write_slot(0);g:=spawn write(9_i64);g.value()!
h:=spawn a.push(11_i64);h.value()!;print(a.size());print(a.get(0) or {0_i64})
b:?Array i64:=a;k:=spawn b?.push(13_i64);print(k.value()! ==void);print(a.size())
text:="abc";length:=spawn text.len_bytes();print(length.value()!)
partial:=spawn a.write_slot(1);update:=partial.value()!;update(17_i64);print(a.read_slot(1))
append_task:=spawn b?.push();append_value:=append_task.value()!;append_value(19_i64);print(a.size())}`
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(root, "kernel.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "3\n9\ntrue\n4\n3\n17\n5\n" {
		t.Fatalf("imported kernel callable output: %q", got)
	}
}
