package graal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConditionalNominalTailSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/08_12_conditional_nominal_tail/main.able",
		"condition\nleft\ncleanup-left\nconsume\n3\ncondition\nright\ncleanup-right\nconsume\n4\n77\nconsume\n8\n31\n9\n31\n12\n")
}

func TestConditionalNominalTailPreservesUnionCoercion(t *testing.T) {
	source := `struct Left {value:i32}
struct Right {value:i32}
union Choice = Left | Right
methods Choice {fn score(self:Self)->i32 {self match {case Left {value}=>value+10,case Right {value}=>value+20}}}
fn consume(value:Choice)->i32 {value.score()}
fn choose(flag:bool)->i32 {picked:Choice:=if flag {Left {value:1}} else {Right {value:2}};consume(picked)}
fn main(){print(choose(true));print(choose(false))}`
	if got := runJar(t, graalJava(t), compileJar(t, "conditional_union_tail.able", source)); got != "11\n22\n" {
		t.Fatalf("conditional union coercion: %q", got)
	}
}

func TestConditionalNominalTailKeepsCapturedDictionaries(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"package.yml": "name: conditional_choices\n",
		"definitions.able": `package definitions
interface Score {fn score(self:Self)->i32}
struct Item {value:i32}`,
		"main.able": `package main
import conditional_choices.definitions.{Score,Item}
import conditional_choices.first.{make::first}
import conditional_choices.second.{make::second}
impl Score for Item {fn score(self:Self)->i32 {999}}
fn consume(value:Score)->i32 {value.score()}
fn choose(flag:bool)->i32 {picked:Score:=if flag {first()} else {second()};consume(picked)}
fn main(){print(choose(true));print(choose(false))}`,
	}
	for i, name := range []string{"first", "second"} {
		value := "1"
		if i == 1 {
			value = "2"
		}
		files[name+".able"] = "package " + name + `
import conditional_choices.definitions.{Score,Item}
private impl Score for Item {fn score(self:Self)->i32 {` + value + `}}
fn make()->Score {Item {value:7}}`
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	runImplementationEntry(t, filepath.Join(root, "main.able"), "1\n2\n")
}

func TestConditionalNominalTailKeepsExceptionCallSites(t *testing.T) {
	for _, flag := range []string{"true", "false"} {
		source := `struct Left {}
struct Right {}
impl Error for Left {fn message(self:Self)->String {"left"};fn cause(self:Self)->?Error {nil}}
impl Error for Right {fn message(self:Self)->String {"right"};fn cause(self:Self)->?Error {nil}}
fn consume(value:Error)->i32 {raise("tail failure");0}
fn choose(flag:bool)->i32 {
 picked:Error:=if flag {Left {}} else {Right {}}
 consume(picked)
}

fn main(){print(choose(` + flag + `))}`
		jar := compileJar(t, "conditional_trace.able", source)
		output, err := exec.Command(graalJava(t), "-jar", jar).CombinedOutput()
		if err == nil || !strings.Contains(string(output), "conditional_trace.able:8:2 called from here") || !strings.Contains(string(output), "tail failure") {
			t.Fatalf("%s: expected original consumer call site, got %v\n%s", flag, err, output)
		}
	}
}

func TestConditionalNominalTailChainAndFutureFallback(t *testing.T) {
	common := `struct Left {value:i32}
struct Right {value:i32}
impl Error for Left {fn message(self:Self)->String {"left"};fn cause(self:Self)->?Error {nil}}
impl Error for Right {fn message(self:Self)->String {"right"};fn cause(self:Self)->?Error {nil}}
fn consume(value:Error)->i32 {value match {case Left {value}=>value,case Right {value}=>value}}`
	for _, test := range []struct{ name, body, want string }{
		{"chain", `
fn choose(flag:i32)->i32 {
 picked:Error:=if flag==0 {Left {value:1}} elsif flag==1 {Right {value:2}} else {Left {value:3}}
 consume(picked)
}
fn main(){print(choose(0));print(choose(1));print(choose(2))}`, "1\n2\n3\n"},
		{"future", `
fn consume_future(value:Error)->Future i32 {spawn {consume(value)}}
fn choose(flag:bool)->Future i32 {
 picked:Error:=if flag {Left {value:4}} else {Right {value:5}}
 consume_future(picked)
}
fn main(){first:i32:=choose(true).value()!!;second:i32:=choose(false).value()!!;print(first);print(second)}`, "4\n5\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "conditional_"+test.name+".able", common+test.body)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}
