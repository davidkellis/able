package graal

import "testing"

func TestQualifiedGenericArgumentContexts(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"explicit_generic", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Factory;impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(531_i64)}};fn main(){print(Feed.feed<i64>(Factory,fn(v){v+2_i64}))}`, "533\n"},
		{"nested_self", `interface Edit{fn edit(self:Self,cb:fn(Self)->Self)->Self};struct Box{value:i64};impl Edit for Box{fn edit(self:Self,cb:fn(Self)->Self)->Self{cb(self)}};fn main(){v:Box:=Edit.edit(Box{value:539_i64},fn(b){b.value+=2_i64;b});print(v.value)}`, "541\n"},
		{"callable_context", `interface Clone{fn clone(self:Self)->Self};struct Box{value:i64};impl Clone for Box{fn clone(self:Self)->Self{Box{value:self.value}}};fn main(){copy:fn(Box)->Box:=Clone.clone;print(copy(Box{value:547_i64}).value)}`, "547\n"},
		{"view", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Factory;impl Feed for Factory{fn feed(self:Self,cb:fn(i64)->i64)->i64{cb(555_i64)}};fn main(){view:Feed:=Factory;print(Feed.feed(view,fn(v){v+2_i64}))}`, "557\n"},
		{"inferred", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box;impl Feed for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(571_i64)}};fn main(){print(Feed.feed(Box,fn(v){v+2_i64}))}`, "573\n"},
		{"stored", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box;impl Feed for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(575_i64)}};fn main(){offset:=1_i64;f:=fn(v){v+offset};offset=2_i64;print(Feed.feed<i64>(Box,f))}`, "577\n"},
		{"named", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box;Chosen=impl Feed for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(585_i64)}};fn main(){print(Chosen.feed<i64>(Box,fn(v){v+2_i64}))}`, "587\n"},
		{"result", `interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R};struct Box;struct Result{value:i64};impl Feed for Box{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(591_i64)}};fn main(){value:=Feed.feed<Result>(Box,fn(v){Result{value:v+2_i64}});print(value.value)}`, "593\n"},
	})
}

func TestQualifiedGenericSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/10_03_qualified_self_callbacks/main.able", "479\n487\n533\n537\n541\n547\n557\n")
}

func TestQualifiedGenericPackageValuesAndReexports(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R}
struct Factory
impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(561_i64)}}
view:Feed:=Factory`,
		"left.able": `package left
import collisions.values.*
export * from collisions.values`,
		"main.able": `import collisions.left
import collisions.left.{Feed::Alias,Factory}
fn main(){print(left.Feed.feed<i64>(Factory,fn(v){v+2_i64}));print(left.view.feed<i64>(fn(v){v+4_i64}));print(Alias.feed<i64>(Factory,fn(v){v+6_i64}))}`,
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "563\n565\n567\n")
}
