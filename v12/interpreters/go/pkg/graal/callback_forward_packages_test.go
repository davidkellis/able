package graal

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestCallbackForwardQualifiedPackages(t *testing.T) {
	for _, dynamic := range []bool{false, true} {
		t.Run(fmt.Sprintf("dynamic=%t", dynamic), func(t *testing.T) {
			t.Setenv("ABLEGRAAL", buildAblegraal(t))
			body := `import collisions.helpers
type Count = String
fn relay(v:i64,cb){helpers.choose(v,cb)}
fn run(){print(relay(211_i64,fn(v){v+2_i64}));saved:=fn(v){v+2_i64};print(helpers.choose(221_i64,saved))}`
			main := body + ";fn main(){run()}"
			if dynamic {
				quoted, _ := json.Marshal(body)
				main = `fn main(){p:=dyn.def_package("forward.qualified")!;p.def(` + string(quoted) + `)!;dynimport forward.qualified.{run};run()}`
			}
			entry := writeReexportPackage(t, map[string]string{
				"helpers.able": `package helpers
private type Count = i64
fn choose(v:Count,cb:fn(Count)->Count)->Count{cb(v)}
fn choose(v:String,cb:fn(String)->String)->String{cb(v)}`,
				"main.able": main,
			})
			runImplementationEntry(t, entry, "213\n223\n")
		})
	}
}

func TestCallbackForwardQualifiedPrivateChoices(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts
interface Score for T{fn score(self:Self)->i64}
fn choose<T:Score>(v:T,cb:fn(i64)->i64)->i64{cb(v.score())}
fn choose(v:String,cb:fn(String)->String)->String{cb(v)}`,
		"main.able": `import collisions.a.{test::a}
import collisions.b.{test::b}
fn main(){print(a());print(b());print(a());print(b())}`,
	}
	for _, name := range []string{"a", "b"} {
		offset := "100_i64"
		if name == "b" {
			offset = "200_i64"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.contracts
import collisions.contracts.{Score}
private impl Score for i64{fn score(self:Self)->i64{self+` + offset + `}}
fn relay<T:Score>(v:T,cb){contracts.choose(v,cb)}
fn test()->i64{relay(13_i64,fn(v){v+2_i64})}`
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "115\n215\n115\n215\n")
}

func TestCallbackForwardQualifiedPrivateMembersStayHidden(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{
		"helpers.able": `package helpers
private fn choose(v:i64,cb:fn(i64)->i64)->i64{cb(v)}`,
		"main.able": `import collisions.helpers
fn relay(v:i64,cb){helpers.choose(v,cb)}
fn main(){print(relay(1_i64,fn(v){v+2_i64}))}`,
	})
	if _, err := compileFile(entry); err == nil {
		t.Fatal("private package member became visible through callback inference")
	}
}
