package graal

import (
	"strings"
	"testing"
)

func TestCallbackForwardStaticCapturedProofs(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
private type Count = i64
interface Build{fn build(cb:fn(Count)->Count)->Count}
struct Factory
fn relay<T:Build>(cb)->Count{T.build(cb)}`,
		"main.able": `import collisions.a.{test::a}
import collisions.b.{test::b}
fn main(){print(a());print(b());print(a());print(b())}`,
	}
	for _, name := range []string{"a", "b"} {
		offset := "100_i64"
		if name == "b" {
			offset = "200_i64"
		}
		files[name+".able"] = "package " + name + "\n" + `import collisions.values.{Build,Factory,relay}
type Count = String
private fn home()->i64{` + offset + `}
private impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(11_i64+home())}}
fn test()->i64{relay<Factory>(fn(v){v+2_i64})}`
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "113\n213\n113\n213\n")
}

func TestCallbackForwardQualifiedPackageNamespace(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
interface Feed{fn feed<R>(self:Self,cb:fn(i64)->R)->R}
struct Factory
impl Feed for Factory{fn feed<R>(self:Self,cb:fn(i64)->R)->R{cb(527_i64)}}`,
		"main.able": `import collisions.values
fn relay(owner:values.Factory,cb){values.Feed.feed(owner,cb)}
fn main(){print(relay(values.Factory,fn(v){v+2_i64}))}`,
	}
	runImplementationEntry(t, writeReexportPackage(t, files), "529\n")
}

func TestCallbackForwardQualifiedPrivateNamespace(t *testing.T) {
	files := map[string]string{
		"values.able": `package values
interface Build{fn build(cb:fn(i64)->i64)->i64}
struct Factory
Chosen=private impl Build for Factory{fn build(cb:fn(i64)->i64)->i64{cb(1_i64)}}`,
		"main.able": `import collisions.values
fn relay(cb){values.Chosen.build(cb)}
fn main(){print(relay(fn(v){v+2_i64}))}`,
	}
	if _, err := compileFile(writeReexportPackage(t, files)); err == nil || strings.Contains(err.Error(), "parser:") {
		t.Fatalf("private namespace leaked: %v", err)
	}
}

func TestCallbackForwardNamespaceShadowing(t *testing.T) {
	runCallbackUsageCases(t, []callbackUsageCase{
		{"shadow", `interface Feed{fn feed(self:Self,cb:fn(i64)->i64)->i64};struct Box{feed:fn(fn(String)->String)->String};fn relay(Feed:Box,cb){Feed.feed(cb)};fn main(){box:=Box{feed:fn(cb:fn(String)->String)->String{cb("word")}};print(relay(box,fn(v){v+"!"}))}`, "word!\n"},
	})
}
