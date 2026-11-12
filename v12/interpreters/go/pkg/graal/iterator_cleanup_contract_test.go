package graal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIteratorCleanupFailureAndCompletionContract(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "06_07_iterator_cleanup_errors", "main.able")
	jar := filepath.Join(t.TempDir(), "cleanup.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, path}); code != 0 {
		t.Fatalf("strict iterator contract rejected: %d", code)
	}
	want := "117\n117\n117\n117\n1117\n1123\n7\nyield resumed\n1\n17\ntrue\nnil\n8\n"
	got := runJar(t, graalJava(t), jar)
	if strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Fatalf("cleanup contract: %q, want %q", got, want)
	}
}

func TestNominalIteratorRetainsRenamedProtocolForStrictSource(t *testing.T) {
	source := `import able.core.iteration.{Iterator::Walk,IteratorEnd}
 struct Cursor{index:i32}
 impl Walk i32 for Cursor {
  fn next(self:Self)->i32|IteratorEnd{self.index+=1;if self.index==1{7}else{IteratorEnd{}}}
  fn close(self:Self)->void{print("closed")}
 }
 fn main()->void{for value in Cursor{index:0}{print(value)}}`
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.able")
	jar := filepath.Join(dir, "alias.jar")
	if err := os.WriteFile(entry, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict nominal protocol alias rejected: %d", code)
	}
	if got := runJar(t, graalJava(t), jar); got != "7\nclosed\n" {
		t.Fatalf("alias iteration: %q", got)
	}
}
