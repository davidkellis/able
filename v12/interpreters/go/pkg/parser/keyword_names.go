package parser

import (
	"regexp"
	"strings"
)

// reservedWords are the keywords that cannot name a variable, parameter or
// field (spec 2).
var reservedWords = wordSet(`fn struct union interface impl derive methods type package import dynimport
	using extern prelude private Self do return if elsif else or while for in match case as breakpoint break
	raise rescue ensure rethrow spawn nil void true false`)

func wordSet(text string) map[string]bool {
	words := map[string]bool{}
	for _, word := range strings.Fields(text) {
		words[word] = true
	}
	return words
}

// A word before `:`, `:=` or a single `=`.
var namedWord = regexp.MustCompile(`(?:^|[\s({,\[|])([A-Za-z_]\w*)\s*(?::|=(?:[^=>~]|$))`)

var quotedText = regexp.MustCompile(`"[^"]*"|\x60[^\x60]*\x60`)

// keywordName finds a keyword in the position of a name in text the parser
// could not read (`type: String`, `a := A { x: 1, type: 2 }`).
func keywordName(text string) string {
	for i, match := range namedWord.FindAllStringSubmatch(quotedText.ReplaceAllString(text, `""`), -1) {
		word := match[1]
		// After another name these are its type: `x: nil = f()`.
		isType := i > 0 && (word == "nil" || word == "void" || word == "Self")
		if reservedWords[word] && !isType {
			return word
		}
	}
	return ""
}
