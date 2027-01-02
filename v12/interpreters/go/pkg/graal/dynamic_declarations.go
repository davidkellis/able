package graal

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/parser"
)

const dynamicDeclarationsPath = "META-INF/able-jvm-declarations"
const dynamicDeclarationsHeader = "ABLE-JVM-DECLARATIONS-4"

type dynamicDeclaration struct {
	key, origin, source string
	places              []fragmentPlace // in the text that had it
}

type dynamicDeclarationState struct {
	declarations []dynamicDeclaration
	templates    []dynamicDeclaration
	functions    []string
	callables    []string
	names        []dynamicName
	globals      map[string]dynamicGlobal
	nominals     map[string]dynamicNominalLayout
	prefixes     map[string]string
	beside       map[string]bool // keys of the functions written beside package variables
	name         string          // of the package
}

// Source origins belong to declarations, not the temporary merged compilation
// unit. Retaining one never grants permission to share an incompatible class.
var dynamicDeclarationContext *struct {
	file    string
	origins map[string]string
}

func dynamicNominalOrigin(file string, node ast.Node) string {
	context := dynamicDeclarationContext
	if context == nil || file != context.file && originOf(node) != context.file {
		return ""
	}
	return context.origins[dynamicDeclarationKey(node)]
}

func dynamicDeclarationKey(node ast.Node) string {
	switch n := node.(type) {
	case *ast.FunctionDefinition:
		return "function:" + n.ID.Name
	case *ast.StructDefinition:
		return "type:" + n.ID.Name
	case *ast.UnionDefinition:
		return "type:" + n.ID.Name
	case *ast.InterfaceDefinition:
		return "type:" + n.ID.Name
	case *ast.TypeAliasDefinition:
		return "type:" + n.ID.Name
	case *ast.DeriveRuleDefinition:
		return fmt.Sprintf("rule:%s:%s:%t", n.InterfaceName.Name, n.Form(), n.KindField != nil)
	case *ast.MethodsDefinition:
		header := *n
		header.Definitions = nil
		body, _ := json.Marshal(header)
		return fmt.Sprintf("methods:%x", sha256.Sum256(body))
	case *ast.ImplementationDefinition:
		header := *n
		header.Definitions = nil
		header.IsPrivate = false
		body, _ := json.Marshal(header)
		return fmt.Sprintf("implementation:%x", sha256.Sum256(body))
	default:
		body, _ := json.Marshal(node)
		return fmt.Sprintf("%s:%x", node.NodeType(), sha256.Sum256(body))
	}
}

func dynamicSourceBounds(source []byte, node ast.Node) (int, int, error) {
	position := func(point ast.Position) (int, error) {
		if point.Line < 1 || point.Column < 1 {
			return 0, fmt.Errorf("dynamic declaration has no source span")
		}
		offset := 0
		for line := 1; line < point.Line; line++ {
			end := bytes.IndexByte(source[offset:], '\n')
			if end < 0 {
				return 0, fmt.Errorf("invalid dynamic declaration line")
			}
			offset += end + 1
		}
		offset += point.Column - 1
		if offset > len(source) {
			return 0, fmt.Errorf("invalid dynamic declaration column")
		}
		return offset, nil
	}
	start, err := position(node.Span().Start)
	if err != nil {
		return 0, 0, err
	}
	end, err := position(node.Span().End)
	if err != nil || end < start {
		return 0, 0, fmt.Errorf("invalid dynamic declaration span")
	}
	return start, end, nil
}

func dynamicSourceSpan(source []byte, node ast.Node) (string, error) {
	start, end, err := dynamicSourceBounds(source, node)
	if err != nil {
		return "", err
	}
	return string(source[start:end]), nil
}

