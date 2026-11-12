package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericInterfaceNominalResultsUseDeclarationPackage(t *testing.T) {
	for name, want := range map[string]string{
		"10_04_interface_dispatch_defaults_generics": "desc:Quill\ntoken tok alpha\ntoken tok 42\n",
		"10_15_interface_default_generic_method":     "tag L alpha\ntag L 7\n",
		"10_28_protocol_contexts":                    "wrap\nhello\ndefs\n9\nclient9\nrhs\nreceiver\nkey\n12\n13\n15\ntrue\n97\n17\n",
	} {
		t.Run(name, func(t *testing.T) {
			entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", name, "main.able")
			body, err := compileFile(entry)
			if err != nil {
				t.Fatal(err)
			}
			jar := filepath.Join(t.TempDir(), "signature.jar")
			if err := os.WriteFile(jar, body, 0600); err != nil {
				t.Fatal(err)
			}
			if got := runJar(t, graalJava(t), jar); got != want {
				t.Fatalf("generic nominal result: %q", got)
			}
		})
	}
}

func TestGenericMethodConstraintUsesCallerPrivateImplementation(t *testing.T) {
	fixture := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "10_28_protocol_contexts")
	directory := t.TempDir()
	for _, name := range []string{"package.yml", "defs.able", "impls.able", "main.able"} {
		body, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		if name == "main.able" {
			text := string(body)
			if !strings.Contains(text, "impl Shown for Client") || strings.Contains(text, "private impl Shown for Client") {
				t.Fatal("shared proof setup changed")
			}
			body = []byte(strings.Replace(text, "impl Shown for Client", "private impl Shown for Client", 1))
		}
		if err := os.WriteFile(filepath.Join(directory, name), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	body, err := compileFile(filepath.Join(directory, "main.able"))
	if err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "private-proof.jar")
	if err := os.WriteFile(jar, body, 0600); err != nil {
		t.Fatal(err)
	}
	want := "wrap\nhello\ndefs\n9\nclient9\nrhs\nreceiver\nkey\n12\n13\n15\ntrue\n97\n17\n"
	if got := runJar(t, graalJava(t), jar); got != want {
		t.Fatalf("private caller proof: %q", got)
	}
}
