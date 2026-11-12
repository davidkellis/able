package graal

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCompleteCallableSpecializationKeys(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, tc := range []struct{ name, source, want string }{
		{"identity_optional", `fn identity<T>(value:T)->T{value};fn main(){a:=fn(x:?i32)->i64{x match{case n:i32=>n as i64,case nil=>0_i64}};b:=fn(x:?i64)->i64{x or {0_i64}};first:=identity(a);second:=identity(b);again:=identity(a);print(first(3_i32));print(second(5_i64));print(again(7_i32));print(second(nil))}`, "3\n5\n7\n0\n"},
		{"identity_results", `fn identity<T>(value:T)->T{value};fn main(){a:=fn(x:!i32)->i64{x match{case n:i32=>n as i64,case _:Error=>11_i64}};b:=fn(x:!i64)->i64{x or {13_i64}};first:=identity(a);second:=identity(b);print(first(17_i32));print(second(19_i64));print(identity(a)(23_i32))}`, "17\n19\n23\n"},
		{"optional_result", `fn identity<T>(value:T)->T{value};fn main(){a:=fn(x:?i64)->i64{x or {29_i64}};b:=fn(x:!i64)->i64{x or {31_i64}};print(identity(a)(nil));print(identity(b)(37_i64));print(identity(a)(41_i64))}`, "29\n37\n41\n"},
		{"record", `struct Box T{value:T};fn main(){a:=Box{value:fn(x:?i32)->i64{x match{case n:i32=>n as i64,case nil=>0_i64}}};b:=Box{value:fn(x:?i64)->i64{x or {0_i64}}};alias:=a;print(a.value(43_i32));print(b.value(47_i64));a.value=fn(x:?i32)->i64{53_i64};print(alias.value(nil));print(b.value(59_i64))}`, "43\n47\n53\n59\n"},
		{"nested_record", `struct Cell T{value:T};struct Pair A B{left:Cell A,right:Cell B};fn main(){pair:=Pair{left:Cell{value:fn(x:?i32)->i64{61_i64}},right:Cell{value:fn(x:?i64)->i64{67_i64}}};alias:=pair;print(pair.left.value(nil));print(pair.right.value(nil));alias.left.value=fn(x:?i32)->i64{71_i64};print(pair.left.value(nil));print(pair.right.value(nil))}`, "61\n67\n71\n67\n"},
		{"nested_callback", `fn identity<T>(value:T)->T{value};fn main(){a:=fn(read:()->?i32)->i64{read() match{case n:i32=>n as i64,case nil=>0_i64}};b:=fn(read:()->?i64)->i64{read() or {0_i64}};aa:=identity(a);bb:=identity(b);print(aa(fn()->?i32{73_i32}));print(bb(fn()->?i64{79_i64}));print(aa(fn()->?i32{nil}))}`, "73\n79\n0\n"},
		{"array_argument", `fn identity<T>(value:T)->T{value};fn main(){a:=fn(xs:Array ?i32)->i64{xs.len()};b:=fn(xs:Array ?i64)->i64{xs.len()+83_i64};print(identity(a)([1_i32,nil]));print(identity(b)([2_i64,nil,3_i64]));print(identity(a)([nil]))}`, "2\n86\n1\n"},
		{"generic_factory", `struct Box T{value:T};fn make<T>(value:T)->Box T{Box{value:value}};fn main(){a:=fn(x:?i32)->i64{89_i64};b:=fn(x:?i64)->i64{97_i64};first:=make(a);second:=make(b);print(first.value(nil));print(second.value(nil));print(make(a).value(nil))}`, "89\n97\n89\n"},
		{"generic_method", `struct Box T{value:T};methods Box T{fn get(self:Self)->T{self.value}};fn main(){a:=Box{value:fn(x:?i32)->i64{101_i64}};b:=Box{value:fn(x:?i64)->i64{103_i64}};first:=a.get();second:=b.get();print(first(nil));print(second(nil));print(a.get()(nil))}`, "101\n103\n101\n"},
		{"captures_effects", `fn identity<T>(value:T)->T{print("specialize");value};fn main(){state:=107_i64;a:=fn(x:?i32)->i64{state+=1_i64;state};b:=fn(x:?i64)->i64{state+=10_i64;state};first:=identity(a);second:=identity(b);print(first(nil));print(second(nil));print(first(nil));print(state)}`, "specialize\nspecialize\n108\n118\n119\n119\n"},
		{"captured_alternatives", `fn main(){x:=fn(v:?i32)->i64{127_i64};read:=fn()->i64{x match{case f:((?i32)->i64)=>f(nil),case f:((?i64)->i64)=>f(nil)}};print(read());x=fn(v:?i64)->i64{131_i64};print(read());x=fn(v:?i32)->i64{137_i64};print(read())}`, "127\n131\n137\n"},
		{"semantic_transport", `fn main(){h:=__able_channel_new(1);a:=fn(x:?i32)->i64{149_i64};b:=fn(x:?i64)->i64{151_i64};c:=fn(x:!i64)->i64{157_i64};__able_channel_send(h,a);first:=__able_channel_receive(h);print(first match{case f:((?i32)->i64)=>"i32",case f:((?i64)->i64)=>"i64",case _=>"wrong"});__able_channel_send(h,b);second:=__able_channel_receive(h);print(second match{case f:((?i32)->i64)=>"i32",case f:((?i64)->i64)=>"i64",case _=>"wrong"});__able_channel_send(h,c);third:=__able_channel_receive(h);print(third match{case f:((?i64)->i64)=>"optional",case f:((!i64)->i64)=>"result",case _=>"wrong"});__able_channel_close(h)}`, "i32\ni64\nresult\n"},
		{"reverse_alias", `type Small=(?i32)->i64;type Large=(?i64)->i64;fn identity<T>(value:T)->T{value};fn main(){large:Large:=fn(x:?i64)->i64{163_i64};small:Small:=fn(x:?i32)->i64{167_i64};a:=identity<Large>(large);b:=identity<Small>(small);c:=identity(large);print(a(nil));print(b(nil));print(c(nil))}`, "163\n167\n163\n"},
		{"record_outcomes", `struct Box T{value:T};fn main(){a:=Box{value:fn(x:?i64)->i64{173_i64}};b:=Box{value:fn(x:!i64)->i64{179_i64}};print(a.value(nil));print(b.value(181_i64));print(a.value(191_i64))}`, "173\n179\n173\n"},
	} {
		for _, dynamic := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/dynamic=%t", tc.name, dynamic), func(t *testing.T) {
				source := tc.source
				if dynamic {
					body, _ := json.Marshal(strings.Replace(source, "fn main()", "fn run()", 1))
					source = `fn main(){p:=dyn.def_package("callback.keys")!;p.def(` + string(body) + `)!;dynimport callback.keys.{run};run()}`
				}
				if got := runJar(t, graalJava(t), compileJar(t, "callback_keys.able", source)); got != tc.want {
					t.Fatalf("callback key: %q, want %q", got, tc.want)
				}
			})
		}
	}
}

