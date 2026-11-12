package graal

import "testing"

const inherentInterfaceTieSource = `struct Failure {message:String}
impl Error for Failure {fn message(self:Self)->String {self.message};fn cause(self:Self)->?Error {nil}}
interface Read V {fn get(self:Self,key:i32)->!V}
struct Box T {value:T}
methods Box T {fn get(self:Self,key:i32)->?T {if key==0 {self.value} else {nil}}}
impl<T> Read T for Box T {fn get(self:Self,key:i32)->!T {if key==0 {self.value} else {Failure {message:"interface error"}}}}
interface Label {fn label(self:Self)->String}
struct Item {}
methods Item {fn label(self:Self)->String {"inherent"}}
impl Label for Item {fn label(self:Self)->String {"interface"}}
fn main() {
 box:=Box u8 {value:255_u8};print(box.get(0) or {0_u8});print(box.get(9)==nil)
 view:Read u8:=box;print(view.get(9) or {error=>print(error.message());0_u8})
 print(Item {}.label());label:Label:=Item {};print(label.label())
}`

func TestInherentMethodsWinEquivalentInterfaceSignatures(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "inherent_interface_ties.able", inherentInterfaceTieSource)); got != "255\ntrue\ninterface error\n0\ninherent\ninterface\n" {
		t.Fatalf("inherent/interface tie: %q", got)
	}
}

func TestInherentTieBreakPreservesOrdinarySpecificity(t *testing.T) {
	source := `interface Pick {fn pick(self:Self,value:i32)->String}
struct Item {};methods Item {fn pick<T>(self:Self,value:T)->String {"generic inherent"}}
impl Pick for Item {fn pick(self:Self,value:i32)->String {"concrete interface"}}
interface Marked {fn marker(self:Self)->bool}
impl Marked for i32 {fn marker(self:Self)->bool {true}}
interface Select {fn select(self:Self)->String}
struct Box T {value:T};methods Box T {fn select(self:Self)->String {"unconstrained inherent"}}
impl<T:Marked> Select for Box T {fn select(self:Self)->String {"constrained interface"}}
fn main() {print(Item {}.pick(1));print(Box i32 {value:1}.select())}`
	if got := runJar(t, graalJava(t), compileJar(t, "more_specific_interface.able", source)); got != "concrete interface\nconstrained interface\n" {
		t.Fatalf("tie-break bypassed specificity: %q", got)
	}
}

// The inherent method wins the interface method, and the free function bound
// by name wins the equally specific inherent method (§9.4 step 3).
func TestNamedFunctionWinsInherentAndInterfaceTie(t *testing.T) {
	source := `interface Label {fn label(self:Self)->String}
struct Item {};methods Item {fn label(self:Self)->String {"inherent"}}
impl Label for Item {fn label(self:Self)->String {"interface"}}
fn label(value:Item)->String {"free"};fn main() {print(Item {}.label())}`
	if got := runJar(t, graalJava(t), compileJar(t, "free_tie.able", source)); got != "free\n" {
		t.Fatalf("free function tie: %q", got)
	}
}

func TestInherentTieBreakMatchesGenericInterfaceDefaults(t *testing.T) {
	source := `interface Format V {fn render<U>(self:Self,value:U)->String {"default"}}
struct Box T {value:T}
methods Box T {fn render<U>(self:Self,value:U)->String {"inherent"}}
impl<T> Format T for Box T {}
fn main() {print(Box i32 {value:1}.render(2));view:Format i32:=Box i32 {value:1};print(view.render(2))}`
	if got := runJar(t, graalJava(t), compileJar(t, "default_method_ties.able", source)); got != "inherent\ndefault\n" {
		t.Fatalf("default method tie: %q", got)
	}
}