func dynamicDerivedSource(source []byte, declaration *ast.ImplementationDefinition) (string, error) {
	start, _, err := dynamicSourceBounds(source, declaration.TargetType)
	if err != nil {
		return "", err
	}
	_, end, err := dynamicSourceBounds(source, declaration)
	if err != nil {
		return "", err
	}
	prefix := ""
	if declaration.ImplName != nil {
		prefix = declaration.ImplName.Name + " = "
	}
	if declaration.IsPrivate {
		prefix += "private "
	}
	name := declaration.InterfaceName.Name
	for _, arg := range declaration.InterfaceArgs {
		if arg == declaration.TargetType {
			break // PartialEq and PartialOrd of the target itself
		}
		text, err := dynamicSourceSpan(source, arg)
		if err != nil {
			return "", err
		}
		name += " " + text
	}
	return prefix + "derive " + name + " for " + string(source[start:end]), nil
}

// Each method name is one replacement group. Keep its parsed block header,
// including generic parameters and obligations, when retaining other methods.
func dynamicMethodDeclarations(source []byte, block *ast.MethodsDefinition, origin string) ([]dynamicDeclaration, error) {
	if len(block.Definitions) == 0 {
		return nil, nil
	}
	whole, err := dynamicSourceSpan(source, block)
	if err != nil {
		return nil, err
	}
	blockStart, _, err := dynamicSourceBounds(source, block)
	if err != nil {
		return nil, err
	}
	firstStart, _, err := dynamicSourceBounds(source, block.Definitions[0])
	if err != nil {
		return nil, err
	}
	start := firstStart - blockStart
	if start < 0 || start > len(whole) {
		return nil, fmt.Errorf("dynamic method is outside its block")
	}
	var records []dynamicDeclaration
	for _, function := range block.Definitions {
		body, err := dynamicSourceSpan(source, function)
		if err != nil {
			return nil, err
		}
		added := function.IsPrivate && !strings.HasPrefix(strings.TrimSpace(body), "private ")
		if added {
			body = "private " + body
		}
		inside := start
		if added {
			inside += len("private ")
		}
		records = append(records, dynamicDeclaration{dynamicDeclarationKey(block) + ":" + function.ID.Name,
			origin, whole[:start] + body + "\n}", []fragmentPlace{{0, placeOf(block)}, {inside, placeOf(function)}}})
	}
	return records, nil
}

func placeOf(node ast.Node) textPlace {
	start := node.Span().Start
	return textPlace{start.Line, start.Column}
}

// immediateFragment is a statement that runs when its unit does.
type immediateFragment struct {
	source string
	place  textPlace
}

