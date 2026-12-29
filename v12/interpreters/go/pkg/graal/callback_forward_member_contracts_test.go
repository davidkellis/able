package graal

import (
	"strings"
	"testing"
)

func TestCallbackForwardMemberProofsAndWrappers(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"apply_field_priority", `interface Apply A R for Self{fn apply(self:Self,value:A)->R};struct Handler;impl Apply (fn(i64)->i64) i64 for Handler{fn apply(self:Self,value:fn(i64)->i64)->i64{value(339_i64)}};struct Box{feed:Handler};interface Feeder{fn feed(self:Self,cb:fn(bool)->i64)->i64};impl Feeder for Box{fn feed(self:Self,cb:fn(bool)->i64)->i64{cb(true)}};fn relay(box:Box,cb){cb(1_i64);box.feed(cb)};fn main(){print(relay(Box{feed:Handler},fn(v){v+2_i64}))}`, "341\n"},
		{"owner_bound", `interface Mark{fn mark(self:Self)->i64};struct Box T{value:T};methods Box T where T:Mark{fn feed(self:Self,cb:fn(bool)->i64)->i64{cb(true)}};fn feed(box:Box i64,cb:fn(i64)->i64)->i64{cb(box.value)};fn relay(box:Box i64,cb){box.feed(cb)};fn main(){print(relay(Box{value:309_i64},fn(v){v+2_i64}))}`, "311\n"},
		{"optional", `struct Box{feed:fn(?(fn(i64)->i64))->i64};fn relay(box:Box,cb){box.feed(cb)};fn main(){box:=Box{feed:fn(cb:?(fn(i64)->i64))->i64{f:=cb or {raise "missing"};f(311_i64)}};print(relay(box,fn(v){v+2_i64}))}`, "313\n"},
		{"outcome", `interface Feeder{fn feed(self:Self,cb:!(fn(i64)->i64))->i64};struct Box;impl Feeder for Box{fn feed(self:Self,cb:!(fn(i64)->i64))->i64{f:=cb or {err=>raise err};f(315_i64)}};fn relay(box:Feeder,cb){box.feed(cb)};fn main(){print(relay(Box,fn(v){v+2_i64}))}`, "317\n"},
		{"effects", `struct Box{value:i64};methods Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{print("callee");cb(self.value)}};fn receiver(box:Box)->Box{print("receiver");box};fn relay(box:Box,cb){receiver(box).feed(cb)};fn main(){print(relay(Box{value:329_i64},fn(v){print("callback");v+2_i64}))}`, "receiver\ncallee\ncallback\n331\n"},
	})
}

func TestCallbackForwardMemberRetainsContracts(t *testing.T) {
	for _, source := range []string{
		`struct Box;methods Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(box:Box,cb:fn(String)->String){box.feed(cb)};fn main(){print(relay(Box,fn(v){v}))}`,
		`struct Box;methods Box{fn feed(self:Self,cb:fn(i32)->i32)->i32{cb(1_i32)};fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){print(relay(Box,fn(v){v}))}`,
		`struct Box;methods Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}};fn main(){box:=Box;f:=fn(v){v};box.feed(f);use:fn(String)->String:=f;print(use("word"))}`,
	} {
		if _, err := compileSource("member_contracts.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid member callback contract accepted: %v", err)
		}
	}
}

func TestCallbackForwardMemberPrivateChoices(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
private type Count = i64
interface Mark{fn mark(self:Self)->Count}
struct Box T{value:T}
private fn home()->Count{2_i64}
methods Box T where T:Mark{fn feed<R>(self:Self,cb:fn(Count)->R)->R{cb(self.value.mark()+home())}}`,
		"main.able": `import collisions.a.{test::a}
import collisions.b.{test::b}
fn main(){print(a());print(b());print(a());print(b())}`,
	}
	for _, name := range []string{"a", "b"} {
		offset := "100_i64"
		if name == "b" {
			offset = "200_i64"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.values.{Box,Mark,feed::map}
type Count = String
private impl Mark for i64{fn mark(self:Self)->i64{self+` + offset + `}}
fn relay(box:Box i64,cb){box.map(cb)}
fn test()->i64{relay(Box{value:11_i64},fn(v){v+2_i64})}`
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "115\n215\n115\n215\n")
}

func TestCallbackForwardPrivateMethodStaysHidden(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"values.able": `package values
struct Box
methods Box{private fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(1_i64)}}`,
		"main.able": `import collisions.values.{Box}
fn relay(box:Box,cb){box.feed(cb)}
fn main(){print(relay(Box,fn(v){v+2_i64}))}`,
	})
	if _, err := compileFile(entry); err == nil || strings.Contains(err.Error(), "parser:") {
		t.Fatalf("private method visibility: %v", err)
	}
}

func TestCallbackForwardMemberFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_07_forwarded_member_callbacks/main.able", "7\n11\n17\n23\n29\n38\n43\n")
}
