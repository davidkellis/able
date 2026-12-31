package parser

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestForeignSyntaxIsExplained(t *testing.T) {
	for source, want := range map[string]string{
		"fn f() { x ?? 1 }":                                "a or { b }",
		"fn f() {\n  y := 1\n  y ?? 2\n}":                  "(line 4, column 5)",
		"fn f() { if a { 1 } else if b { 2 } else { 3 } }": "`elsif`",
		"fn f() { let x = 1 }":                             "declared with",
		"fn f(a: i64): i64 { a }":                          "follows `->`",
		"fn f() { xs.map(n => n + 1) }":                    "in braces",
		"fn f() { x match { case { p: { a } } => 1 } }":    "without a colon: `p { ... }`",
		"fn f() { x match { case { p::{ a } } => 1 } }":    "without a colon: `field { ... }`",
		"fn f() { x match { case { p::nil } => 1 } }":      "after one colon",
		"fn f() { \"a\\0\" }":                              "written \\u{...}",
		"fn f() {\n  // text\n}":                           "starts with `##`",
		"fn f() { xs.sort { p => (p.a, -p.b) } }":          "no tuples",
		"fn f() { x := (1, g(2)) }":                        "no tuples",
		"fn f() { xs.map { { a, b } => a } }":              "takes names, not patterns",
		"fn f() { \"a ?? b\" + }":                          "near",
	} {
		parser, err := NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		_, err = parser.ParseModule([]byte("package main\n" + source))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", source, err, want)
		}
	}
}

// No correct line may look foreign.
func TestCorrectCodeIsNotForeign(t *testing.T) {
	files, err := filepath.Glob("../../../../fixtures/exec/1*/*.able")
	kernel, _ := filepath.Glob("../../../../kernel/src/*.able")
	if err != nil || len(files) == 0 || len(kernel) == 0 {
		t.Fatal("no sources", err)
	}
	for _, file := range append(files, kernel...) {
		if strings.Contains(file, "_diag/") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range bytes.Split(plainText(source), []byte("\n")) {
			for _, form := range foreignForms {
				if form.pattern.Match(line) {
					t.Errorf("%s:%d: %s: %s", file, i+1, line, form.advice)
				}
			}
		}
	}
}