func collectDynamicDeclarations(file string, source []byte, module *ast.Module, origins map[ast.Node]string) (dynamicDeclarationState, []immediateFragment, error) {
	state := dynamicDeclarationState{}
	var immediate []immediateFragment
	var nodes []ast.Node
	for _, declaration := range module.Imports {
		nodes = append(nodes, declaration)
	}
	for _, node := range module.Body {
		switch node.(type) {
		case *ast.PackageStatement, *ast.ImportStatement:
			continue
		}
		nodes = append(nodes, node)
	}
	state.names = dynamicImportNames(module)
	for _, node := range nodes {
		if derive.IsGeneratedDeclaration(node) {
			continue
		}
		origin, body := file, source
		if path := origins[node]; path != "" && path != file {
			var err error
			origin = path
			body, err = readSource(path)
			if err != nil {
				return state, nil, err
			}
		}
		var fragment string
		var err error
		if impl, ok := node.(*ast.ImplementationDefinition); ok && impl.Derived {
			if derive.RedundantBaseDerive(impl, module.Body) {
				continue
			}
			fragment, err = dynamicDerivedSource(body, impl)
		} else {
			fragment, err = dynamicSourceSpan(body, node)
		}
		if err != nil {
			return state, nil, err
		}
		switch declaration := node.(type) {
		case *ast.StructDefinition:
			state.functions = append(state.functions, declaration.ID.Name)
		case *ast.UnionDefinition:
			state.functions = append(state.functions, declaration.ID.Name)
		case *ast.InterfaceDefinition:
			state.functions = append(state.functions, declaration.ID.Name)
		case *ast.MethodsDefinition:
			// Private receiver replacements retire earlier public symbols.
			// Static names are type-qualified and do not replace free functions.
			for _, function := range declaration.Definitions {
				if !methodIsStatic(function, declaration.TargetType) {
					state.functions = append(state.functions, function.ID.Name)
				}
			}
		case *ast.AssignmentExpression:
			for _, name := range globalPatternNames(declaration.Left) {
				state.functions = append(state.functions, name.Name)
			}
		}
		if function, ok := node.(*ast.FunctionDefinition); ok {
			if function.ID.Name != "main" {
				state.templates = append(state.templates, dynamicDeclaration{dynamicDeclarationKey(node), origin, fragment, []fragmentPlace{{0, placeOf(node)}}})
			}
			state.functions = append(state.functions, function.ID.Name)
			if function.ID.Name != "main" {
				state.callables = append(state.callables, function.ID.Name)
			}
			if function.ID.Name == "main" {
				immediate = append(immediate, immediateFragment{fragment, placeOf(node)})
				continue
			}
		}
		switch value := node.(type) {
		case *ast.MethodsDefinition:
			records, err := dynamicMethodDeclarations(body, value, origin)
			if err != nil {
				return state, nil, err
			}
			state.declarations = append(state.declarations, records...)
		case *ast.AssignmentExpression:
			immediate = append(immediate, immediateFragment{fragment, placeOf(node)})
		case *ast.FunctionDefinition, *ast.StructDefinition, *ast.UnionDefinition,
			*ast.InterfaceDefinition, *ast.TypeAliasDefinition, *ast.ImplementationDefinition, *ast.DeriveRuleDefinition,
			*ast.ImportStatement, *ast.DynImportStatement, *ast.ExportStatement,
			*ast.ExternFunctionBody, *ast.PreludeStatement:
			state.declarations = append(state.declarations, dynamicDeclaration{dynamicDeclarationKey(node), origin, fragment, []fragmentPlace{{0, placeOf(node)}}})
		default:
			immediate = append(immediate, immediateFragment{fragment, placeOf(node)})
		}
	}
	for _, node := range module.Body {
		if _, variable := node.(*ast.AssignmentExpression); variable {
			state.beside = map[string]bool{}
			for _, name := range state.callables {
				state.beside["function:"+name] = true
			}
		}
	}
	return state, immediate, nil
}

func mergeDynamicDeclarations(prior, incoming []dynamicDeclaration) []dynamicDeclaration {
	groups := map[string][]dynamicDeclaration{}
	var order []string
	for _, record := range incoming {
		if _, ok := groups[record.key]; !ok {
			order = append(order, record.key)
		}
		groups[record.key] = append(groups[record.key], record)
	}
	var merged []dynamicDeclaration
	for _, record := range prior {
		if _, replaced := groups[record.key]; !replaced {
			merged = append(merged, record)
		}
	}
	for _, key := range order {
		merged = append(merged, groups[key]...)
	}
	return merged
}

func encodeDynamicDeclarations(state dynamicDeclarationState) []byte {
	var out strings.Builder
	out.WriteString(dynamicDeclarationsHeader + "\n")
	encode := base64.RawStdEncoding.EncodeToString
	for _, function := range state.functions {
		fmt.Fprintf(&out, "F\t%s\n", encode([]byte(function)))
	}
	for _, name := range state.callables {
		fmt.Fprintf(&out, "C\t%s\n", encode([]byte(name)))
	}
	if state.name != "" {
		fmt.Fprintf(&out, "U\t%s\n", encode([]byte(state.name)))
	}
	encodeDynamicNames(&out, state.names)
	for _, record := range state.declarations {
		if state.beside[record.key] {
			fmt.Fprintf(&out, "V\t%s\n", encode([]byte(record.key)))
		}
		fmt.Fprintf(&out, "D\t%s\t%s\t%s\t%s\n", encode([]byte(record.key)), encode([]byte(record.origin)), encode([]byte(record.source)), encode([]byte(encodePlaces(record.places))))
	}
	for _, record := range state.templates {
		fmt.Fprintf(&out, "T\t%s\t%s\t%s\t%s\n", encode([]byte(record.key)), encode([]byte(record.origin)), encode([]byte(record.source)), encode([]byte(encodePlaces(record.places))))
	}
	var names []string
	for name := range state.globals {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		record := state.globals[name]
		body, _ := json.Marshal(record.Type)
		fmt.Fprintf(&out, "G\t%s\t%s\t%s\t%s\n", encode([]byte(name)), encode([]byte(record.Origin)), encode([]byte(record.Key)), encode(body))
	}
	encodeDynamicNominals(&out, state.nominals)
	encodeDynamicPrefixes(&out, state.prefixes)
	return []byte(out.String())
}

