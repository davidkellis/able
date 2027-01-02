package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNominalArithmeticProtocolsAndDisplayFixture(t *testing.T) {
	for name, want := range map[string]string{
		"14_01_operator_interfaces_arithmetic_comparison": "arith 13 7 30 3 1 -3\ncmp true true false false\neq false true true\nhelpers 3 0\ndisplay Box(13)\n",
		"06_01_compiler_string_interpolation_display":     "value Counter(4)\n",
		"10_26_operator_protocols":                        "4\nreceiver\nrhs\n12\n10\n0\n0\nrhs\n33\n33\n23\nnegative\ntrue\n0\nright\nBox(4)\nvalue Box(4)\ntrue\nfalse\ntrue\nfalse\nclean\nvoid\nvoid\nx\n",
	} {
		t.Run(name, func(t *testing.T) {
			entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name, "main.able")
			body, err := compileFile(entry)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "operators.jar")
			if err := os.WriteFile(path, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), path); got != want {
				t.Fatalf("operators: %q", got)
			}
		})
	}
}

func TestOperatorArgumentsReceiveCallableContext(t *testing.T) {
	source := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
struct Box {value:i32}
impl Add ((i32)->i32) i32 for Box {fn add(self:Self,rhs:(i32)->i32)->i32 {rhs(self.value)}}
fn main() {offset:=7;b:=Box {value:4};print(b+{x=>x+offset});print(b+(@1*2))}`
	if got := runJar(t, graalJava(t), compileJar(t, "operator_lambda_context.able", source)); got != "11\n8\n" {
		t.Fatalf("operator callable context: %q", got)
	}
}

func TestInheritedOperatorProtocolsParticipate(t *testing.T) {
	source := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
interface Plus for Self : Add i32 i32 {}
interface PartialEq Rhs {fn eq(self:Self,rhs:Rhs)->bool}
interface Comparable for Self : PartialEq i32 {}
struct Box {value:i32}
impl Plus for Box {fn add(self:Self,rhs:i32)->i32 {self.value+rhs}}
impl Comparable for Box {fn eq(self:Self,rhs:i32)->bool {self.value==rhs}}
fn main() {b:=Box {value:3};print(b+4);print(b==3);print(b!=4)}`
	if got := runJar(t, graalJava(t), compileJar(t, "inherited_operator.able", source)); got != "7\ntrue\ntrue\n" {
		t.Fatalf("inherited operator results: %q", got)
	}
}

func TestOperatorProtocolsUseDeclaredResultsAndTypedArguments(t *testing.T) {
	source := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
interface Neg Result {fn neg(self:Self)->Result}
interface Not Result {fn not(self:Self)->Result}
interface BitAnd Rhs Result {fn bit_and(self:Self,rhs:Rhs)->Result}
interface BitOr Rhs Result {fn bit_or(self:Self,rhs:Rhs)->Result}
interface BitXor Rhs Result {fn bit_xor(self:Self,rhs:Rhs)->Result}
interface Shl Shift Result {fn shl(self:Self,amount:Shift)->Result}
interface Shr Shift Result {fn shr(self:Self,amount:Shift)->Result}
struct Box T {value:T}
impl<T> Add T T for Box T {fn add(self:Self,rhs:T)->T {rhs}}
impl Neg String for Box i32 {fn neg(self:Self)->String {"neg"}}
impl Not bool for Box i32 {fn not(self:Self)->bool {true}}
impl BitAnd i32 i32 for Box i32 {fn bit_and(self:Self,rhs:i32)->i32 {self.value .& rhs}}
impl BitOr i32 i32 for Box i32 {fn bit_or(self:Self,rhs:i32)->i32 {self.value .| rhs}}
impl BitXor i32 i32 for Box i32 {fn bit_xor(self:Self,rhs:i32)->i32 {self.value .^ rhs}}
impl Shl u8 i32 for Box i32 {fn shl(self:Self,amount:u8)->i32 {self.value .<< amount}}
impl Shr u8 i32 for Box i32 {fn shr(self:Self,amount:u8)->i32 {self.value .>> amount}}
fn result<T>(value:T)->T {value}
fn main() {
 b:=Box {value:6};print(result(b+9));print(Box {value:"a"}+"other")
 print(-b);print(.~b);print(b .& 3);print(b .| 3);print(b .^ 3);print(b .<< 1);print(b .>> 1)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "operator_results.able", source)); got != "9\nother\nneg\ntrue\n2\n7\n5\n12\n3\n" {
		t.Fatalf("operator results: %q", got)
	}
}

