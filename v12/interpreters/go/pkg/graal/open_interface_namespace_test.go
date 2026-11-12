package graal

import (
	"strings"
	"testing"
)

func TestOpenInterfaceSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/10_03_open_constructor_calls/main.able", "box\nnamed\npair\npair\nmapped\nbox\nbox\n611\n613\n")
}

func TestOpenInterfaceNamespaceCalls(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"type_parameter_shadow", `interface T A{fn other(self:Self,value:A)->A};interface Build{fn value()->i64};struct Box;impl Build for Box{fn value()->i64{631_i64}};fn relay<T:Build>()->i64{T.value()};fn main(){print(relay<Box>())}`, "631\n"},
		{"named_static", `interface Make A{fn make(value:A)->A};Chosen=impl Make i64 for i64{fn make(value:i64)->i64{value}};fn main(){print(Chosen.make(623_i64))}`, "623\n"},
		{"concrete_static", `interface Make A{fn make(value:A)->A};impl Make i64 for i64{fn make(value:i64)->i64{value}};fn main(){print(i64.make(625_i64))}`, "625\n"},
		{"constructor_self", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:601_i64};print(Tag.tag(x))}`, "box\n"},
		{"constructor_name", `interface Tag A for M _{fn tag(self:M A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"named"}};fn main(){x:Box i64:=Box{value:603_i64};print(Tag.tag(x))}`, "named\n"},
		{"bound_prefix", `interface Tag A for M _{fn tag(self:Self A)->String};struct Pair K V{key:K,value:V};impl Tag A for Pair String{fn tag(self:Pair String A)->String{self.key}};fn main(){x:Pair String i64:=Pair{key:"pair",value:605_i64};print(Tag.tag(x))}`, "pair\n"},
		{"generic_map", `interface Mapper A for M _{fn map<B>(self:Self A,f:fn(A)->B)->Self B};struct Box T{value:T};impl Mapper A for Box{fn map<B>(self:Box A,f:fn(A)->B)->Box B{Box B{value:f(self.value)}}};fn main(){x:Box i64:=Box{value:607_i64};y:Box String:=Mapper.map<String>(x,fn(n){if n==607_i64{"mapped"}else{"wrong"}});print(y.value)}`, "mapped\n"},
		{"method_value", `interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"value"}};fn main(){tag:fn(Box i64)->String:=Tag.tag;print(tag(Box i64{value:609_i64}))}`, "value\n"},
		{"ordinary", `interface Feed A{fn feed(self:Self,value:A)->A};struct Box;impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value}};fn main(){print(Feed.feed(Box,611_i64))}`, "611\n"},
		{"captured_view", `interface Feed A{fn feed(self:Self,value:A)->A};struct Box;impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value}};fn main(){x:Feed i64:=Box;print(Feed.feed(x,613_i64))}`, "613\n"},
	})
}

func TestOpenInterfaceNamespaceContracts(t *testing.T) {
	for _, source := range []string{
		`interface Make A{fn make(value:A)->A};impl Make i64 for i64{fn make(value:i64)->i64{value}};fn main(){print(Make.make(7_i64))}`,
		`interface Make A{fn make(value:A)->A};impl Make i64 for i64{fn make(value:i64)->i64{value}};type IntMake=Make i64;fn main(){print(IntMake.make(7_i64))}`,
		`interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};fn main(){x:Box i64:=Box{value:1_i64};print(Tag.tag(x))}`,
		`interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};Chosen=impl Tag A for Box{fn tag(self:Box A)->String{"named"}};fn main(){x:Box i64:=Box{value:1_i64};print(Tag.tag(x))}`,
		`interface Mark A{fn mark(self:Self)->String};struct Box;impl Mark i64 for Box{fn mark(self:Self)->String{"int"}};impl Mark String for Box{fn mark(self:Self)->String{"string"}};fn main(){print(Mark.mark(Box))}`,
		`interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};fn main(){x:Box i64:=Box{value:1_i64};print(Tag.tag<i64>(x))}`,
		`interface Tag A for M _{fn tag(self:Self A)->String};struct Box T{value:T};impl Tag A for Box{fn tag(self:Box A)->String{"box"}};type TextTag=Tag String;fn main(){x:Box i64:=Box{value:1_i64};print(TextTag.tag(x))}`,
		`interface Feed A{fn feed(self:Self,value:A)->A};struct Box;impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value}};fn main(){x:Feed i64:=Box;print(Feed.feed(x,"wrong"))}`,
	} {
		if _, err := compileSource("open_interface_contract.able", []byte(source)); err == nil || strings.Contains(err.Error(), "parser:") {
			t.Fatalf("invalid namespace contract accepted: %v", err)
		}
	}
}

func TestOpenInterfaceCapturedView(t *testing.T) {
	files := map[string]string{
		"producer.able": `package producer
interface Feed A{fn feed(self:Self,value:A)->A}
struct Box
private impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value+10_i64}}
fn make()->Feed i64{Box}`,
		"main.able": `import collisions.producer.{Feed,Box,make}
impl Feed i64 for Box{fn feed(self:Self,value:i64)->i64{value+1000_i64}}
fn main(){view:=make();print(Feed.feed(view,619_i64))}`,
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "629\n")
}

func TestOpenInterfaceCapturedConstructorProof(t *testing.T) {
	files := map[string]string{
		"common.able": `package common
interface Tag A for M _{fn tag(self:Self A)->String}
struct Box T{value:T}`,
		"helper.able": `package helper
import collisions.common.{Tag}
fn use<T:Tag i64>(value:T)->String{Tag.tag(value)}`,
		"producer.able": `package producer
import collisions.common.{Tag,Box}
import collisions.helper.{use}
private impl Tag A for Box{fn tag(self:Box A)->String{"private"}}
fn run()->String{use(Box i64{value:621_i64})}`,
		"main.able": `import collisions.producer.{run}
fn main(){print(run())}`,
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "private\n")
}

func TestOpenInterfacePackageNamespace(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
interface Tag A for M _{fn tag(self:Self A)->String}
struct Box T{value:T}
impl Tag A for Box{fn tag(self:Box A)->String{"package"}}`,
		"main.able": `import collisions.values
fn main(){x:values.Box i64:=values.Box i64{value:617_i64};print(values.Tag.tag(x))}`,
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "package\n")
}
