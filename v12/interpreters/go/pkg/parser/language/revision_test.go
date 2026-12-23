package language

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestGeneratedGrammarRevisionMatchesParser(t *testing.T) {
	var body []byte
	for _, name := range []string{"parser.c", "scanner.c"} {
		part, err := os.ReadFile("../../../../../parser/tree-sitter-able/src/" + name)
		if err != nil {
			t.Fatal(err)
		}
		body = append(body, part...)
	}
	want := fmt.Sprintf("sha256:%x", sha256.Sum256(body))
	if generatedGrammarRevision != want {
		t.Fatalf("update the cgo revision after regenerating parser.c: got %q, want %q", generatedGrammarRevision, want)
	}
}
