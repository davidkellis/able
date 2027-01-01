package graal

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

func TestDynamicRetainedNominalKeepsDeclarationIdentity(t *testing.T) {
	root := t.TempDir()
	metadata := func(body []byte, name string) []byte {
		t.Helper()
		archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range archive.File {
			if file.Name == name {
				stream, err := file.Open()
				if err != nil {
					t.Fatal(err)
				}
				defer stream.Close()
				value, err := io.ReadAll(stream)
				if err != nil {
					t.Fatal(err)
				}
				return value
			}
		}
		t.Fatalf("missing metadata %s", name)
		return nil
	}
	identity := func(body []byte) string {
		for _, line := range strings.Split(string(metadata(body, interfaceProofsPath)), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) == 4 && fields[0] == "C" && strings.HasSuffix(fields[1], "_Item") {
				return fields[2]
			}
		}
		t.Fatal("missing Item identity")
		return ""
	}
	compile := func(name, source, prior string) []byte {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		body, err := compileDynamicDefinition(path, path, prior)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	first := compile("first.able", "struct Item {value:i64}", "")
	prior := filepath.Join(root, "prior.txt")
	if err := os.WriteFile(prior, metadata(first, dynamicDeclarationsPath), 0600); err != nil {
		t.Fatal(err)
	}
	next := compile("next.able", "fn read(item:Item)->i64 {item.value}", prior)
	if identity(first) != identity(next) {
		t.Fatal("retained declaration acquired the merged unit identity")
	}
	replaced := compile("replacement.able", "struct Item {value:i64}", prior)
	if identity(first) == identity(replaced) {
		t.Fatal("a new nominal declaration inherited the preceding declaration identity")
	}
}

func TestDynamicDeclarationSnapshotUsesParsedRanges(t *testing.T) {
	source := "import sample.types.{Item::項目}\r\nprivate struct 箱 T {value:T}\r\n" + `type Alias T = 箱 T
private fn helper(x:i64)->i64 {x+1_i64}
methods 箱 T {
  ## fn echo(self:Self)->Self {self} is a comment, not the method.
  fn echo(self:Self)->Self {self}
  fn label(self:Self)->String {"fn echo(self:Self)->Self {self}"}
}
impl Error for Failure {
  fn message(self:Self)->String {"failed"}
  fn cause(self:Self)->?Error {nil}
}
struct Failure {}
fn main() {}
`
	p, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	state, immediate, err := collectDynamicDeclarations("original.able", []byte(source), module, nil)
	if err != nil || len(immediate) != 1 {
		t.Fatalf("collect: %v, immediate %v", err, immediate)
	}
	decoded, err := decodeDynamicDeclarations(encodeDynamicDeclarations(state))
	if err != nil || len(decoded.declarations) != len(state.declarations) {
		t.Fatalf("snapshot roundtrip: %v", err)
	}
	var rendered strings.Builder
	for _, record := range decoded.declarations {
		rendered.WriteString(record.source + "\n")
		if record.origin != "original.able" {
			t.Fatal("declaration origin changed")
		}
	}
	reparsed, err := p.ParseModule([]byte(rendered.String()))
	if err != nil {
		t.Fatalf("snapshot source: %v\n%s", err, rendered.String())
	}
	privateTypes, privateFunctions, methodCount := 0, 0, 0
	for _, node := range reparsed.Body {
		switch n := node.(type) {
		case *ast.StructDefinition:
			if n.IsPrivate {
				privateTypes++
			}
		case *ast.FunctionDefinition:
			if n.IsPrivate {
				privateFunctions++
			}
		case *ast.MethodsDefinition:
			methodCount += len(n.Definitions)
		}
	}
	if privateTypes != 1 || privateFunctions != 1 || methodCount != 2 || len(reparsed.Imports) != 1 {
		t.Fatalf("visibility/method preservation: %d %d %d", privateTypes, privateFunctions, methodCount)
	}
}

