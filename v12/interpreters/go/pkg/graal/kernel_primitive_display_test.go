package graal

import (
	"strings"
	"testing"
)

func TestKernelPrimitiveDisplayCapabilities(t *testing.T) {
	source := `import able.kernel.{Display}
fn render<T:Display>(value:T)->String {value.to_string()}
fn show(value:Display)->String {value.to_string()}
fn main() {
 print(render(-128_i8));print(render(65535_u16));print(render(42_i32));print(render(7_i64))
 print(render(340282366920938463463374607431768211455_u128))
 print(render(-170141183460469231731687303715884105728_i128))
 print(render(true));print(render('😀'));print(render("é😀"))
 print(render(1.5_f32));print(render(-2.5_f64))
 print(show(17_i32));print(show('é'));print(show(false));print(show("view"))
}`
	want := "-128\n65535\n42\n7\n340282366920938463463374607431768211455\n-170141183460469231731687303715884105728\ntrue\n😀\né😀\n1.5\n-2.5\n17\né\nfalse\nview\n"
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != want {
		t.Fatalf("primitive Display: %q", got)
	}
}

func TestKernelPrimitiveDisplayCannotBeRedefined(t *testing.T) {
	for _, decl := range []string{
		`impl Display for i64 {fn to_string(self:Self)->String {"custom"}}`,
		`private impl Display for bool {fn to_string(self:Self)->String {"custom"}}`,
	} {
		entry := writeReexportPackage(t, map[string]string{"main.able": "import able.kernel.{Display}\n" + decl + "\nfn main() {}"})
		if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "cannot redefine") {
			t.Fatalf("primitive Display redefinition: %v", err)
		}
	}
}

func TestGenericDisplayDoesNotAdmitNilOrUserInterface(t *testing.T) {
	entry := writeReexportPackage(t, map[string]string{"main.able": `import able.kernel.{Display}
fn render<T:Display>(x:T)->String {x.to_string()};fn main() {render(nil)}`})
	if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "does not implement") {
		t.Fatalf("nil Display: %v", err)
	}
	if _, err := compileSource("user_display.able", []byte(`interface Display {fn to_string(self:Self)->String}
fn render<T:Display>(x:T)->String {x.to_string()};fn main() {render(7)}`)); err == nil {
		t.Fatal("user interface acquired the kernel Display capability")
	}
}
