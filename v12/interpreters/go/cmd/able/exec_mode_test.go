package main

import (
	"strings"
	"testing"
)

func TestParseArchivedSemanticBytecodeExecMode(t *testing.T) {
	_, _, err := parseExecMode([]string{
		"--exec-mode=semantic-bytecode",
		"run",
		"main.able",
	})
	if err == nil || !strings.Contains(err.Error(), "v12/archive/semantic-bytecode") {
		t.Fatalf("expected an archival diagnostic, got %v", err)
	}
}
