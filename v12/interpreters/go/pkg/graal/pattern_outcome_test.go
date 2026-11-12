package graal

import "testing"

func TestNestedOutcomeSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_10_nested_outcome_patterns/main.able",
		"true\ntrue\nwhole nil\nwhole 8\n0\n10\nclosed\nfuture nil\nfuture 11\n")
}

func TestNestedOutcomeResultsAndNominalUnionPatterns(t *testing.T) {
	source := `import able.kernel.{Channel}
struct Failure {label:String}
impl Error for Failure {fn message(self:Self)->String {self.label};fn cause(self:Self)->?Error {nil}}
fn classify(value:?(!(?i64)))->String {
 value match {case nil=>"nil",case Failure {label}=>label,case number:i64=>` + "`" + `number ${number}` + "`" + `,case _=>"bad"}
}
fn subset(value:?(!(?i64)))->String {
 value match {case inner:?i64=>inner match {case nil=>"subset nil",case n:i64=>` + "`" + `subset ${n}` + "`" + `},case _:Error=>"subset error"}
}
union Choice = i64 | String
methods Choice {fn label(self:Self)->String {self match {case n:i64=>` + "`" + `choice ${n}` + "`" + `,case text:String=>text}}}
fn named(value:?Choice)->String {value match {case choice:Choice=>choice.label(),case nil=>"choice nil"}}
fn guarded(value:?(?i64))->String {
 value match {case nil if false=>"bad",case nil=>"guard nil",case n:i64 if false=>"bad",case n:i64=>` + "`" + `guard ${n}` + "`" + `}
}
calls:i32=0_i32
fn fetch()->?(?i64) {calls+=1_i32;13_i64}
fn main() {
 values:Channel (!(?i64)):=Channel.new(3)
 values.send(nil);values.send(Failure {label:"failure"});values.send(7_i64)
 print(classify(values.receive()));print(classify(values.receive()));print(classify(values.receive()))
 values.close();print(classify(values.receive()))
 print(subset(nil));print(subset(Failure {label:"bad"}));print(subset(9_i64))
 print(named(10_i64));print(named(nil));print(guarded(nil));print(guarded(12_i64))
 print(100_i64+(fetch() match {case nil=>0_i64,case number=>number}));print(calls)
}`
	want := "nil\nfailure\nnumber 7\nnil\nsubset nil\nsubset error\nsubset 9\nchoice 10\nchoice nil\nguard nil\nguard 12\n113\n1\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nested_result_patterns.able", source)); got != want {
		t.Fatalf("nested result/union patterns: %q", got)
	}
}

func TestNestedOutcomeArrayAndStructPatterns(t *testing.T) {
	source := `import able.kernel.{Channel}
fn inspect(value:?(?Array i64))->i64 {value match {case [head,...rest]=>head+(rest[0] or {0_i64}),case nil=>-1_i64,case _=>-2_i64}}
union Choice = Array i64 | String
fn union_array(value:Choice)->i64 {value match {case [head,...rest]=>head,case _=>0_i64}}
struct Box T {value:T}
fn struct_value(value:?(?Box i64))->i64 {value match {case Box {value}=>value,case nil=>0_i64}}
fn main() {
 channel:Channel (?Array i64):=Channel.new(2);channel.send([7_i64,8_i64]);channel.send(nil)
 print(inspect(channel.receive()));print(inspect(channel.receive()));print(union_array([9_i64]))
 boxes:Channel (?Box i64):=Channel.new(1);boxes.send(Box {value:10_i64});print(struct_value(boxes.receive()))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "nested_container_patterns.able", source)); got != "15\n-1\n9\n10\n" {
		t.Fatalf("nested container patterns: %q", got)
	}
}
