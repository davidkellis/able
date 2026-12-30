package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestForeignErrorRetainsOriginalPrivateState(t *testing.T) {
	source := `count:i64:=0_i64
struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{count+=1_i64;"original"};fn cause(self:Self)->?Error{nil}}
fn main()->void{
 dynimport able.collections.array.{set}
 issue:=Problem{code:17_i64};items:Array Error:=[issue]
 print(set(items,0,issue)==void)
 saved:Error:=items.get(0)or{e=>e}
 print(saved.message());print(count);issue.code=23_i64
 print(saved match{case p:Problem=>p.code,case _=>0_i64})
 print(saved.message());print(count)
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "true\noriginal\n1\n23\noriginal\n2\n")
}

func TestForeignErrorRetainsDynamicGenerations(t *testing.T) {
	source := `fn main()->void{
 p:=dyn.def_package("error.generations")or{e=>raise e}
 p.def("struct Problem{code:i64};impl Error for Problem{fn message(self:Self)->String{\"old\"};fn cause(self:Self)->?Error{nil}};fn make()->Problem{Problem{code:7_i64}}")or{e=>raise e}
 dynimport error.generations.{make}
 old:=make()
 p.def("impl Error for Problem{fn message(self:Self)->String{\"new\"};fn cause(self:Self)->?Error{nil}}")or{e=>raise e}
 newer:=make()
 dynimport able.collections.array.{set}
 items:Array Error:=[];items.push(old)
 set(items,0,old)or{e=>raise e};a:Error:=items.get(0)or{e=>e};print(a.message())
 set(items,0,newer)or{e=>raise e};b:Error:=items.get(0)or{e=>e};print(b.message())
 set(items,0,old)or{e=>raise e};c:Error:=items.get(0)or{e=>e};print(c.message())
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "old\nnew\nold\n")
}

func TestForeignErrorRetainsNestedPayload(t *testing.T) {
	source := `struct Detail{code:i64}
struct Problem{detail:Detail}
impl Error for Problem{fn message(self:Self)->String{"nested"};fn cause(self:Self)->?Error{nil}}
fn main()->void{
 dynimport able.collections.array.{set}
 detail:=Detail{code:17_i64};issue:=Problem{detail};items:Array Error:=[issue]
 set(items,0,issue)or{e=>raise e};detail.code=23_i64
 saved:Error:=items.get(0)or{e=>e};print(saved.message())
 print(saved match{case p:Problem=>p.detail.code,case _=>0_i64})
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "nested\n23\n")
}

func TestForeignErrorRetainsPayloadCapabilities(t *testing.T) {
	source := `hits:i64:=0_i64
interface View{fn score(self:Self)->i64}
struct Detail{code:i64}
impl View for Detail{fn score(self:Self)->i64{hits+=1_i64;self.code}}
struct Problem{detail:Detail}
impl Error for Problem{fn message(self:Self)->String{self.detail.score();"scored"};fn cause(self:Self)->?Error{nil}}
fn main()->void{
 dynimport able.collections.array.{set}
 detail:=Detail{code:17_i64};issue:=Problem{detail};items:Array Error:=[issue]
 set(items,0,issue)or{e=>raise e};detail.code=23_i64
 saved:Error:=items.get(0)or{e=>e};print(saved.message());print(hits)
 print(saved match{case p:Problem=>p.detail.code,case _=>0_i64})
}`
	runImplementationEntry(t, sourcePackageEntry(t, source, map[string]string{}), "scored\n1\n23\n")
}

func TestForeignErrorReferenceRejectsChangedImage(t *testing.T) {
	source := `struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{"original"};fn cause(self:Self)->?Error{nil}}
fn main()->void{
 dynimport able.collections.array.{set}
 issue:=Problem{code:7_i64};items:Array Error:=[issue]
 set(items,0,issue);print("UNVERIFIED_ACCEPTED")
}`
	entry := sourcePackageEntry(t, source, map[string]string{})
	compiler := os.Getenv("ABLEGRAAL")
	wrapper := filepath.Join(t.TempDir(), "compiler")
	program := `#!/usr/bin/env python3
from pathlib import Path
import subprocess,sys,zipfile
status=subprocess.run([` + strconv.Quote(compiler) + `,*sys.argv[1:]]).returncode
if status:raise SystemExit(status)
jar=Path(sys.argv[sys.argv.index('-o')+1])
with zipfile.ZipFile(jar)as source:contents={name:source.read(name)for name in source.namelist()}
key='META-INF/able-jvm-interface-proofs'
text=contents[key].decode();rows=text.splitlines();changed=False
for index,row in enumerate(rows):
 if row.startswith('E\t'):
  fields=row.split('\t');fields[3]='0'*64;rows[index]='\t'.join(fields);changed=True
if changed:
 contents[key]=('\n'.join(rows)+'\n').encode();replacement=jar.with_suffix('.rewritten.jar')
 with zipfile.ZipFile(replacement,'w',zipfile.ZIP_DEFLATED)as target:
  for name,body in contents.items():target.writestr(name,body)
 replacement.replace(jar)
`
	if err := os.WriteFile(wrapper, []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ABLEGRAAL", wrapper)
	t.Setenv("ABLE_GRAAL_SERVE", "off") // the wrapper rewrites what one compilation wrote
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "wrong-image.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, graalJava(t), "-jar", jar).CombinedOutput()
	if err == nil || strings.Contains(string(output), "UNVERIFIED_ACCEPTED") || !strings.Contains(string(output), "dynamic specialization failed") {
		t.Fatalf("invalid original image boundary: %v\n%s", err, output)
	}
}
