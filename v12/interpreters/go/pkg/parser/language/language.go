package language

// #cgo CFLAGS: -std=c11 -fPIC
// #include "../../../../../parser/tree-sitter-able/src/parser.c"
// #if __has_include("../../../../../parser/tree-sitter-able/src/scanner.c")
// #include "../../../../../parser/tree-sitter-able/src/scanner.c"
// #endif
import "C"

import (
	sitter "github.com/tree-sitter/go-tree-sitter"
	"unsafe"
)

// generatedGrammarRevision deliberately changes whenever the checked-in
// tree-sitter assets regenerate. Go's cgo cache does not track the parser.c
// and scanner.c included above, so this source-level stamp forces ordinary Go builds to
// relink the language with the matching generated grammar.
const generatedGrammarRevision = "sha256:737070311397f3701385c8fe471d03657da6d365a44281355a9e61a8dc894f1f"

// Able returns the tree-sitter language for Able v12.
func Able() *sitter.Language {
	return sitter.NewLanguage(unsafe.Pointer(C.tree_sitter_able()))
}
