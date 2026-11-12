package graal

import (
	"strings"
	"testing"
)

func TestImplementationInterfaceAliasesConcreteAndGeneric(t *testing.T) {
	source := `interface Read T for Self {fn read(self:Self)->T}
type Reader V = Read V
type ReaderAgain V = Reader V
struct Box T {value:T}
impl<T> ReaderAgain T for Box T {fn read(self:Self)->T {self.value}}
struct Text {value:String}
impl Reader String for Text {fn read(self:Self)->String {self.value}}
fn number(value:Read i32)->i32 {value.read()}
fn text(value:Reader String)->String {value.read()}
fn main(){print(number(Box {value:7}));print(text(Box {value:"box"}));print(text(Text {value:"text"}))}
`
	if got := runJar(t, graalJava(t), compileJar(t, "implementation_alias.able", source)); got != "7\nbox\ntext\n" {
		t.Fatalf("interface aliases: %q", got)
	}
}

func TestImplementationInterfaceAliasRejectsNonInterfaceAndWrongArity(t *testing.T) {
	for _, test := range []struct{ source, message string }{
		{`type Other T = Array T
struct Item
impl Other i32 for Item {fn read(self:Self)->i32 {1}}
fn main(){}`, "must denote an interface"},
		{`interface Read T for Self {fn read(self:Self)->T}
type Reader T = Read T
struct Item
impl Reader i32 String for Item {fn read(self:Self)->i32 {1}}
fn main(){}`, "expects 1 type arguments"},
	} {
		if _, err := compileSource("bad_implementation_alias.able", []byte(test.source)); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Fatalf("want %q, got %v", test.message, err)
		}
	}
}
