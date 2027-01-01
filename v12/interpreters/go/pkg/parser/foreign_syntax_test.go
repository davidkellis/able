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
		"fn f() { x ?? 1 }":                                 "a or { b }",
		"fn f() {\n  y := 1\n  y ?? 2\n}":                   "(line 4, column 5)",
		"fn f() { if a { 1 } else if b { 2 } else { 3 } }":  "`elsif`",
		"fn f() { let x = 1 }":                              "declared with",
		"fn f(a: i64): i64 { a }":                           "follows `->`",
		"fn f() { xs.map(n => n + 1) }":                     "in braces",
		"fn f() { x match { case { p: { a } } => 1 } }":     "without a colon: `p { ... }`",
		"fn f() { x match { case { p::{ a } } => 1 } }":     "without a colon: `field { ... }`",
		"fn f() { x match { case { p::nil } => 1 } }":       "after one colon",
		"fn f() { \"a\\0\" }":                               "written \\u{...}",
		"fn f() {\n  // text\n}":                            "starts with `##`",
		"fn f() { xs.sort { p => (p.a, -p.b) } }":           "no tuples",
		"fn f() { x := (1, g(2)) }":                         "no tuples",
		"fn f() { xs.map { { a, b } => a } }":               "takes names, not patterns",
		"fn f() { \"a ?? b\" + }":                           "near",
		"fn f() { x := 1__0 }":                              "between two digits",
		"fn f() { x := 0x_1 }":                              "between two digits",
		"fn f() { x := 1_i99 }":                             "`1_i99` is no number; there is no number type i99, the types are i8 to i128, u8 to u128, f32 and f64 (line 2, column 15)",
		"fn f() { x := 1_000u8 + 2_i64 }":                   "`1_000u8` is no number; a type is written after `_`: `1000_u8`",
		"fn f() { x := 1.5f32 }":                            "`1.5_f32`",
		"fn f() { x := [1, 0b102_u8] }":                     "`0b102_u8` is no number; `0b` is followed by the digits 0 and 1",
		"fn f() { x := 0o9 }":                               "digits 0 to 7",
		"fn f() { x := 0xfg }":                              "digits 0 to 9 and a to f",
		"fn f() { x := 100L }":                              "`100L` is no number (",
		"fn f() { a ^= 2 }":                                 "a = a ^ b",
		"fn f() {\n  [a, ...r, b] := xs else { return }\n}": "comes last",
		"fn f() {\n  [a, ...[b]] := xs else { return }\n}":  "unsupported rest pattern type",
		"fn f() { g(1, 2,) }":                               "no comma follows",
		"fn f() {\n  g(1,\n    2,\n  )\n}":                  "no comma follows",
		"fn f() {\n  x := 1\n  derive Eq for P\n}":          "package level",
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
	files, err := filepath.Glob("../../../../fixtures/exec/*/*.able")
	kernel, _ := filepath.Glob("../../../../kernel/src/*.able")
	if err != nil || len(files) == 0 || len(kernel) == 0 {
		t.Fatal("no sources", err)
	}
	for _, file := range append(files, kernel...) {
		if strings.Contains(file, "_diag/") {
			continue
		}
		first := strings.Contains(file, "/1") || strings.Contains(file, "kernel") // the forms are tried on these, numbers on all
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range bytes.Split(plainText(source), []byte("\n")) {
			if advice, _ := wrongNumber(line); advice != "" {
				t.Errorf("%s:%d: %s: %s", file, i+1, line, advice)
			}
			for _, form := range foreignForms {
				if first && form.pattern.Match(line) {
					t.Errorf("%s:%d: %s: %s", file, i+1, line, form.advice)
				}
			}
		}
	}
}
