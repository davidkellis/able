package main

import "testing"

func TestParseSemanticBytecodeExecMode(t *testing.T) {
	mode, remaining, err := parseExecMode([]string{
		"--exec-mode=semantic-bytecode",
		"run",
		"main.able",
	})
	if err != nil {
		t.Fatal(err)
	}
	if mode != interpreterSemantic {
		t.Fatalf("mode = %q, want %q", mode, interpreterSemantic)
	}
	if len(remaining) != 2 || remaining[0] != "run" || remaining[1] != "main.able" {
		t.Fatalf("remaining = %q", remaining)
	}
}
