package graal

import (
	"path/filepath"
	"testing"
)

func TestGenericInterfaceResultContextSharedFixture(t *testing.T) {
	entry := filepath.Join("..", "..", "..", "..", "fixtures", "exec", "07_16_interface_method_result_context", "main.able")
	runImplementationEntry(t, entry, "0\n0\n255\n255\n")
}
