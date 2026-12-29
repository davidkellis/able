package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const primitiveStringProvider = `package string
struct String {utf8:Array u8,utf8_len:i32}
methods String {
 fn empty()->String {String {utf8:Array.with_capacity(0),utf8_len:0}}
 fn from_bytes(bytes:Array u8)->String {String {utf8_len:bytes.len(),utf8:bytes}}
 fn is_empty(self:Self)->bool {self.utf8_len==0}
}`

func primitiveStringEntry(t *testing.T, provider, source string) string {
	t.Helper()
	root := t.TempDir()
	library := filepath.Join(root, "stdlib")
	home := filepath.Join(root, "home")
	application := filepath.Join(root, "app")
	for _, directory := range []string{filepath.Join(library, "src", "text"), home, application} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{
		filepath.Join(library, "package.yml"):                "name: able\nversion: 0.1.0\n",
		filepath.Join(library, "src", "text", "string.able"): provider,
		filepath.Join(home, "overrides.yml"):                 "https://github.com/davidkellis/able-stdlib.git: " + library + "\n",
		filepath.Join(application, "package.yml"):            "name: string_boundary_tests\n",
		filepath.Join(application, "main.able"):              source,
	} {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_HOME", home)
	t.Setenv("ABLE_STDLIB_ROOT", "")
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	return filepath.Join(application, "main.able")
}

func TestCanonicalStringDeclarationUsesPrimitiveIdentity(t *testing.T) {
	source := `package main
import able.text.string.{String::Text}
fn echo<T>(value:T)->T {value}
fn bytes()->Array u8 {print("bytes");[97_u8,195_u8,169_u8]}
fn size()->i32 {print("size");3}
fn prefix(n:i64,text:String)->String {text}
fn main() {
 text:Text:=Text {utf8_len:size(),utf8:bytes()};print(echo(text));print(text.is_empty())
 print(Text.empty().is_empty());print(prefix(7_i64,Text {utf8:[120_u8],utf8_len:1}))
 original:=[97_u8];snapshot:=Text.from_bytes(original);original[0]=122_u8;print(snapshot)
 print("literal" match {case _:Text=>"same type",case _=>"different"})
}`
	entry := primitiveStringEntry(t, primitiveStringProvider, source)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "string.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "size\nbytes\naé\nfalse\ntrue\nx\na\nsame type\n" {
		t.Fatalf("primitive String identity: %q", got)
	}
}

func TestCanonicalStringRepresentationRejectsInvalidABI(t *testing.T) {
	for _, provider := range []string{
		"package string\nstruct String {utf8:Array i64,utf8_len:i32}",
		"package string\nstruct String {utf8:Array u8,utf8_len:i64}",
		"package string\nstruct String {utf8:Array u8,utf8_len:i32,extra:bool}",
	} {
		entry := primitiveStringEntry(t, provider, "import able.text.string.*\nfn main() {}")
		if _, err := compileFile(entry); err == nil || !strings.Contains(err.Error(), "primitive String representation") {
			t.Fatalf("invalid primitive ABI accepted: %v", err)
		}
	}
}

// Update entries evaluate in source order (spec 4.5.2).
func TestPrimitiveStringFieldsAndFunctionalUpdatesCopyBytes(t *testing.T) {
	source := `import able.text.string.{String::Text}
fn source(label:String,value:Text)->Text {print(label);value}
fn replacement()->Array u8 {print("field");[120_u8,121_u8]}
fn earlier(n:i64,value:Text)->Text {value}
fn main() {
 original:Text:="ab";bytes:=original.utf8;bytes[0]=122_u8;print(original)
 changed:=Text {...source("first", "ab"),...source("last","cd"),utf8:replacement()}
 print(changed);print(original);print(earlier(7_i64,Text {...changed}))
 Text {...original,utf8_len:1} rescue {case _:Error=>print("invalid length")}
}`
	entry := primitiveStringEntry(t, primitiveStringProvider, source)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "updated-string.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "ab\nfirst\nlast\nfield\nxy\nab\nxy\ninvalid length\n" {
		t.Fatalf("primitive String fields/updates: %q", got)
	}
}

func TestUnrelatedStringStructKeepsNominalRepresentation(t *testing.T) {
	source := `struct String {bytes:Array u8,len_bytes:i32}
fn main() {value:=String {bytes:[97_u8],len_bytes:7};print(value.len_bytes);print(value.bytes[0])}`
	if got := runJar(t, graalJava(t), compileJar(t, "nominal_string.able", source)); got != "7\n97\n" {
		t.Fatalf("unrelated nominal String: %q", got)
	}
	if _, err := compileSource("nominal_string_bridge.able", []byte(source+` fn invalid(value:bool) {__able_String_from_builtin(String {bytes:[],len_bytes:0})}`)); err == nil {
		t.Fatal("unrelated String struct acquired primitive bridge compatibility")
	}
}

func TestPrimitiveStringRepresentationFailuresAreCatchable(t *testing.T) {
	source := `package main
import able.text.string.{String::Text}
fn main() {
 Text {utf8:[128_u8],utf8_len:1} rescue {case _:Error=>print("invalid UTF-8")}
 Text {utf8:[97_u8],utf8_len:2} rescue {case _:Error=>print("invalid length")}
}`
	entry := primitiveStringEntry(t, primitiveStringProvider, source)
	body, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "invalid_string.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "invalid UTF-8\ninvalid length\n" {
		t.Fatalf("String construction failures: %q", got)
	}
}

func TestHistoricalStringTypeAliasUsesPrimitiveIdentity(t *testing.T) {
	source := `fn legacy(value:string)->String {value};fn main() {print(legacy("text"))}`
	if got := runJar(t, graalJava(t), compileJar(t, "historical_string_alias.able", source)); got != "text\n" {
		t.Fatalf("historical string alias: %q", got)
	}
}