func TestCompleteCallableKeysPreserveInvariantArguments(t *testing.T) {
	for _, source := range []string{
		`struct Box T{value:T};fn use(b:Box ((?i64)->i64)){};fn main(){a:=Box{value:fn(x:?i32)->i64{1_i64}};use(a)}`,
		`struct Box T{value:T};fn use(b:Box ((?i64)->i64)){};fn main(){a:=Box{value:fn(x:!i64)->i64{1_i64}};use(a)}`,
		`fn identity<T>(value:T)->T{value};fn main(){a:=fn(x:?i32)->i64{1_i64};b:=identity<((?i64)->i64)>(a)}`,
		`fn both<T>(a:T,b:T)->T{a};fn main(){a:=fn(x:?i32)->i64{1_i64};b:=fn(x:?i64)->i64{2_i64};both(a,b)}`,
		`fn both<T>(a:T,b:T)->T{a};fn main(){a:=fn(x:?i64)->i32{1_i32};b:=fn(x:?i64)->i64{2_i64};both(a,b)}`,
		`fn both<T>(a:T,b:T)->T{a};fn main(){a:=fn()->i64{1_i64};b:=fn(x:?i64)->i64{2_i64};both(a,b)}`,
	} {
		if _, err := compileSource("invalid_callback_key.able", []byte(source)); err == nil {
			t.Fatalf("invariant callback arguments accepted: %s", source)
		}
	}
}

func TestCompleteCallableSpecializationKeysFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/07_01_complete_callback_keys/main.able", "3\n5\n7\n0\n17\n19\n23\n29\n37\n41\n43\n47\n53\n59\n73\n79\n0\n89\n97\n89\n101\n103\n101\nspecialize\nspecialize\n108\n118\n119\n119\n127\n131\n137\n163\n167\n163\n173\n179\n173\n3\n5\n7\n0\n17\n19\n23\n29\n37\n41\n43\n47\n53\n59\n73\n79\n0\n89\n97\n89\n101\n103\n101\nspecialize\nspecialize\n108\n118\n119\n119\n127\n131\n137\n163\n167\n163\n173\n179\n173\n")
}

func TestCompleteCallableKeysInImportedGenerics(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	for _, dynamic := range []bool{false, true} {
		t.Run(fmt.Sprintf("dynamic=%t", dynamic), func(t *testing.T) {
			body := `import collisions.contracts.{identity,make}
fn run(){a:=fn(x:?i32)->i64{193_i64};b:=fn(x:?i64)->i64{197_i64};first:=identity(a);second:=identity(b);print(first(nil));print(second(nil));print(make(a).value(nil));print(make(b).value(nil))}`
			main := body + ";fn main(){run()}"
			if dynamic {
				quoted, _ := json.Marshal(body)
				main = `fn main(){p:=dyn.def_package("imported.callback.keys")!;p.def(` + string(quoted) + `)!;dynimport imported.callback.keys.{run};run()}`
			}
			entry := writeReexportPackage(t, map[string]string{
				"contracts.able": `package contracts
struct Holder T{value:T};fn identity<T>(value:T)->T{value};fn make<T>(value:T)->Holder T{Holder{value:value}}`,
				"main.able": main,
			})
			runImplementationEntry(t, entry, "193\n197\n193\n197\n")
		})
	}
}
