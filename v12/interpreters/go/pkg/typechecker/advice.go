package typechecker

import (
	"fmt"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// This file ends frequent error messages with what to write instead. An advice
// names a method only if the value at hand has it.

// operandAdvice explains an operator that its operands do not have.
func (c *Checker) operandAdvice(expr *ast.BinaryExpression, left, right Type) string {
	for _, operand := range []struct {
		expr ast.Expression
		typ  Type
	}{{expr.Left, left}, {expr.Right, right}} {
		typ := normalizeSpecialType(expandAliasForUnion(operand.typ))
		source := conditionSource(operand.expr)
		if success, result := resultSuccessType(typ); result && !isUnknownType(success) {
			if source == "..." {
				source = "value"
			}
			return fmt.Sprintf("; handle the error first: `%s!` passes it on, `%s or { ... }` gives a value in its place, `match` tells the cases apart", source, source)
		}
		if fn, function := typ.(FunctionType); function && len(fn.Params) == 0 && source != "..." {
			return fmt.Sprintf("; `%s` is a function: `%s()` calls it", source, source)
		}
	}
	if expr.Operator == "+" && isStringType(left) != isStringType(right) {
		parts := addedOperands(expr)
		var text strings.Builder
		for _, part := range parts {
			literal, ok := part.(*ast.StringLiteral)
			if source := operandSource(part); !ok && strings.Contains(source, "...") {
				return "; write one text with the values in it: `a ${x}`"
			} else if !ok {
				text.WriteString("${" + source + "}")
			} else if strings.ContainsAny(literal.Value, "`\\$\n\t\"") || len(literal.Value) > 40 {
				return "; write one text with the values in it: `a ${x}`"
			} else {
				text.WriteString(literal.Value)
			}
		}
		return "; write one text with the values in it: `" + text.String() + "`"
	}
	return ""
}

// operandSource is the text of an operand, "..." where it is long.
func operandSource(expr ast.Expression) string {
	switch literal := expr.(type) {
	case *ast.IntegerLiteral:
		if literal.Value != nil {
			return literal.Value.String()
		}
	case *ast.FloatLiteral:
		return strconv.FormatFloat(literal.Value, 'g', -1, 64)
	case *ast.BooleanLiteral:
		return strconv.FormatBool(literal.Value)
	}
	return conditionSource(expr)
}

// addedOperands lists a, b and c of `a + b + c`.
func addedOperands(expr ast.Expression) []ast.Expression {
	if sum, ok := expr.(*ast.BinaryExpression); ok && sum.Operator == "+" {
		return append(addedOperands(sum.Left), addedOperands(sum.Right)...)
	}
	return []ast.Expression{expr}
}

// otherNames are the names that other languages have for methods of Able.
var otherNames = map[string][]string{
	"append": {"push", "add"}, "push_back": {"push"}, "add": {"push"}, "put": {"set"},
	"length": {"len", "len_chars", "len_bytes"}, "size": {"len", "len_chars", "len_bytes"}, "len": {"len_chars", "len_bytes"},
	"foreach": {"each"}, "for_each": {"each"}, "forEach": {"each"}, "flatMap": {"flat_map"}, "collect": {"to_array"},
	"includes": {"contains"}, "has": {"contains"}, "contains_key": {"contains"}, "containsKey": {"contains"}, "any?": {"any"},
	"upper": {"to_upper"}, "toUpperCase": {"to_upper"}, "upcase": {"to_upper"},
	"lower": {"to_lower"}, "toLowerCase": {"to_lower"}, "downcase": {"to_lower"},
	"strip": {"trim"}, "indexOf": {"index_of", "index_of_chars"}, "index": {"index_of", "index_of_chars"},
	"substring": {"substring_chars", "slice"}, "substr": {"substring_chars", "slice"},
	"toString": {"to_string"}, "str": {"to_string"}, "isEmpty": {"is_empty"}, "empty": {"is_empty"},
	"delete": {"remove"}, "inject": {"fold"}, "reduceLeft": {"fold"},
}

// otherNameNote names the method for which name is the word of another language.
func (c *Checker) otherNameNote(object Type, name string) string {
	var known []string
	for _, candidate := range otherNames[name] {
		if c.hasMethod(object, candidate) {
			known = append(known, "`"+candidate+"`")
		} else if packages := c.hiddenMethodSetPackages(object, candidate); len(packages) == 1 {
			known = append(known, fmt.Sprintf("`%s` (%s)", candidate, importSuggestion(packages)))
		}
	}
	if len(known) == 0 {
		return ""
	}
	return "; the method is called " + strings.Join(known, " or ")
}

// hasMethod reports a method that `object.name()` can call here.
func (c *Checker) hasMethod(object Type, name string) bool {
	if object == nil || isUnknownType(object) {
		return false
	}
	saved := c.lastMethodSelection
	defer func() { c.lastMethodSelection = saved }()
	_, found, _ := c.lookupMethod(object, name, true, false)
	return found
}

// tooManyArguments reports a call with more arguments than parameters.
func (c *Checker) tooManyArguments(call *ast.FunctionCall, params, args int) Diagnostic {
	noun := "arguments"
	if params == 1 {
		noun = "argument"
	}
	message := fmt.Sprintf("typechecker: function expects %d %s, got %d", params, noun, args)
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		object, _ := c.infer.get(member.Object)
		if name, ok := member.Member.(*ast.Identifier); ok && name.Name == "reduce" && args == 2 && c.hasMethod(object, "fold") {
			source := conditionSource(member.Object)
			if source == "..." {
				source = "xs"
			}
			message += fmt.Sprintf("; `reduce` starts with the first element, and `%s.fold(start) { ... }` with the value you give", source)
		}
	}
	return Diagnostic{Message: message, Node: call}
}

