package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageDeclarationAcrossLongSourceLines(t *testing.T) {
	for _, row := range []struct {
		name, source, want string
	}{
		{"long_comment", "##" + strings.Repeat("🌍", 40000) + "\npackage sample\n", "sample"},
		{"long_body", "fn main(){s:=\"" + strings.Repeat("x", 200000) + "\"}", ""},
		{"eof", "##" + strings.Repeat("x", 90000) + "\r\nprivate package sample;", "sample"},
		{"same_line_body", `package sample;struct Box{value:i32};fn read(b:Box)->i32{b.value}`, "sample"},
		{"body_string", `package sample;fn text()->String{"other.package"}`, "sample"},
		{"empty", "", ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.able")
			if err := os.WriteFile(path, []byte(row.source), 0o600); err != nil {
				t.Fatal(err)
			}
			parts, err := scanPackageDeclaration(path)
			if err != nil || strings.Join(parts, ".") != row.want {
				t.Fatalf("package = %v, %v; want %q", parts, err, row.want)
			}
		})
	}
}
