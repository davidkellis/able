package graal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFutureUFCSInStrictSourceAndSingleCarrier(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "12_34_future_ufcs", "main.able")
	if _, err := os.Stat(entry); err != nil {
		t.Fatal(err)
	}
	jar := filepath.Join(t.TempDir(), "future_ufcs.jar")
	if code := Run([]string{"-typecheck", "strict", "-o", jar, entry}); code != 0 {
		t.Fatalf("strict Future UFCS rejected: exit %d", code)
	}
	runSingleCarrierJar(t, "future_ufcs", jar, "true\ntrue\n7\n7\ntrue\n")
}