// voidNote explains a value that is void because a method changes its receiver
// and gives nothing back: `xs.sort()`, or ys after `ys := xs.sort()`.
func (c *Checker) voidNote(expr ast.Expression) string {
	if name, ok := expr.(*ast.Identifier); ok {
		expr = c.voidBindings[name.Name]
	}
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return ""
	}
	note := fmt.Sprintf("; `%s` gives nothing back", conditionSource(call))
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return note
	}
	name, ok := member.Member.(*ast.Identifier)
	object, _ := c.infer.get(member.Object)
	if !ok || !c.hasMethod(object, name.Name) {
		return note
	}
	changed := name.Name + "ed" // sort, sort_by
	if verb, by, ok := strings.Cut(name.Name, "_"); ok {
		changed = verb + "ed_" + by
	}
	if c.hasMethod(object, changed) {
		note = strings.Replace(note, " gives nothing back", " changes the value and gives nothing back", 1)
		note += fmt.Sprintf(": `%s.%s%s` gives a new one", conditionSource(member.Object), changed, strings.TrimPrefix(conditionSource(call), conditionSource(call.Callee)))
	}
	return note
}

// noteVoidBinding remembers the value of `name := value` for voidNote.
func (c *Checker) noteVoidBinding(name string, value ast.Expression, typ Type) {
	if !isVoidType(typ) {
		return
	}
	if c.voidBindings == nil {
		c.voidBindings = map[string]ast.Expression{}
	}
	c.voidBindings[name] = value
}

// rangeIndexNote names `slice` for `xs[a...b]`.
func (c *Checker) rangeIndexNote(expr *ast.IndexExpression, index Type) string {
	if _, ok := normalizeSpecialType(index).(RangeType); !ok {
		return ""
	}
	object, _ := c.infer.get(expr.Object)
	note := fmt.Sprintf("; `%s.slice(start, end)` gives the elements from start to before end", conditionSource(expr.Object))
	if packages := c.hiddenMethodSetPackages(object, "slice"); len(packages) != 0 && !c.hasMethod(object, "slice") {
		note += ": " + importSuggestion(packages)
	}
	return note
}

// propagationAdvice follows the report of a `!` whose failure the function
// cannot return.
const propagationAdvice = "; `!!` raises it as an error instead, and `or { ... }` gives a value in its place"

// selfAdvice explains `self` in a function of a methods block that has none.
func (c *Checker) selfAdvice(name string) string {
	if name != "self" || c.receiverless == "" {
		return ""
	}
	return fmt.Sprintf("; `fn %s` takes no receiver: write `fn #%s(...)`, or `self: Self` as its first parameter", c.receiverless, c.receiverless)
}
