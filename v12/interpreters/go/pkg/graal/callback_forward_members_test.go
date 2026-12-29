package graal

import "testing"

func TestCallbackForwardMemberCategories(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"field", `struct Box{feed:fn(fn(i64)->i64)->i64};fn relay(box:Box,cb){box.feed(cb)};fn main(){box:=Box{feed:fn(cb:fn(i64)->i64)->i64{cb(239_i64)}};print(relay(box,fn(v){v+2_i64}))}`, "241\n"},
		{"inherent", `struct Box{value:i64};methods Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(self.value)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){print(relay(Box{value:231_i64},fn(v){v+2_i64}))}`, "233\n"},
		{"interface", `interface Feeder{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Box{value:i64};impl Feeder for Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(self.value)}};fn relay(box:Feeder,cb){box.feed(cb)};fn main(){print(relay(Box{value:249_i64},fn(v){v+2_i64}))}`, "251\n"},
		{"static", `struct Factory;methods Factory{fn feed(value:i64,cb:fn(i64)->i64)->i64{cb(value)}};fn relay(value:i64,cb){Factory.feed(value,cb)};fn main(){print(relay(237_i64,fn(v){v+2_i64}))}`, "239\n"},
		{"ufcs", `fn feed(value:i64,cb:fn(i64)->i64)->i64{cb(value)};fn relay(value:i64,cb){value.feed(cb)};fn main(){print(relay(227_i64,fn(v){v+2_i64}))}`, "229\n"},
	})
}

func TestCallbackForwardMemberSelection(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"overloads", `struct Box;methods Box{fn feed(self:Self,value:i64,cb:fn(i64)->i64)->i64{cb(value)};fn feed(self:Self,value:String,cb:fn(String)->String)->String{cb(value)}};fn relay(box:Box,cb){box.feed(253_i64,cb)};fn main(){print(relay(Box,fn(v){v+2_i64}))}`, "255\n"},
		{"field_priority", `struct Box{feed:fn(fn(i64)->i64)->i64};interface Feeder{fn feed(self:Self,cb:fn(bool)->i64)->i64};impl Feeder for Box{fn feed(self:Self,cb:fn(bool)->i64)->i64{cb(true)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){box:=Box{feed:fn(cb:fn(i64)->i64)->i64{cb(257_i64)}};print(relay(box,fn(v){v+2_i64}))}`, "259\n"},
		{"lexical", `fn invoke(value:String,cb:fn(String)->String)->String{cb(value)};fn relay(value:i64,invoke:fn(i64,fn(i64)->i64)->i64,cb){value.invoke(cb)};fn main(){print(relay(259_i64,fn(v:i64,cb:fn(i64)->i64)->i64{cb(v)},fn(v){v+2_i64}))}`, "261\n"},
		{"stored", `struct Box{value:i64};methods Box{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(self.value)}};fn main(){box:=Box{value:261_i64};offset:=1_i64;f:=fn(v){v+offset};saved:=f;offset=2_i64;print(box.feed(saved))}`, "263\n"},
		{"nullable", `struct Box;methods Box{fn feed(self:Self,value:i64,cb:fn(i64)->i64,tag:?String)->i64{cb(value)}};fn relay(box:Box,cb){box.feed(263_i64,cb)};fn main(){print(relay(Box,fn(v){v+2_i64}))}`, "265\n"},
	})
}

func TestCallbackForwardMemberGenericContracts(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"owner", `struct Box T{value:T};methods Box T{fn feed(self:Self,cb:fn(T)->T)->T{cb(self.value)}};fn relay(box:Box i64,cb){box.feed(cb)};fn main(){print(relay(Box{value:265_i64},fn(v){v+2_i64}))}`, "267\n"},
		{"result", `struct Box{value:i64};methods Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(self.value)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){print(relay(Box{value:267_i64},fn(v){v+2_i64}))}`, "269\n"},
		{"shadow", `struct Box T{value:T};methods Box T{fn feed<T>(self:Self,value:T,cb:fn(T)->T)->T{cb(value)}};fn relay(box:Box String,cb){box.feed(269_i64,cb)};fn main(){print(relay(Box{value:"owner"},fn(v){v+2_i64}))}`, "271\n"},
		{"usage", `struct Box{value:i64};methods Box{fn feed(self:Self,cb){cb(self.value)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){print(relay(Box{value:271_i64},fn(v){v+2_i64}))}`, "273\n"},
		{"static_explicit", `struct Factory;methods Factory{fn feed<T,R>(value:T,cb:fn(T)->R)->R{cb(value)}};fn relay(value:i64,cb){Factory.feed<i64,i64>(value,cb)};fn main(){print(relay(275_i64,fn(v){v+2_i64}))}`, "277\n"},
		{"static_owner", `struct Box T{value:T};type IBox = Box i64;methods Box T{fn feed<R>(value:T,cb:fn(T)->R)->R{cb(value)}};fn relay(value:i64,cb){IBox.feed(value,cb)};fn main(){print(relay(279_i64,fn(v){v+2_i64}))}`, "281\n"},
	})
}

func TestCallbackForwardCopiedFactory(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"factory", `struct Factory{marker:i64};methods Factory{fn feed(value:i64,cb:fn(i64)->i64)->i64{cb(value)}};fn relay(factory,value:i64,cb){factory.feed(value,cb)};fn main(){factory:=Factory;print(relay(factory,335_i64,fn(v){v+2_i64}))}`, "337\n"},
	})
}

func TestCallbackForwardMemberInterfaceContracts(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"result", `interface Feeder{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box{value:i64};impl Feeder for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(self.value)}};fn relay(box:Feeder,cb){box.feed(cb)};fn main(){print(relay(Box{value:281_i64},fn(v){v+2_i64}))}`, "283\n"},
		{"nominal_result", `interface Feeder{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box{value:i64};struct Result{value:i64};impl Feeder for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(self.value)}};fn relay(box:Feeder,cb){box.feed(cb)};fn main(){result:=relay(Box{value:291_i64},fn(v){Result{value:v+2_i64}});print(result.value)}`, "293\n"},
		{"concrete", `interface Feeder{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box{value:i64};impl Feeder for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(self.value)}};fn relay(box:Box,cb){box.feed(cb)};fn main(){print(relay(Box{value:305_i64},fn(v){v+2_i64}))}`, "307\n"},
	})
}