func decodeDynamicDeclarations(body []byte) (dynamicDeclarationState, error) {
	state := dynamicDeclarationState{}
	lines := strings.Split(string(body), "\n")
	if len(lines) == 0 || lines[0] != dynamicDeclarationsHeader && lines[0] != "ABLE-JVM-DECLARATIONS-3" && lines[0] != "ABLE-JVM-DECLARATIONS-2" {
		return state, fmt.Errorf("invalid dynamic declaration metadata")
	}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) == 3 && parts[0] == "P" {
			if err := decodeDynamicPrefix(parts, &state); err != nil {
				return state, err
			}
			continue
		}
		if len(parts) == 3 && parts[0] == "N" {
			if err := decodeDynamicNominal(parts, &state); err != nil {
				return state, err
			}
			continue
		}
		if len(parts) == 5 && parts[0] == "X" {
			name, err := decodeDynamicName(parts)
			if err != nil {
				return state, err
			}
			state.names = append(state.names, name)
			continue
		}
		if len(parts) == 5 && parts[0] == "G" {
			var values []string
			for _, field := range parts[1:] {
				value, err := base64.RawStdEncoding.DecodeString(field)
				if err != nil {
					return state, fmt.Errorf("invalid dynamic global encoding: %w", err)
				}
				values = append(values, string(value))
			}
			var typ dynamicGlobalType
			if err := json.Unmarshal([]byte(values[3]), &typ); err != nil {
				return state, fmt.Errorf("invalid dynamic global type: %w", err)
			}
			if state.globals == nil {
				state.globals = map[string]dynamicGlobal{}
			}
			state.globals[values[0]] = dynamicGlobal{Origin: values[1], Key: values[2], Type: typ}
			continue
		}
		if len(parts) == 2 && (parts[0] == "F" || parts[0] == "C" || parts[0] == "U" || parts[0] == "V") {
			if parts[0] == "V" {
				value, err := base64.RawStdEncoding.DecodeString(parts[1])
				if err != nil {
					return state, fmt.Errorf("invalid dynamic function encoding: %w", err)
				}
				if state.beside == nil {
					state.beside = map[string]bool{}
				}
				state.beside[string(value)] = true
			}
			if parts[0] == "U" {
				value, err := base64.RawStdEncoding.DecodeString(parts[1])
				if err != nil {
					return state, fmt.Errorf("invalid dynamic package name: %w", err)
				}
				state.name = string(value)
			}
			if parts[0] == "C" {
				value, err := base64.RawStdEncoding.DecodeString(parts[1])
				if err != nil {
					return state, fmt.Errorf("invalid dynamic callable encoding: %w", err)
				}
				state.callables = append(state.callables, string(value))
			}
			continue
		}
		if len(parts) != 4 && len(parts) != 5 || parts[0] != "D" && parts[0] != "T" {
			return state, fmt.Errorf("invalid dynamic declaration record")
		}
		values := make([]string, 4)
		for i := range parts[1:] {
			value, err := base64.RawStdEncoding.DecodeString(parts[i+1])
			if err != nil {
				return state, fmt.Errorf("invalid dynamic declaration encoding: %w", err)
			}
			values[i] = string(value)
		}
		places, err := decodePlaces(values[3])
		if err != nil {
			return state, err
		}
		record := dynamicDeclaration{values[0], values[1], values[2], places}
		if parts[0] == "T" {
			state.templates = append(state.templates, record)
		} else {
			state.declarations = append(state.declarations, record)
		}
	}
	return state, nil
}

