package typechecker

import (
	"fmt"
	"slices"
	"strings"
)

// packageHint says how to reach a name that is not in scope but that a package
// imported as a whole has: `HashSet` after `import able.std`.
func packageHint(env *Environment, name string) string {
	if env == nil || name == "" {
		return ""
	}
	var forms []string
	env.ForEach(func(alias string, typ Type) {
		if pkg, ok := typ.(PackageType); ok && pkg.Symbols[name] != nil && pkg.Package != "" {
			forms = append(forms, fmt.Sprintf("`%s.%s`, or import it with `import %s.{%s}`", alias, name, pkg.Package, name))
		}
	})
	if len(forms) == 0 || len(forms) > 2 {
		return ""
	}
	slices.Sort(forms)
	return "; write " + strings.Join(forms, ", or ")
}

// foreignWords are words of other languages that Able reads as names.
var foreignWords = map[string]string{
	"null": "the absent value is `nil`", "None": "the absent value is `nil`", "undefined": "the absent value is `nil`",
	"True": "write `true`", "False": "write `false`", "this": "the receiver is the first parameter, `self`",
	"def": "a function is declared with `fn`", "func": "a function is declared with `fn`",
	"function": "a function is declared with `fn`", "fun": "a function is declared with `fn`",
	"class": "a type is declared with `struct`, its methods stand in `methods Name { ... }`",
	"enum":  "write `union Name = A | B`, each member a type of its own",
	"trait": "an interface is declared `interface Name for Self { ... }`", "protocol": "an interface is declared `interface Name for Self { ... }`",
	"pub": "a declaration is public unless `private` stands before it", "public": "a declaration is public unless `private` stands before it",
	"export": "a declaration is public unless `private` stands before it",
	"until":  "write `while !condition { ... }`", "unless": "write `if !condition { ... }`",
	"pass": "an empty block is `{ }`",
}

// foreignWord explains such a word, unless the program declares it.
func foreignWord(name string) string {
	if advice := foreignWords[name]; advice != "" {
		return "; " + advice
	}
	return ""
}

func undefinedIdentifierMessage(env *Environment, name string) string {
	return fmt.Sprintf("typechecker: undefined identifier '%s'", name) + packageHint(env, name) + foreignWord(name)
}
