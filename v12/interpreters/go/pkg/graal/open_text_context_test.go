package graal

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestRuntimeCompositeFormattingFirstGenericDisplay(t *testing.T) {
	producer := `struct Box T{value:T};impl<T> Display for Box T{fn to_string(self:Self)->String{"box"}};fn make()->Box i64{Box{value:7_i64}}`
	source := fmt.Sprintf(`fn main()->void{p:=dyn.def_package("format.runtime.generic")or{e=>raise e};p.def(%q)or{e=>raise e};print(p.eval("make()"));print(p.eval("[make(),make()]"))}`, producer)
	runScopedSource(t, source, "box\n[box, box]\n", true)
}

func TestRuntimeCompositeFormattingMutationAndBufferGrowth(t *testing.T) {
	producer := `struct Item{n:i64};items:Array Item:=[];impl Display for Item{fn to_string(self:Self)->String{if self.n==1_i64{other:=items[1]or{e=>raise e};other.n=9_i64;items.push(Item{n:5_i64});items[2]=Item{n:33_i64}};` + "`" + `${self.n}` + "`" + `}};fn prepare()->Array Item{items.push(Item{n:1_i64});items.push(Item{n:2_i64});items.push(Item{n:3_i64});items.push(Item{n:4_i64});items};fn count()->i64{items.len()as i64};fn capacity()->i64{items.capacity()as i64};fn third()->i64{value:=items[2]or{e=>raise e};value.n}`
	source := fmt.Sprintf(`fn main()->void{p:=dyn.def_package("format.runtime.mutation")or{e=>raise e};p.def(%q)or{e=>raise e};dynimport format.runtime.mutation.{count,capacity,third};print(p.eval("prepare()"));print(count());print(capacity());print(third())}`, producer)
	runScopedSource(t, source, "[1, 9, 3, 4]\n5\n8\n33\n", true)
}

func TestRuntimeCompositeFormattingPrivateCapturedFields(t *testing.T) {
	files := map[string]string{
		"contracts.able": `package contracts;interface Display for T{fn to_string(self:Self)->String};struct Box T{value:T};fn show<T:Display>(value:T)->void{h:=__able_channel_new(1);__able_channel_send(h,Box{value:value});dynimport format.private.inspect.{read};read(h);__able_channel_close(h)}`,
		"values.able":    `package values;struct Key{n:i64}`,
		"main.able":      `package main;import collisions.a.{run::a};import collisions.b.{run::b};fn main()->void{p:=dyn.def_package("format.private.inspect")or{e=>raise e};p.def("fn read(h:i64)->void{value:=__able_channel_receive(h);print(value);print(value.value);value match{case {value::field}=>print(field),case _=>print(\"miss\")}}")or{e=>raise e};a();b();a();b()}`,
	}
	for _, name := range []string{"a", "b"} {
		files[name+".able"] = "package " + name + ";" + `import collisions.contracts.{Display,show};import collisions.values.{Key};private impl Display for Key{fn to_string(self:Self)->String{"` + name + `"}};fn run()->void{show(Key{n:7_i64})}`
	}
	entry := writeReexportPackage(t, files)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "open_private_fields.jar")
	if err := os.WriteFile(jar, body, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "Box { value: a }\na\na\nBox { value: b }\nb\nb\nBox { value: a }\na\na\nBox { value: b }\nb\nb\n" {
		t.Fatalf("private fields: %q", got)
	}
}
