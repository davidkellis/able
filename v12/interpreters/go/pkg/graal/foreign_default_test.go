package graal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func lateDefaultEntry(t *testing.T, definitions, producer, consumer, after string) string {
	t.Helper()
	main := fmt.Sprintf(`import sourced.defs.{Lens}
dynimport sourced.api.{make}
dynimport sourced.consumer.{later}
fn main(){
 first:Lens:=make();print(first.read())
 c:=dyn.def_package("sourced.consumer")!;c.def(%q)!
 %s
}`, consumer, after)
	return sourcePackageEntry(t, main, map[string]string{
		"defs.able": "package defs\n" + definitions,
		"api.able":  "package api\nimport sourced.defs.{Lens}\n" + producer,
	})
}

func TestLateGenericDefaultUsesCapturedSlotsAndLiveReceiver(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn step(self:Self,amount:i64)->i64
 fn copy(self:Self)->Self {self}
 fn bump<U>(self:Self,tag:U,amount:i64)->i64 {self.step(amount)}
 fn twice<U>(self:Self,tag:U)->i64 {self.step(2_i64);return self.read()}
}`, `struct Item {value:i64}
methods Item {fn step(self:Self,amount:i64)->i64 {999}}
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn step(self:Self,amount:i64)->i64 {self.value=self.value+amount;self.value}
}
original:=Item {value:7};fn make()->Lens {original}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
calls:i64:=0;fn argument()->i64 {calls=calls+1;3}
fn later()->i64 {
 value:Lens:=make();print(value.copy().bump(false,argument()))
 print(calls);value.twice("tag")
}`, `print(later());print(first.read())`)
	runImplementationEntry(t, entry, "7\n10\n1\n12\n12\n")
}

func TestLateGenericDefaultPreservesNativeArgumentsAndResults(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn echo<U>(self:Self,value:U)->U {value}
 fn text<U>(self:Self,value:U)->String {"closed"}
 fn flag<U>(self:Self,value:U)->bool {true}
}`, `struct Item
private impl Lens for Item {fn read(self:Self)->i64 {7}}
fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->String {
 value:Lens:=make();small:i32:=value.echo(13_i32);wide:i64:=value.echo(17_i64)
 print(small);print(wide);print(value.echo(false));print(value.echo("kept"))
 print(value.echo(1.5_f64));print(value.flag(1_i64));value.text(false)
}`, `print(later())`)
	runImplementationEntry(t, entry, "7\n13\n17\nfalse\nkept\n1.5\ntrue\nclosed\n")
}

func TestLateGenericDefaultNeverReplacesProducerOverride(t *testing.T) {
	entry := lateDefaultEntry(t, `interface Lens {
 fn read(self:Self)->i64
 fn label<U>(self:Self,value:U)->String {"wrong-default"}
}`, `struct Item
private impl Lens for Item {
 fn read(self:Self)->i64 {7}
 fn label<U>(self:Self,value:U)->String {"private-override"}
}

fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->String {value:Lens:=make();value.label(1_i64)}`,
		`print(later())`)
	runImplementationEntry(t, entry, "7\nprivate-override\n")
}

func TestLateGenericDefaultDoesNotCaptureConsumerGlobals(t *testing.T) {
	entry := lateDefaultEntry(t, `fn secret()->String {"declaration"}
interface Lens {
 fn read(self:Self)->i64
 fn label<U>(self:Self,value:U)->String {secret()}
}`, `struct Item
private impl Lens for Item {fn read(self:Self)->i64 {7}}
fn make()->Lens {Item}`, `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn secret()->String {"consumer"}
fn later()->String {value:Lens:=make();value.label(1_i64)}`,
		`print(later())`)
	runImplementationEntry(t, entry, "7\ndeclaration\n")
}

func TestLateGenericDefaultRejectsMismatchedProducerProof(t *testing.T) {
	openJars(t)
	java := graalJava(t)
	entry := sourcePackageEntry(t, `interface Reader {
 fn read(self:Self)->i64
 fn late<U>(self:Self,value:U)->i64 {self.read()}
};struct Cell {value:i64}
impl Reader for Cell {fn read(self:Self)->i64 {self.value}}
fn main(){view:Reader:=Cell {value:7};print(view.read())}`, map[string]string{})
	compiled, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "producer.jar")
	if err := os.WriteFile(jar, compiled, 0600); err != nil {
		t.Fatal(err)
	}
	classes := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "--release", "21", "-cp", jar,
		"-d", classes, filepath.Join("testdata", "LateGenericDefaultProofCheck.java"))
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	command = exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+classes, "LateGenericDefaultProofCheck")
	if output, err := command.CombinedOutput(); err != nil || !strings.Contains(string(output), "default_proof_checked") {
		t.Fatalf("captured default proof: %v\n%s", err, output)
	}
}

