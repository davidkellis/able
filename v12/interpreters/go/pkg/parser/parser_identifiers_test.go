package parser

import (
	"fmt"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseSpawnPreservesWholeIdentifier(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, name := range []string{"looped", "looping", "loop1", "spawned", "awaited", "returning", "λ", "Ⅷ", "値१", "𐐀"} {
		t.Run(name, func(t *testing.T) {
			source := fmt.Sprintf("fn %s(κόσμος:i64)->i64 {κόσμος}\nhandle:=spawn %s(2)", name, name)
			module, err := p.ParseModule([]byte(source))
			if err != nil {
				t.Fatalf("identifier %q: %v", name, err)
			}
			definitions, calls, references := 0, 0, 0
			ast.Walk(module, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FunctionDefinition:
					if n.ID.Name != name {
						t.Fatalf("definition name %q, want %q", n.ID.Name, name)
					}
					definitions++
				case *ast.SpawnExpression:
					call, ok := n.Expression.(*ast.FunctionCall)
					if !ok {
						t.Fatalf("spawn body %T", n.Expression)
					}
					id, ok := call.Callee.(*ast.Identifier)
					if !ok || id.Name != name {
						t.Fatalf("spawn callee %#v, want %q", call.Callee, name)
					}
					calls++
				case *ast.Identifier:
					if n.Name == "κόσμος" {
						references++
					}
				}
				return true
			})
			if definitions != 1 || calls != 1 || references < 2 {
				t.Fatalf("definition/call/parameter identity counts: %d/%d/%d", definitions, calls, references)
			}
		})
	}
}

func TestReservedKeywordsCannotNameFunctions(t *testing.T) {
	t.Skip("pending §6.9 keyword ban versus specified Regex.match and canonical process.spawn APIs")
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, keyword := range []string{"fn", "struct", "union", "interface", "impl", "methods", "type", "package", "import", "dynimport", "extern", "prelude", "private", "Self", "do", "return", "if", "elsif", "else", "or", "while", "loop", "for", "in", "match", "case", "as", "breakpoint", "break", "continue", "raise", "rescue", "ensure", "rethrow", "spawn", "await", "nil", "void", "true", "false", "where"} {
		if _, err := p.ParseModule([]byte("fn " + keyword + "(n:i64)->i64 {n}")); err == nil {
			t.Errorf("reserved keyword %q accepted as a function name", keyword)
		}
	}
}

func TestIdentifierRejectsInitialDigitAndCombiningMarks(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, name := range []string{"१value", "a\u0301", "😀"} {
		if _, err := p.ParseModule([]byte("fn " + name + "()->i64 {1}")); err == nil {
			t.Errorf("invalid identifier %q accepted", name)
		}
	}
}
