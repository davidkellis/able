package graal

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Resolved storage graphs are declaration-owned data. Keeping only graphs
// reachable from live globals avoids retaining a history of every definition.
type dynamicNominalLayout struct {
	Name       string                `json:"name"`
	Origin     string                `json:"origin"`
	Prefix     string                `json:"prefix,omitempty"`
	Parameters []string              `json:"parameters,omitempty"`
	Arguments  []dynamicGlobalType   `json:"arguments,omitempty"`
	Fields     []dynamicNominalField `json:"fields,omitempty"`
	Positional bool                  `json:"positional,omitempty"`
	Singleton  bool                  `json:"singleton,omitempty"`
	Error      bool                  `json:"error,omitempty"`
	Captures   bool                  `json:"captures,omitempty"`
	Image      string                `json:"image,omitempty"`
	Union      bool                  `json:"union,omitempty"`
	LayoutName string                `json:"layout_name,omitempty"`
	Variants   []dynamicGlobalType   `json:"variants,omitempty"`
}

type dynamicNominalField struct {
	Name       string            `json:"name"`
	Type       dynamicGlobalType `json:"type"`
	HashHandle bool              `json:"hash_handle,omitempty"` // The class owns this field's kernel storage.
}

// Distinct generations may coexist in one compilation. Spelling alone cannot
// name their JVM classes; retained declarations keep their original provenance.
func dynamicNominalPrefix(prefix, file string, node ast.Node) string {
	origin := dynamicNominalOrigin(file, node)
	context := compilingDynamicGlobals
	name := "\x00" + strings.TrimPrefix(dynamicDeclarationKey(node), "type:")
	if origin == "" {
		if context == nil {
			return prefix
		}
		if known, found := context.prefixes[foreignNominalDeclaration(file, node)+name]; found {
			return known
		}
		if !context.files[filepath.Clean(file)] && !context.files[filepath.Clean(sourceOrigins[node])] {
			return prefix
		}
		origin = foreignNominalDeclaration(file, node)
	} else {
		prefix = fmt.Sprintf("%sd%x", prefix, sha256.Sum256([]byte(origin)))
	}
	if context != nil {
		key := origin + name
		if known, found := context.prefixes[key]; found {
			return known
		}
		if context.prefixes == nil {
			context.prefixes = map[string]string{}
		}
		context.prefixes[key] = prefix
	}
	return prefix
}

func encodeDynamicPrefixes(out *strings.Builder, records map[string]string) {
	keys := make([]string, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(out, "P\t%s\t%s\n", base64.RawStdEncoding.EncodeToString([]byte(key)), base64.RawStdEncoding.EncodeToString([]byte(records[key])))
	}
}

func decodeDynamicPrefix(parts []string, state *dynamicDeclarationState) error {
	key, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("invalid dynamic nominal provenance: %w", err)
	}
	prefix, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid dynamic nominal prefix: %w", err)
	}
	if state.prefixes == nil {
		state.prefixes = map[string]string{}
	}
	if _, duplicate := state.prefixes[string(key)]; duplicate {
		return fmt.Errorf("duplicate dynamic nominal prefix")
	}
	state.prefixes[string(key)] = string(prefix)
	return nil
}

func saveDynamicPrefixes(state dynamicDeclarationState) map[string]string {
	result := map[string]string{}
	for _, declaration := range state.declarations {
		if !strings.HasPrefix(declaration.key, "type:") {
			continue
		}
		key := declaration.origin + "\x00" + strings.TrimPrefix(declaration.key, "type:")
		if prefix, found := compilingDynamicGlobals.prefixes[key]; found {
			result[key] = prefix
		}
	}
	return result
}

func encodeDynamicNominals(out *strings.Builder, records map[string]dynamicNominalLayout) {
	names := make([]string, 0, len(records))
	for name := range records {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		body, _ := json.Marshal(records[name])
		fmt.Fprintf(out, "N\t%s\t%s\n", base64.RawStdEncoding.EncodeToString([]byte(name)), base64.RawStdEncoding.EncodeToString(body))
	}
}

func decodeDynamicNominal(parts []string, state *dynamicDeclarationState) error {
	name, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("invalid dynamic nominal name: %w", err)
	}
	body, err := base64.RawStdEncoding.DecodeString(parts[2])
	if err != nil {
		return fmt.Errorf("invalid dynamic nominal layout: %w", err)
	}
	var record dynamicNominalLayout
	if err := json.Unmarshal(body, &record); err != nil {
		return fmt.Errorf("invalid dynamic nominal layout: %w", err)
	}
	if state.nominals == nil {
		state.nominals = map[string]dynamicNominalLayout{}
	}
	if _, duplicate := state.nominals[string(name)]; duplicate {
		return fmt.Errorf("duplicate dynamic nominal layout")
	}
	state.nominals[string(name)] = record
	return nil
}

