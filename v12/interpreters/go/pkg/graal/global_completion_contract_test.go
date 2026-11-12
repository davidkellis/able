package graal

import (
	"path/filepath"
	"testing"
)

func TestGlobalCompletionContractsStrictSingleCarrier(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_36_global_completion_contracts", "main.able")
	jar := filepath.Join(t.TempDir(), "completion.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict global completion rejected: %d", code)
	}
	runSingleCarrierJar(t, "global_completion", jar, "print\ntrue\nor\n0\nbang\nafter print\ntrue\n0\nafter flush\ntrue\n0\nafter yield\n")
}
