package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var interfaceHeaderSources = map[string]string{
	"package.yml": "name: header_context\n",
	"contracts.able": `package contracts
interface Evidence for Self {fn evidence(self:Self)->bool}
struct Payload {id:i64}
impl Evidence for Payload {fn evidence(self:Self)->bool {true}}
interface Contract T for Self where T:Evidence {fn read(self:Self,value:T)->i64}`,
	"main.able": `package main
import header_context.contracts.{Contract,Payload}
struct Evidence {}
struct Reader {}
impl Contract Payload for Reader {fn read(self:Self,value:Payload)->i64 {value.id}}
fn main() {print(Reader {}.read(Payload {id:7_i64}))}`,
}

func interfaceHeaderEntry(t *testing.T, invalid bool) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range interfaceHeaderSources {
		if invalid && name == "main.able" {
			body = strings.Replace(body, "impl Contract Payload for Reader", "impl Contract i64 for Reader", 1)
			body = strings.Replace(body, "value:Payload", "value:i64", 1)
			body = strings.Replace(body, "{value.id}", "{value}", 1)
			body = strings.Replace(body, "Payload {id:7_i64}", "7_i64", 1)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	return filepath.Join(root, "main.able")
}

func TestInterfaceHeaderConstraintUsesDeclarationScope(t *testing.T) {
	body, err := compileFile(interfaceHeaderEntry(t, false))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "header.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\n" {
		t.Fatalf("interface header scope: %q", got)
	}
}

func TestInterfaceHeaderConstraintStillRejectsMissingProof(t *testing.T) {
	if _, err := compileFile(interfaceHeaderEntry(t, true)); err == nil {
		t.Fatal("an i64 argument satisfied the unrelated Evidence interface")
	}
}
