package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScopedGenericMembersUseOrdinaryNominalTranslation(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	dir := t.TempDir()
	files := map[string]string{
		"package.yml": "name: scoped_demo\n",
		"api.able": `package api
struct Box T{value:T}
counter:i64:=0_i64
private fn count()->i64{counter+=1_i64;counter}
methods Box T{
 fn inspect(self:Self)->i64{count()}
 fn replace(self:Self,value:T)->void{self.value=value}
}
fn observed()->i64{counter}`,
		"main.able": `package main
import scoped_demo.api.*
fn main(){
 p:=dyn.def_package("scoped.nominal.provider")or{e=>raise e}
 p.def("import scoped_demo.api.{Box};fn make()->Box i64{Box{value:7_i64}}")or{e=>raise e}
 dynimport scoped.nominal.provider.{make}
 item:=make();alias:=item
 print(item.inspect());print(observed())
 item.replace(13_i64);print(alias.value)
 saved:=item.inspect;print(saved());print(observed())
}`,
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	body, err := compileFile(filepath.Join(dir, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(dir, "main.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "1\n1\n13\n2\n2\n" {
		t.Fatalf("nominal scope output %q", got)
	}
}

func TestScopedGenericMembersRespectRenamedImports(t *testing.T) {
	source := "import able.kernel.{get::read}\nimport able.collections.array.{set::write}\n" + scopedArrayProducer + `
 print(a.read(0)or{0_i64});print(a.write(0,13_i64)==void)
 saved:=a.read;print(saved(0)or{0_i64})
}`
	runScopedSource(t, source, "7\ntrue\n13\n", false)
}

func TestScopedGenericMembersSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_43_scoped_generic_members/main.able", "7\n8\n1\n21\n21\ntrue\n13\n4\n17\n22\n22\ntrue\n")
}