func TestOperatorsRequireScopedInterfaceImplementations(t *testing.T) {
	for _, definition := range []string{
		`fn add(value:Box,other:Box)->Box {other}`,
		`methods Box {fn add(self:Self,other:Box)->Box {other}}`,
		`Named = impl Add Box Box for Box {fn add(self:Self,other:Box)->Box {other}}`,
	} {
		source := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
struct Box {}
` + definition + `
fn main() {value:=Box {}+Box {}}`
		if _, err := compileSource("operator_visibility.able", []byte(source)); err == nil || !strings.Contains(err.Error(), "'+' has no implementation for Box and Box") {
			t.Fatalf("non-implicit operator: %v", err)
		}
	}
}

func TestBareReturnPacksUnitOutcomesAndRunsCleanup(t *testing.T) {
	source := `fn success()->!void {do {return void} ensure {print("clean")}}
fn optional()->?void {return void}
fn main() {print(success());print(optional());print('x')}`
	if got := runJar(t, graalJava(t), compileJar(t, "unit_outcome_return.able", source)); got != "clean\nvoid\nvoid\nx\n" {
		t.Fatalf("unit outcome return: %q", got)
	}
	if _, err := compileSource("unit_invalid_return.able", []byte(`fn invalid()->!i32 {return};fn main() {}`)); err == nil {
		t.Fatal("bare return supplied an integer")
	}
}

func TestNominalCompoundUpdatesPreserveAddressesAndOrder(t *testing.T) {
	source := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
struct Box {value:i32}
struct Holder {item:Box}
impl Add Box Box for Box {fn add(self:Self,rhs:Box)->Box {Box {value:self.value+rhs.value}}}
fn index(n:i32)->i32 {print(n);n}
fn receiver(value:Holder)->Holder {print("receiver");value}
fn operand(n:i32)->Box {print("rhs");Box {value:n}}
fn main() {
 a:=Box {value:1}
 print((a+=(a=Box {value:3})).value)
 h:=Holder {item:Box {value:10}}
 alias:=h.item
 print((receiver(h).item+=operand(2)).value);print(alias.value)
 xs: Array Box := [Box {value:10}];ys: Array Box := [Box {value:20}]
 print(((xs[index(0)]+=((ys[index(0)]+=operand(3)) or {err=>raise err})) or {err=>raise err}).value)
 print((xs[0] or {err=>raise err}).value);print((ys[0] or {err=>raise err}).value)
}`
	want := "4\nreceiver\nrhs\n12\n10\n0\n0\nrhs\n33\n33\n23\n"
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_compound.able", source)); got != want {
		t.Fatalf("compound order: %q", got)
	}
	invalid := `interface Add Rhs Result {fn add(self:Self,rhs:Rhs)->Result}
struct Box {value:i32}
impl Add i32 i32 for Box {fn add(self:Self,rhs:i32)->i32 {rhs}}
fn main() {b:Box:=Box {value:1};b+=2}`
	if _, err := compileSource("compound_result_type.able", []byte(invalid)); err == nil {
		t.Fatal("compound assignment stored an incompatible operator result")
	}
}

func TestOrderingProtocolsResolveVariantTagsAndCapturedViews(t *testing.T) {
	source := `struct Equal {};struct Greater {};struct Less {}
union Ordering = Greater | Less | Equal
interface PartialOrd Rhs {fn partial_cmp(self:Self,rhs:Rhs)->Ordering}
struct Box {value:i32}
impl PartialOrd i32 for Box {fn partial_cmp(self:Self,rhs:i32)->Ordering {
 if self.value < rhs {Less {}} else {if self.value > rhs {Greater {}} else {Equal {}}}
}}
fn main() {
 b:=Box {value:4};view:PartialOrd i32 := b
 print(b < 5);print(b > 5);print(b <= 4);print(b >= 4)
 print(view < 5);print(view > 5);print(view <= 4);print(view >= 4)
}`
	want := "true\nfalse\ntrue\ntrue\ntrue\nfalse\ntrue\ntrue\n"
	if got := runJar(t, graalJava(t), compileJar(t, "ordering_tags.able", source)); got != want {
		t.Fatalf("ordering results: %q", got)
	}
}
