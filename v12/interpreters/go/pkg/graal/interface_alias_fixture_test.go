package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterfaceAliasDefinitionScopeFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_22_interface_alias_definition_scopes", "main.able")
	jar, err := compileFile(entry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "aliases.jar")
	if err := os.WriteFile(path, jar, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := runJar(t, graalJava(t), path); got != "7\n7\n17\ntrue\nfalse\nitem\n" {
		t.Fatalf("interface alias definition scope: %q", got)
	}
}
