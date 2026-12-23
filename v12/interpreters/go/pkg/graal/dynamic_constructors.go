package graal

import (
	"fmt"
	"os"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// A literal of a dynimported struct (`Point { x: 1 }`) is a call of a
// constructor the runtime compiles in the struct's package when the literal
// first runs. The callee names the fields in the literal's order:
// `$new$x$y|Point`, with `+` for a spread and an index for a positional field.
const (
	dynamicConstructorPrefix = "$new$"
	dynamicConstructorSource = "__able_new_"
)

func (r *bindingResolver) dynamicStructLiteral(literal *ast.StructLiteral) ast.Expression {
	if literal.StructType == nil || activeGlobals == nil || activeGlobals.home == nil {
		return nil
	}
	name := literal.StructType.Name
	local := r.lookup(name)
	scope := activeGlobals.home
	if !r.dynamicNames[local] || scope.structs[name] != nil || scope.types.structTemplates[name] != nil ||
		scope.types.aliases[name] != nil || scope.types.aliasTemplates[name] != nil {
		return nil
	}
	var fields []string
	args := append([]ast.Expression(nil), literal.FunctionalUpdateSources...)
	for range literal.FunctionalUpdateSources {
		fields = append(fields, "+")
	}
	for i, field := range literal.Fields {
		label := fmt.Sprint(i)
		if !literal.IsPositional && field.Name != nil {
			label = field.Name.Name
		}
		fields = append(fields, label)
		args = append(args, field.Value)
	}
	callee := ast.NewIdentifier(dynamicConstructorPrefix + strings.Join(fields, "$") + "|" + local)
	inheritSyntaxSource(literal.StructType, callee)
	call := ast.NewFunctionCall(callee, args, literal.TypeArguments, false)
	inheritSyntaxSource(literal, call)
	return call
}

func (g *gen) dynamicConstructorBinding(name string) (dynBinding, bool) {
	fields, local, ok := strings.Cut(strings.TrimPrefix(name, dynamicConstructorPrefix), "|")
	if !ok || !strings.HasPrefix(name, dynamicConstructorPrefix) {
		return dynBinding{}, false
	}
	binding, found := g.dynNames[local]
	binding.method = dynamicConstructorPrefix + binding.method + "$" + fields
	return binding, found
}

// dynamicEntryName is the compiled function of a dynimported name (as
// Dyn.entryName spells it).
func dynamicEntryName(name string) string {
	constructor, ok := strings.CutPrefix(name, dynamicConstructorPrefix)
	if !ok {
		return name
	}
	return dynamicConstructorSource + strings.NewReplacer("+", "", "$", "_").Replace(constructor)
}

// readDynamicSource returns a definition's source, in which a constructor the
// runtime asks for takes its parameter types from the struct's declaration.
func readDynamicSource(path string, prior dynamicDeclarationState, p *parser.ModuleParser) ([]byte, error) {
	source, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(source), "fn "+dynamicConstructorSource) {
		return source, err
	}
	module, err := p.ParseModule(source)
	if err != nil {
		return nil, err
	}
	fn, _ := module.Body[0].(*ast.FunctionDefinition)
	if fn == nil || fn.Body == nil || len(fn.Body.Body) != 1 {
		return source, nil
	}
	literal, _ := fn.Body.Body[0].(*ast.StructLiteral)
	if literal == nil || literal.StructType == nil {
		return source, nil
	}
	name := literal.StructType.Name
	for _, record := range prior.declarations {
		if record.key != "type:"+name {
			continue
		}
		return dynamicConstructor(source, fn, literal, record.source, p)
	}
	return nil, fmt.Errorf("struct %s is not defined", name)
}

func dynamicConstructor(source []byte, fn *ast.FunctionDefinition, literal *ast.StructLiteral, declaration string, p *parser.ModuleParser) ([]byte, error) {
	module, err := p.ParseModule([]byte(declaration))
	if err != nil {
		return nil, err
	}
	name := literal.StructType.Name
	def, _ := module.Body[0].(*ast.StructDefinition)
	if def == nil {
		return nil, fmt.Errorf("%s is not a struct", name)
	}
	if def.IsPrivate {
		return nil, fmt.Errorf("struct %s is private to its package", name)
	}
	span := func(node ast.Node) string {
		text, spanErr := dynamicSourceSpan([]byte(declaration), node)
		if spanErr != nil {
			err = spanErr
		}
		return text
	}
	self, generics, where := name, "", ""
	if len(def.GenericParams) != 0 {
		var declared []string
		for _, param := range def.GenericParams {
			self += " " + param.Name.Name
			declared = append(declared, span(param))
		}
		generics = "<" + strings.Join(declared, ", ") + ">"
	}
	for i, constraint := range def.WhereClause {
		where += map[bool]string{true: " where ", false: ", "}[i == 0] + span(constraint)
	}
	types := map[string]string{}
	for i, field := range def.Fields {
		label := fmt.Sprint(i)
		if field.Name != nil {
			label = field.Name.Name
		}
		types[label] = span(field.FieldType)
	}
	var params []string
	spreads := len(literal.FunctionalUpdateSources)
	for i, param := range fn.Params {
		id, ok := param.Name.(*ast.Identifier)
		if !ok {
			return nil, fmt.Errorf("invalid constructor of %s", name)
		}
		typ, label := self, ""
		if i >= spreads {
			label = fmt.Sprint(i - spreads)
			if field := literal.Fields[i-spreads].Name; field != nil {
				label = field.Name
			}
			if typ, ok = types[label]; !ok {
				return nil, fmt.Errorf("struct %s has no field %s", name, label)
			}
		}
		params = append(params, id.Name+": "+typ)
	}
	if err != nil {
		return nil, err
	}
	body, err := dynamicSourceSpan(source, literal)
	if err != nil {
		return nil, err
	}
	return []byte("fn " + fn.ID.Name + generics + "(" + strings.Join(params, ", ") + ") -> " + self + where + " { " + body + " }\n"), nil
}