func compileDynamicDefinition(path, anchor, priorPath string, evaluate ...bool) ([]byte, error) {
	body, linked, err := compileDynamicUnit(path, anchor, priorPath, false, evaluate...)
	if err != nil && linked {
		body, _, err = compileDynamicUnit(path, anchor, priorPath, true, evaluate...)
	}
	return body, err
}

// compileDynamicUnit compiles loaded text together with the declarations that
// its package has. Functions beside package variables may instead stay those
// that were compiled before (link): when one of them does not fit the new text,
// its calls are checked when they run. canLink reports that there are such.
func compileDynamicUnit(path, anchor, priorPath string, link bool, evaluate ...bool) (_ []byte, canLink bool, _ error) {
	defer compilingDynamicCode()()
	prior := dynamicDeclarationState{}
	if priorPath != "" {
		body, err := os.ReadFile(priorPath)
		if err != nil {
			return nil, canLink, err
		}
		prior, err = decodeDynamicDeclarations(body)
		if err != nil {
			return nil, canLink, err
		}
	}
	p, err := parser.NewModuleParser()
	if err != nil {
		return nil, canLink, err
	}
	defer p.Close()
	source, err := readDynamicSource(path, prior, p)
	if err != nil {
		return nil, canLink, err
	}
	module, err := p.ParseModule(source)
	if err != nil {
		return nil, canLink, fmt.Errorf("%s: %w", path, err)
	}
	if source, module, err = dynamicGenericValues(source, module, p); err != nil {
		return nil, canLink, fmt.Errorf("%s: %w", path, err)
	}
	incoming, immediate, err := collectDynamicDeclarations(path, source, module, nil)
	if err != nil {
		return nil, canLink, err
	}
	incoming.name = dynamicUnitPackage
	if incoming.name == "" {
		incoming.name = prior.name
	}
	if incomingDynamicGeneric != nil {
		prior.declarations = mergeDynamicDeclarations(prior.declarations, prior.templates)
		if prior.nominals == nil {
			prior.nominals = map[string]dynamicNominalLayout{}
		}
		for name, layout := range incomingDynamicGeneric.Nominals {
			if previous, found := prior.nominals[name]; found {
				left, _ := json.Marshal(previous)
				right, _ := json.Marshal(layout)
				if !bytes.Equal(left, right) {
					return nil, canLink, fmt.Errorf("dynamic generic nominal generation collides for %s", layout.Name)
				}
			}
			prior.nominals[name] = layout
		}
	}
	// A function that is absent from the retained records (see
	// keepFunctionsBesideUnsharedVariables) still replaces its previous group.
	replaced := map[string]bool{}
	for _, name := range incoming.functions {
		replaced["function:"+name] = true
	}
	for _, name := range prior.callables {
		if !replaced["function:"+name] {
			incoming.callables = append(incoming.callables, name)
		}
	}
	sort.Strings(incoming.callables)
	incoming.names = mergeDynamicNames(prior.names, incoming.names)
	kept := prior.declarations[:0]
	if incoming.beside == nil {
		incoming.beside = map[string]bool{}
	}
	linked := map[string]bool{}
	for _, record := range prior.declarations {
		if !replaced[record.key] {
			kept = append(kept, record)
			if prior.beside[record.key] {
				canLink = true
				linked[record.key], incoming.beside[record.key] = true, true
			}
		}
	}
	prior.declarations = kept
	incoming.declarations = mergeDynamicDeclarations(prior.declarations, incoming.declarations)
	incoming.templates = mergeDynamicDeclarations(prior.templates, incoming.templates)
	var unit unitText
	if module.Package != nil {
		preamble, err := dynamicSourceSpan(source, module.Package)
		if err != nil {
			return nil, canLink, err
		}
		unit.add(preamble, fragmentPlace{0, placeOf(module.Package)})
	}
	origins := map[string]string{}
	// Closure descriptors use the same stable origin in every unit.
	for _, record := range incoming.templates {
		origins[record.key] = record.origin
	}
	for _, record := range incoming.declarations {
		if !link || !linked[record.key] {
			unit.add(record.source, record.places...)
		}
		origins[record.key] = record.origin
	}
	if readers := dynamicVariableReaders(module, prior.globals); readers != "" {
		unit.add(strings.TrimSuffix(readers, "\n"))
	}
	for _, fragment := range immediate {
		unit.add(fragment.source, fragmentPlace{0, fragment.place})
	}
	if runtimeSourceFlag(evaluate) {
		var last ast.Statement
		if len(module.Body) != 0 {
			last = module.Body[len(module.Body)-1]
		}
		if _, value := last.(ast.Expression); !value {
			unit.add("void")
		}
	}
	hasMain := false
	for _, node := range module.Body {
		if function, ok := node.(*ast.FunctionDefinition); ok && function.ID.Name == "main" {
			hasMain = true
		}
	}
	if !hasMain {
		unit.add("fn main() {}")
	}
	directory, err := dynamicUnitDirectory(path, unit.String())
	if err != nil {
		return nil, canLink, err
	}
	defer os.RemoveAll(directory)
	unitPath := filepath.Join(directory, "dyn.able")
	if err := os.WriteFile(unitPath, []byte(unit.String()), 0600); err != nil {
		return nil, canLink, err
	}
	previousGlobals := compilingDynamicGlobals
	compilingDynamicGlobals = newDynamicGlobalContext([]string{unitPath}, module, prior.globals, path, nil)
	compilingDynamicGlobals.callables = incoming.callables
	compilingDynamicGlobals.nominals = prior.nominals
	compilingDynamicGlobals.prefixes = prior.prefixes
	defer func() { compilingDynamicGlobals = previousGlobals }()
	previous := dynamicDeclarationContext
	dynamicDeclarationContext = &struct {
		file    string
		origins map[string]string
	}{unitPath, origins}
	defer func() { dynamicDeclarationContext = previous }()
	previousUnit := compilingUnit
	compilingUnit = &dynamicUnit{File: unitPath, Package: incoming.name, Parts: unit.parts}
	for _, name := range incoming.names {
		if name.private {
			compilingUnit.Private = append(compilingUnit.Private, name.name)
		}
	}
	if module.Package != nil {
		compilingUnit.header = joinPath(module.Package.NamePath)
	}
	defer func() { compilingUnit = previousUnit }()
	plainEvaluation = runtimeSourceFlag(evaluate) && incomingDynamicGeneric == nil && declaresNothing(module)
	defer func() { plainEvaluation = false }()
	previousEval := dynamicEvaluationFile
	previousBindings := dynamicEvaluationBindings
	if runtimeSourceFlag(evaluate) {
		dynamicEvaluationFile = unitPath
		dynamicEvaluationBindings = incoming.callables
	}
	defer func() { dynamicEvaluationFile, dynamicEvaluationBindings = previousEval, previousBindings }()
	body, err := compileFileUnit(unitPath, anchor, true)
	if err != nil {
		return nil, canLink, suppliedTextError(err, compilingUnit, unit.String())
	}
	incoming.globals = saveDynamicGlobals()
	incoming.nominals = saveDynamicNominals(incoming.globals)
	incoming.prefixes = saveDynamicPrefixes(incoming)
	incoming.keepFunctionsBesideUnsharedVariables(module)
	body, err = withDynamicCodeContext(body, incoming)
	if err != nil {
		return nil, canLink, err
	}
	if imports := dynamicTypeImportsMetadata(); len(imports) != 0 {
		body, err = withJarMetadata(body, dynamicTypeImportsPath, imports)
		if err != nil {
			return nil, canLink, err
		}
	}
	body, err = withJarMetadata(body, dynamicDeclarationsPath, encodeDynamicDeclarations(incoming))
	return body, canLink, err
}
