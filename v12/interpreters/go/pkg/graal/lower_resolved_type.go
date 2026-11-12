package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var resolvedTypes map[string]valType

// Generated lambda annotations retain the resolved nominal identity instead
// of re-resolving a source spelling in another lexical or package scope. The
// synthetic name contains '$', which source type identifiers cannot contain.
func resolvedTypeExpression(typ valType) (ast.TypeExpression, bool) {
	if typ.kind == kindNever || typ.class == "" && dictionarySpecKey(typ) == "" {
		return nil, false
	}
	sum := sha256.Sum256([]byte(typeIdentity(typ) + dictionarySpecKey(typ)))
	name := fmt.Sprintf("$resolved$%x", sum[:])
	if resolvedTypes == nil {
		resolvedTypes = map[string]valType{}
	}
	resolvedTypes[name] = typ
	return ast.Ty(name), true
}
