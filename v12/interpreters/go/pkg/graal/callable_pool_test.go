package graal

import (
	"strings"
	"testing"
)

func TestUnifiedCallablePoolAndFieldEvaluation(t *testing.T) {
	source := `struct Callable {pick:i32->String}
interface Picker {fn pick(self:Self,n:i32)->String}
impl Picker for Callable {fn pick(self:Self,n:i32)->String {"method"}}
fn pick(value:Callable,n:i32)->String {"free"}
fn receiver()->Callable {print("receiver");Callable {pick:fn(n:i32)->String {print(n);"field"}}}
fn argument()->i32 {print("argument");7}
struct Box T {value:T}
methods Box T {fn choose(self:Self)->String {"generic method"}}
fn choose(value:Box i32)->String {"concrete free"}
fn identity<T>(value:T)->T {value}
methods Array T {fn describe(self:Self)->String {"array shape"}}
fn describe<T>(value:T)->String {"variable shape"}
fn main() {
 print(receiver().pick(argument()))
 print(Box i32 {value:1}.choose());print(Box String {value:"x"}.choose())
 n:=9;print(n.identity());xs:Array i32:=[1];print(xs.describe());print(n.describe())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "unified_callable_pool.able", source)); got != "receiver\nargument\n7\nfield\nconcrete free\ngeneric method\n9\narray shape\nvariable shape\n" {
		t.Fatalf("callable pool: %q", got)
	}
}

func TestCallablePoolChecksArgumentShapesBeforeSelection(t *testing.T) {
	source := `struct Item {}
methods Item {
 fn value(self:Self,arg:i32)->String {"integer"}
 fn value(self:Self,arg:String)->String {arg}
}
interface Label for Self {fn label(self:Self)->String}
impl Label for Item {fn label(self:Self)->String {"interface"}}
fn label<T>(value:T)->String {"generic free"}
fn main() {item:=Item {};print(item.value(3));print(item.value("text"));print(item.label())}`
	if got := runJar(t, graalJava(t), compileJar(t, "callable_arguments.able", source)); got != "integer\ntext\ninterface\n" {
		t.Fatalf("argument filtering: %q", got)
	}
}

func TestScalarArrayMetadataDoesNotReplaceSourceCallable(t *testing.T) {
	source := `methods Array T {fn len(self:Self)->i32 {17}}
fn main() {xs:Array i32:=[7,8];print(xs.len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "source_array_metadata.able", source)); got != "17\n" {
		t.Fatalf("metadata bypassed callable resolution: %q", got)
	}
}

func TestCallablePoolRejectsAmbiguityWithoutCategoryPriority(t *testing.T) {
	for name, source := range map[string]string{
		"incomparable": `methods Array T {fn choose<U>(self:Self,other:U)->String {"method"}}
fn choose<T>(receiver:T,other:i32)->String {"free"}
fn main() {xs:Array i32:=[1];print(xs.choose(3))}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := compileSource(name+"_ambiguous.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "ambiguous") {
				t.Fatalf("expected ambiguity, got %v", err)
			}
		})
	}
}

// An exact tie between a free function named at the call site and an
// inherent method goes to the free function (§9.4 step 3).
// A method of the package and a function of it with the same parameters are the
// same function defined twice (spec 9.4).
func TestCallablePoolRejectsFunctionAndMethodAlike(t *testing.T) {
	for _, label := range []string{"", "interface Label {fn pick(self:Self)->String}\nimpl Label for Item {fn pick(self:Self)->String {\"interface\"}}\n"} {
		source := label + `struct Item {}
methods Item {fn pick(self:Self)->String {"method"}}
fn pick(value:Item)->String {"free"}
fn main() {print(Item {}.pick())}`
		if _, err := compileSource("equal_tie.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "ambiguous overload; candidates: ") {
			t.Fatalf("exact tie: %v", err)
		}
	}
}

func TestGenericStructPatternUsesSubjectInstantiation(t *testing.T) {
	source := `struct Empty {}
struct Some T {value:T}
union Option T = Empty | Some T
type Present T = Some T
fn read<T>(value:Option T,fallback:T)->T {value match {case Some {value}=>value,case Empty=>fallback}}
fn optional(value:?Some String)->String {value match {case Present {value}=>value,case nil=>"none"}}
fn main() {
 xs:Option i128:=Some i128 {value:170141183460469231731687303715884105727_i128}
 words:Option String:=Some String {value:"text"}
 print(read(xs,0_i128));print(read(words,"fallback"));print(optional(Some String {value:"optional"}));print(optional(nil))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "generic_pattern_subject.able", source)); got != "170141183460469231731687303715884105727\ntext\noptional\nnone\n" {
		t.Fatalf("generic pattern subject: %q", got)
	}
}
