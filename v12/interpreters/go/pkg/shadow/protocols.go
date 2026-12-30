package shadow

import "able/interpreter-go/pkg/ast"

// protocol is the shape of an interface that syntax uses: its number of type
// parameters (-1 where only the methods matter) and, for each method a repetition must
// declare, the number of value parameters with the receiver (-1 for any).
// These are the methods without a default, and Error's cause.
type protocol struct {
	arity   int
	methods map[string]int
}

// protocols are the operator and language interfaces of §14.1. The kernel's
// are compared with its source by TestProtocolsMatchTheKernel.
var protocols = map[string]protocol{
	"Error":      {0, map[string]int{"message": 1, "cause": 1}},
	"Iterator":   {1, map[string]int{"next": 1}},
	"Iterable":   {1, map[string]int{}},
	"Extend":     {1, map[string]int{"extend": 2}},
	"Display":    {0, map[string]int{"to_string": 1}},
	"Clone":      {0, map[string]int{"clone": 1}},
	"Default":    {0, map[string]int{"default": 0}},
	"PartialEq":  {1, map[string]int{"eq": 2}},
	"Eq":         {0, map[string]int{"eq": 2}},
	"PartialOrd": {1, map[string]int{"partial_cmp": 2}},
	"Ord":        {0, map[string]int{"cmp": 2}},
	"Hasher":     {0, map[string]int{"finish": 1, "write_u8": 2}},
	"Hash":       {0, map[string]int{"hash": 2}},
	"Awaitable":  {1, map[string]int{"is_ready": 1, "register": 2, "commit": 1}},
	"Add":        {2, map[string]int{"add": 2}},
	"Sub":        {2, map[string]int{"sub": 2}},
	"Mul":        {2, map[string]int{"mul": 2}},
	"Div":        {2, map[string]int{"div": 2}},
	"Rem":        {2, map[string]int{"rem": 2}},
	"BitAnd":     {2, map[string]int{"bit_and": 2}},
	"BitOr":      {2, map[string]int{"bit_or": 2}},
	"BitXor":     {2, map[string]int{"bit_xor": 2}},
	"Shl":        {2, map[string]int{"shl": 2}},
	"Shr":        {2, map[string]int{"shr": 2}},
	"Neg":        {1, map[string]int{"neg": 1}},
	"Not":        {1, map[string]int{"not": 1}},
	"Numeric":    {0, map[string]int{"zero": 0, "one": 0}},
	"Apply":      {-1, map[string]int{"apply": -1}},
	"Index":      {-1, map[string]int{"get": 2}},
	"IndexMut":   {-1, map[string]int{"set": 3}},
}

// standIns are a package's declarations that take a language protocol's
// place: an interface that repeats the protocol under its name (a package
// may supply `Add` for its own `+`), and the types its signatures name.
func standIns(module *ast.Module) map[string]bool {
	declared := map[string]ast.Statement{}
	for _, stmt := range module.Body {
		if id := typeDeclaration(stmt); id != nil {
			declared[id.Name] = stmt
		}
	}
	found := map[string]bool{}
	var include func(name string)
	include = func(name string) {
		if found[name] || !isLanguageName(name) || declared[name] == nil {
			return
		}
		if def, ok := declared[name].(*ast.InterfaceDefinition); ok && !repeatsProtocol(def) {
			return
		}
		found[name] = true
		ast.Walk(declared[name], func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				include(simple.Name.Name)
			}
			return true
		})
	}
	for name, stmt := range declared {
		if _, ok := stmt.(*ast.InterfaceDefinition); ok {
			include(name)
		}
	}
	return found
}

func repeatsProtocol(def *ast.InterfaceDefinition) bool {
	shape, known := protocols[def.ID.Name]
	if !known || shape.arity >= 0 && len(def.GenericParams) != shape.arity {
		return false
	}
	methods := map[string]int{}
	for _, signature := range def.Signatures {
		if signature != nil && signature.Name != nil {
			methods[signature.Name.Name] = len(signature.Params)
		}
	}
	for name, params := range shape.methods {
		if count, ok := methods[name]; !ok || params >= 0 && count != params {
			return false
		}
	}
	if def.ID.Name == "Iterable" { // either method implies the other
		return methods["each"] == 2 || methods["iterator"] == 1
	}
	return true
}