func saveDynamicNominals(globals map[string]dynamicGlobal) map[string]dynamicNominalLayout {
	result := map[string]dynamicNominalLayout{}
	var visit func(dynamicGlobalType)
	visit = func(value dynamicGlobalType) {
		if value.Definition != nil && value.Definition.Target != nil {
			visit(*value.Definition.Target)
		}
		for _, argument := range value.Args {
			visit(argument)
		}
		for _, variant := range value.Variants {
			visit(variant)
		}
		if value.Elem != nil {
			visit(*value.Elem)
		}
		if value.Kind != kindStruct && (value.Kind != kindUnion || value.Name == "") {
			return
		}
		if _, found := result[value.Class]; found {
			return
		}
		var record dynamicNominalLayout
		if value.Kind == kindUnion && allUnions[value.Class] != nil && allUnions[value.Class].source == value.Origin {
			record = describeDynamicUnion(allUnions[value.Class])
		} else if layout := allStructs[value.Class]; value.Kind == kindStruct && layout != nil && layout.declaration == value.Origin {
			record = dynamicNominalLayout{Name: layout.name, Origin: layout.declaration, Prefix: layout.idPrefix,
				Positional: layout.positional, Singleton: layout.singleton, Error: layout.implementsError, Captures: keepsImplementations(layout), Image: layout.foreignImage}
			if layout.template != nil {
				record.Parameters = append([]string(nil), layout.template.typeParams...)
				for _, argument := range nominalArguments(valType{}, layout) {
					record.Arguments = append(record.Arguments, describeDynamicGlobalType(argument))
				}
			}
			for _, field := range layout.fields {
				record.Fields = append(record.Fields, dynamicNominalField{Name: field.name, Type: describeDynamicGlobalType(field.typ), HashHandle: kernelHashHandleFields[layout.className][field.name]})
			}
		} else {
			var found bool
			if compilingDynamicGlobals == nil {
				return
			}
			record, found = compilingDynamicGlobals.nominals[value.Class]
			if !found {
				return
			}
		}
		// Reserve before descending through recursive fields.
		result[value.Class] = record
		for _, argument := range record.Arguments {
			visit(argument)
		}
		for _, field := range record.Fields {
			visit(field.Type)
		}
		for _, variant := range record.Variants {
			visit(variant)
		}
	}
	for _, global := range globals {
		visit(global.Type)
	}
	return result
}

// loadedStructTemplate finds the declaration of a retained generic struct in a
// package that this compilation loads. A type made from it has its methods and
// implementations; a restored layout has only fields.
func loadedStructTemplate(wire dynamicGlobalType, scope *pkgScope) *structTemplate {
	if len(wire.Args) == 0 || compilingDynamicGlobals == nil {
		return nil
	}
	record, found := compilingDynamicGlobals.nominals[wire.Class]
	if !found || record.Union || record.Origin != wire.Origin {
		return nil
	}
	seen := map[*pkgScope]bool{}
	var find func(*pkgScope) *structTemplate
	find = func(scope *pkgScope) *structTemplate {
		if scope == nil || seen[scope] {
			return nil
		}
		seen[scope] = true
		if template := scope.types.structTemplates[wire.Name]; template != nil && template.declaration == wire.Origin && template.prefix == record.Prefix {
			return template
		}
		for _, dependency := range scope.imports {
			if template := find(dependency); template != nil {
				return template
			}
		}
		return nil
	}
	return find(scope)
}

func restoreDynamicNominal(wire dynamicGlobalType, args []valType, scope *pkgScope) (*structLayout, error) {
	if compilingDynamicGlobals == nil {
		return nil, fmt.Errorf("retained global nominal declaration %s is unavailable", wire.Name)
	}
	record, found := compilingDynamicGlobals.nominals[wire.Class]
	if !found || record.Union || record.Name != wire.Name || record.Origin != wire.Origin {
		return nil, fmt.Errorf("retained global nominal declaration %s is unavailable", wire.Name)
	}
	if allStructs[wire.Class] != nil {
		return nil, fmt.Errorf("retained global nominal generation collides for %s", wire.Name)
	}
	if record.Error && !validNominalImage(record.Image) {
		return nil, fmt.Errorf("retained Error declaration %s requires its original method bodies", wire.Name)
	}
	if len(record.Parameters) != len(args) || len(record.Arguments) != len(args) {
		return nil, fmt.Errorf("retained global nominal arguments changed for %s", wire.Name)
	}
	layout := &structLayout{retained: true, name: record.Name, declaration: record.Origin, className: wire.Class,
		idPrefix: record.Prefix, positional: record.Positional, singleton: record.Singleton, implementsError: record.Error, captures: record.Captures}
	if record.Error {
		layout.foreignImage = record.Image
	}
	if len(args) != 0 {
		layout.template = &structTemplate{name: record.Name, declaration: record.Origin, prefix: record.Prefix,
			typeParams: record.Parameters, specs: map[string]*structLayout{wire.Class: layout}}
		layout.subst = map[string]valType{}
		for i, name := range record.Parameters {
			layout.subst[name] = args[i]
		}
	}
	// Reserve identity before restoring recursive fields. The ordinary nominal
	// emitter and loader still verify the complete class image/dependency graph.
	allStructs[wire.Class] = layout
	scope.structs[wire.Class] = layout
	complete := false
	defer func() {
		if !complete {
			delete(allStructs, wire.Class)
			delete(scope.structs, wire.Class)
		}
	}()
	for _, field := range record.Fields {
		typ, err := field.Type.restore(scope)
		if err != nil {
			return nil, err
		}
		layout.fields = append(layout.fields, structField{name: field.Name, typ: typ})
		if field.HashHandle {
			if kernelHashHandleFields == nil {
				kernelHashHandleFields = map[string]map[string]bool{}
			}
			if kernelHashHandleFields[layout.className] == nil {
				kernelHashHandleFields[layout.className] = map[string]bool{}
			}
			kernelHashHandleFields[layout.className][field.Name] = true
		}
	}
	if layout.foreignImage == "" {
		pendingStructs = append(pendingStructs, layout)
	}
	complete = true
	return layout, nil
}