func TestLateGenericDefaultSharedFixture(t *testing.T) {
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "fixtures", "exec", "13_30_late_generic_interface_defaults", "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	runImplementationEntry(t, entry, "7\n10\n1\nlate\n12\n12\n")
}

func TestLateGenericDefaultRetainsViewsAcrossProducerReplacement(t *testing.T) {
	consumer := `import sourced.defs.{Lens}
dynimport sourced.api.{make}
saved:Lens:=make()
fn later()->i64 {saved.echo(13_i64);saved.read()}
fn fresh()->i64 {value:Lens:=make();value.echo(17_i64);value.read()}`
	main := fmt.Sprintf(`import sourced.defs.{Lens}
dynimport sourced.api.{make}
dynimport sourced.consumer.{later,fresh}
fn main(){
 first:Lens:=make();print(first.read())
 c:=dyn.def_package("sourced.consumer")!;c.def(%q)!
 print(later());p:=dyn.package("sourced.api")!
 p.def("fn make()->Lens {Item {value:50}}")!
 print(later());print(fresh());print(first.read())
}`, consumer)
	entry := sourcePackageEntry(t, main, map[string]string{
		"defs.able": `package defs
interface Lens {fn read(self:Self)->i64;fn echo<U>(self:Self,value:U)->U {value}}`,
		"api.able": `package api
import sourced.defs.{Lens}
struct Item {value:i64}
private impl Lens for Item {fn read(self:Self)->i64 {self.value}}
original:=Item {value:7};fn make()->Lens {original}`,
	})
	runImplementationEntry(t, entry, "7\n7\n7\n50\n7\n")
}

func TestLateGenericDefaultCachedAdaptationKeepsDistinctReceivers(t *testing.T) {
	consumer := `import sourced.defs.{Lens}
dynimport sourced.api.{make}
fn later()->i64 {
 a:Lens:=make(13_i64);b:Lens:=make(29_i64)
 print(a.read());print(b.read());a.bump(false,1_i64);b.bump("tag",2_i64)
 print(a.read());b.read()
}`
	main := fmt.Sprintf(`import sourced.defs.{Lens}
dynimport sourced.api.{make}
dynimport sourced.consumer.{later}
fn main(){
 first:Lens:=make(7_i64);print(first.read())
 c:=dyn.def_package("sourced.consumer")!;c.def(%q)!
 result:i64:=later();print(result);print(first.read())
}`, consumer)
	entry := sourcePackageEntry(t, main, map[string]string{
		"defs.able": `package defs
interface Lens {
 fn read(self:Self)->i64
 fn step(self:Self,amount:i64)->i64
 fn bump<U>(self:Self,tag:U,amount:i64)->i64 {self.step(amount)}
}`,
		"api.able": `package api
import sourced.defs.{Lens}
struct Item {value:i64}
private impl Lens for Item {
 fn read(self:Self)->i64 {self.value}
 fn step(self:Self,amount:i64)->i64 {self.value=self.value+amount;self.value}
}
fn make(value:i64)->Lens {Item {value:value}}`,
	})
	runImplementationEntry(t, entry, "7\n13\n29\n14\n31\n7\n")
}

func TestLateGenericDefaultCachedAdaptationRemainsPolymorphic(t *testing.T) {
	var producer strings.Builder
	for index := 0; index < 6; index++ {
		fmt.Fprintf(&producer, "struct Item%d {value:i64};private impl Lens for Item%d {fn read(self:Self)->i64 {self.value}}\n", index, index)
	}
	producer.WriteString("fn make(index:i64)->Lens {\n")
	for index := 0; index < 5; index++ {
		fmt.Fprintf(&producer, "if index == %d_i64 {return Item%d {value:%d}}\n", index, index, index+10)
	}
	producer.WriteString("Item5 {value:15}}")
	consumer := `import sourced.defs.{Lens};dynimport sourced.api.{make};fn later(index:i64)->i64 {value:Lens:=make(index);value.label(false)}`
	main := fmt.Sprintf(`import sourced.defs.{Lens}
dynimport sourced.api.{make}
dynimport sourced.consumer.{later}
fn main(){
 first:Lens:=make(0_i64);print(first.read())
 c:=dyn.def_package("sourced.consumer")!;c.def(%q)!
 round:=0_i64;while round < 2_i64 {index:=0_i64;while index < 6_i64 {result:i64:=later(index);print(result);index+=1_i64};round+=1_i64}
}`, consumer)
	entry := sourcePackageEntry(t, main, map[string]string{
		"defs.able": `package defs
interface Lens {fn read(self:Self)->i64;fn label<U>(self:Self,tag:U)->i64 {self.read()}}`,
		"api.able": "package api\nimport sourced.defs.{Lens}\n" + producer.String(),
	})
	runImplementationEntry(t, entry, "10\n10\n11\n12\n13\n14\n15\n10\n11\n12\n13\n14\n15\n")
}
