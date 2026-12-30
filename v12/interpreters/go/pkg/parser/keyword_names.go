package parser

import (
	"regexp"
	"strings"
)

// reservedWords are the keywords that cannot name a variable, parameter or
// field (spec 2).
var reservedWords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`fn struct union interface impl derive methods type package import dynimport
		using extern prelude private Self do return if elsif else or while for in match case as breakpoint break
		raise rescue ensure rethrow spawn nil void true false`) {
		reservedWords[word] = true
	}
}

// A word before `:`, `:=` or a single `=`.
var namedWord = regexp.MustCompile(`(?:^|[\s({,\[|])([A-Za-z_]\w*)\s*(?::|=(?:[^=>~]|$))`)

// keywordName finds a keyword in the position of a name in text the parser
// could not read (`type: String`).
func keywordName(text string) string {
	if match := namedWord.FindStringSubmatch(text); match != nil && reservedWords[match[1]] {
		return match[1]
	}
	return ""
}
