package graal

import (
	"os"
	"path/filepath"
	"testing"
)

const kernelOrderingEqualitySource = `import able.kernel.{Ordering,Less,Equal,Greater,Eq}
fn equal<T:Eq>(left:T,right:T)->bool {left.eq(right)}
fn main() {
 values:Array Ordering:=[Less,Equal,Greater]
 for left in values {for right in values {print(left==right)}}
 left:Ordering:=Less;right:Ordering:=Greater
 print(left!=right);print(equal(left,left));print(left.ne(right))
}`

func TestKernelOrderingUsesNominalEqualityImplementations(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	if err := os.WriteFile(entry, []byte(kernelOrderingEqualitySource), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.yml"), []byte("name: ordering_equality\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "ordering.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "true\nfalse\nfalse\nfalse\ntrue\nfalse\nfalse\nfalse\ntrue\ntrue\ntrue\ntrue\n" {
		t.Fatalf("Ordering equality: %q", got)
	}
}
