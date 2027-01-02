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
		"fn f() { x ?? 1 }":                                                     "a or { b }",
		"fn f() {\n  y := 1\n  y ?? 2\n}":                                       "(line 4, column 5)",
		"fn compose(f, g) { x => f(g(x)) }":                                     "these braces are the body of the function",
		"fn f() { if a { 1 } else if b { 2 } else { 3 } }":                      "`elsif`",
		"fn f() { let x = 1 }":                                                  "declared with",
		"fn f(a: i64): i64 { a }":                                               "follows `->`",
		"fn f() { xs.map(n => n + 1) }":                                         "in braces",
		"fn f() { x match { case { p: { a } } => 1 } }":                         "without a colon: `p { ... }`",
		"fn f() { x match { case { p::{ a } } => 1 } }":                         "without a colon: `field { ... }`",
		"fn f() { x match { case { p::nil } => 1 } }":                           "after one colon",
		"fn f() { \"a\\0\" }":                                                   "written \\u{...}",
		"fn f() {\n  // text\n}":                                                "starts with `##`",
		"fn f() { xs.sort { p => (p.a, -p.b) } }":                               "no tuples",
		"fn f() { x := (1, g(2)) }":                                             "no tuples",
		"fn f() { print((1, 2)) }":                                              "no tuples",
		"fn f() {\n  (a, b) := g()\n}":                                          "no tuples",
		"fn f() {\n  (1, 2)\n}":                                                 "no tuples",
		"fn f() -> i32 { return (1, 2) }":                                       "no tuples",
		"fn f() { [(1, 2), (3, 4)] }":                                           "no tuples",
		"fn f() { for (k, v) in m { print(k) } }":                               "no tuples",
		"fn f() { xs.each { (k, v) => print(k) } }":                             "no tuples",
		"fn f() { x match { case (a, b) => 1 } }":                               "no tuples",
		"fn f(a: i64) -> i64, String { a }":                                     "no tuples: a function returns one value",
		"fn f(g: A -> B, x: C) -> i64, ?String { a }":                           "no tuples: a function returns one value",
		"fn f(a: i64) -> (i64, String) {\n  return a, b\n}":                     "no tuples: a function returns one value",
		"fn f() { y := if x == nil then 1 else 2 }":                             "stand in braces: `if a { b } else { c }`",
		"fn f() {\n  if x then\n    print(1)\n}":                                "stand in braces: `if a { b } else { c }`",
		"fn f() { xs.map { x -> x * 2 } }":                                      "has `=>` between",
		"fn f() { xs.fold(0) { a, b -> a + b } }":                               "has `=>` between",
		"fn f() {\n  y := x match {\n    1 => \"one\",\n    _ => \"b\"\n  }\n}": "starts with `case` (line 4",
		"fn f() {\n  x match {\n    ## first\n    n if n > 1 => 1,\n  }\n}":     "starts with `case`",
		"fn f() {\n  x match {\n    Circle { r } => r,\n  }\n}":                 "starts with `case`",
		"fn f() {\n  x match {\n    case 1 => 2,\n    2 => 3\n  }\n}":           "starts with `case`",
		"fn f() {\n  x match {\n    case 1 => 2,\n    n => 3\n  }\n}":           "starts with `case`",
		"fn f() { xs.map { { a, b } => a } }":                                   "takes names, not patterns",
		"fn f() { \"a ?? b\" + }":                                               "near",
		"fn f() { x := 1__0 }":                                                  "between two digits",
		"fn f() { x := 0x_1 }":                                                  "between two digits",
		"fn f() { x := 1_i99 }":                                                 "`1_i99` is not a number; there is no number type i99, the types are i8 to i128, u8 to u128, f32 and f64 (line 2, column 15)",
		"fn f() { x := 1_000u8 + 2_i64 }":                                       "`1_000u8` is not a number; a type is written after `_`: `1000_u8`",
		"fn f() { x := 1.5f32 }":                                                "`1.5_f32`",
		"fn f() { x := [1, 0b102_u8] }":                                         "`0b102_u8` is not a number; `0b` is followed by the digits 0 and 1",
		"fn f() { x := 0o9 }":                                                   "digits 0 to 7",
		"fn f() { x := 0xfg }":                                                  "digits 0 to 9 and a to f",
		"fn f() { x := 100L }":                                                  "`100L` is not a number (",
		"fn f() { a ^= 2 }":                                                     "a = a ^ b",
		"fn f() {\n  [a, ...r, b] := xs else { return }\n}":                     "comes last",
		"fn f() {\n  [a, ...[b]] := xs else { return }\n}":                      "unsupported rest pattern type",
		"fn f() { g(1, 2,) }":                                                   "no comma follows",
		"fn f() {\n  g(1,\n    2,\n  )\n}":                                      "no comma follows",
		"fn f() {\n  x := 1\n  derive Eq for P\n}":                              "package level",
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

// No correct line may look foreign. The lines of some fixtures and the kernel
// are tried; with ABLE_ALL_SOURCES=DIR:DIR those of every file below DIR that
// parses.
func TestCorrectCodeIsNotForeign(t *testing.T) {
	files, err := filepath.Glob("../../../../fixtures/exec/1*/*.able")
	kernel, _ := filepath.Glob("../../../../kernel/src/*.able")
	if err != nil || len(files) == 0 || len(kernel) == 0 {
		t.Fatal("no sources", err)
	}
	files = append(files, kernel...)
	for _, root := range filepath.SplitList(os.Getenv("ABLE_ALL_SOURCES")) {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err == nil && filepath.Ext(path) == ".able" {
				files = append(files, path)
			}
			return nil
		})
	}
	tried := 0
	for _, file := range files {
		if strings.Contains(file, "_diag/") {
			continue
		}
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		parser, err := NewModuleParser()
		if err != nil {
			t.Fatal(err)
		}
		_, err = parser.ParseModule(source)
		parser.Close()
		if err != nil {
			continue // a fixture of a syntax error
		}
		tried++
		plain := plainText(source)
		for start := 0; start < len(plain); {
			if advice, at := foreignLine(plain, uint(start)); advice != "" {
				line, _, _ := bytes.Cut(source[start:], []byte("\n"))
				t.Errorf("%s:%d: %s: %s", file, 1+bytes.Count(source[:at], []byte("\n")), line, advice)
			}
			next := bytes.IndexByte(plain[start:], '\n')
			if next < 0 {
				break
			}
			start += next + 1
		}
	}
	t.Logf("%d files", tried)
}