func TestDynamicPackageRetainsNominalDeclarationScope(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn condition()->bool {dynimport declarations.nominal.{fetch};fetch().value() match {case _:Error=>false,case _=>true}}
fn main() {
  p:=dyn.def_package("declarations.nominal") or {err=>raise err}
  p.def("struct Broken {};impl Error for Broken {fn message(self:Self)->String {\"returned\"};fn cause(self:Self)->?Error {nil}};fn fetch()->Future bool {spawn {true}}") or {err=>raise err}
  print(condition())
  p.def("fn fetch()->Future Broken {spawn {Broken {}}}") or {err=>raise err}
  print(condition())
  p.def("private fn helper(x:i64)->i64 {x+3_i64};struct Box T {value:T};type Item=Box i64;methods Box T {fn get(self:Self)->T {self.value}}") or {err=>raise err}
  p.def("fn read()->i64 {item:Item:=Box {value:helper(4_i64)};item.get()}") or {err=>raise err}
  dynimport declarations.nominal.{read}
  print(read())
  p.def("private fn helper(x:i64)->i64 {x+5_i64}") or {err=>raise err}
  print(read())
  p.def("methods Box T {fn other(self:Self)->T {self.value}};fn read()->i64 {item:Item:=Box {value:helper(8_i64)};item.get()+item.other()}") or {err=>raise err}
  print(read())
  p.def("fn read(") match {case _:Error=>print("parse error"),case _=>print("wrong")}
  print(read())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "retained_declarations.able", source)); got != "true\nfalse\n7\n9\n26\nparse error\n26\n" {
		t.Fatalf("retained dynamic scope: %q", got)
	}
}

func TestDynamicUnsupportedReplacementDoesNotKeepOldTarget(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn invoke()->i64 {dynimport declarations.replace.{read};read()}
fn main() {
  p:=dyn.def_package("declarations.replace") or {err=>raise err}
  p.def("fn read()->i64 {7_i64}") or {err=>raise err};print(invoke())
  p.def("fn read<T>()->i64 {9_i64}") or {err=>raise err}
  print(do {invoke();"wrong"} rescue {case _:Error=>"generic unavailable"})
  p.def("fn read()->i64 {11_i64}") or {err=>raise err};print(invoke())
  p.def("private fn read()->i64 {13_i64}") or {err=>raise err}
  print(do {invoke();"wrong"} rescue {case _:Error=>"private unavailable"})
  p.def("fn read()->i64 {17_i64}") or {err=>raise err};print(invoke())
  p.def("read:i64:=19_i64") or {err=>raise err}
  print(do {invoke();"wrong"} rescue {case _:Error=>"value unavailable"})
  p.def("fn read()->i64 {23_i64}") or {err=>raise err};print(invoke())
  p.def("struct read {}") or {err=>raise err}
  print(do {invoke();"wrong"} rescue {case _:Error=>"type unavailable"})
}`
	if got := runJar(t, graalJava(t), compileJar(t, "replacement_target.able", source)); got != "7\ngeneric unavailable\n11\nprivate unavailable\n17\nvalue unavailable\n23\ntype unavailable\n" {
		t.Fatalf("replacement publication: %q", got)
	}
}

func TestDynamicExtensionKeepsInitializedProgramState(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn main() {
  p:=dyn.def_package("declarations.state") or {err=>raise err}
  p.def("value:i64:=init();fn init()->i64 {print(\"initialized\");7_i64};fn bump()->i64 {value+=1_i64;value}") or {err=>raise err}
  dynimport declarations.state.{bump}
  print(bump())
  p.def("struct Item {value:i64}") or {err=>raise err}
  print(bump())
  p.def("## fn main() in a comment is not an entrypoint\nfn extra()->i64 {3_i64}") or {err=>raise err}
  print(bump())
}`
	if got := runJar(t, graalJava(t), compileJar(t, "retained_global_state.able", source)); got != "initialized\n8\n9\n10\n" {
		t.Fatalf("dynamic initialized state: %q", got)
	}
}

func TestDynamicSourceExtensionRetainsCrossFileNominals(t *testing.T) {
	entry := sourcePackageEntry(t, `dynimport sourced.api.{read}
fn main() {
  print(read())
  p:=dyn.package("sourced.api") or {err=>raise err}
  p.def("fn read()->i64 {item:Alias:=Box {value:helper(7_i64)};item.get()}") or {err=>raise err}
  print(read())
}`, map[string]string{
		"api.able":      "package api\nstruct Box T {value:T}\nprivate fn helper(n:i64)->i64 {n+3_i64}",
		"api_more.able": "package api\ntype Alias=Box i64\nmethods Box T {fn get(self:Self)->T {self.value}}\nfn read()->i64 {helper(2_i64)}",
	})
	runImplementationEntry(t, entry, "5\n10\n")
}
