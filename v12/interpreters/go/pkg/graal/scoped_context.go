package graal

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Retain parser/compiler inputs, never resolved AST pointers or mutable output
// caches. Recompiling these inputs preserves the original generation's names,
// nominal identities and live storage locations without replaying initialization.
type scopedCompilerContext struct {
	Version      int                         `json:"version"`
	File         string                      `json:"file"`
	Origins      map[string]string           `json:"origins"`
	Globals      scopedGlobalInputs          `json:"globals"`
	Available    map[string]scopedTypeImport `json:"available,omitempty"`
	Retained     map[string]scopedTypeImport `json:"retained,omitempty"`
	EvalFile     string                      `json:"eval_file,omitempty"`
	EvalBindings []string                    `json:"eval_bindings,omitempty"`
	Unit         *dynamicUnit                `json:"unit,omitempty"`
}

type scopedGlobalInputs struct {
	Files       map[string]bool                 `json:"files"`
	Origins     map[string]string               `json:"origins,omitempty"`
	Prior       map[string]dynamicGlobal        `json:"prior,omitempty"`
	Nominals    map[string]dynamicNominalLayout `json:"nominals,omitempty"`
	Prefixes    map[string]string               `json:"prefixes,omitempty"`
	Callables   []string                        `json:"callables,omitempty"`
	Unavailable map[string]bool                 `json:"unavailable,omitempty"`
}

type scopedTypeImport struct {
	Package      string `json:"package"`
	Declarations string `json:"declarations"`
	Imports      string `json:"imports"`
}

func captureScopedCompilerContext() *scopedCompilerContext {
	declaration, globals := dynamicDeclarationContext, compilingDynamicGlobals
	if declaration == nil || globals == nil || len(globals.producerFunctions) != 0 {
		return nil
	}
	image := &scopedCompilerContext{Version: 1, File: declaration.file, Origins: declaration.origins,
		Globals:  scopedGlobalInputs{globals.files, globals.origins, globals.prior, globals.nominals, globals.prefixes, globals.callables, globals.unavailable},
		EvalFile: dynamicEvaluationFile, EvalBindings: dynamicEvaluationBindings, Unit: compilingUnit}
	if imports := incomingDynamicTypeImports; imports != nil {
		save := func(records map[string]dynamicTypeImport) map[string]scopedTypeImport {
			result := map[string]scopedTypeImport{}
			for key, record := range records {
				result[key] = scopedTypeImport{record.pkg, record.declarations, record.imports}
			}
			return result
		}
		image.Available, image.Retained = save(imports.available), save(imports.retained)
	}
	// Compilation extends the working prefix/nominal maps. The snapshot must keep
	// their input state, not an alias subsequently changed by those extensions.
	body, err := json.Marshal(image)
	if err != nil {
		return nil
	}
	var frozen scopedCompilerContext
	if json.Unmarshal(body, &frozen) != nil {
		return nil
	}
	return &frozen
}

func restoreScopedCompilerContext(image *scopedCompilerContext) (func(), error) {
	noop := func() {}
	if image == nil {
		return noop, nil
	}
	if image.Version != 1 || image.File == "" || !image.Globals.Files[image.File] {
		return noop, fmt.Errorf("invalid retained compiler context")
	}
	previousGlobals, previousDeclarations, previousImports := compilingDynamicGlobals, dynamicDeclarationContext, incomingDynamicTypeImports
	previousEval, previousBindings, previousUnit := dynamicEvaluationFile, dynamicEvaluationBindings, compilingUnit
	globals := image.Globals
	nominals := map[string]dynamicNominalLayout{}
	for name, layout := range globals.Nominals {
		nominals[name] = layout
	}
	for name, layout := range incomingDynamicGeneric.Nominals {
		if prior, found := nominals[name]; found {
			left, _ := json.Marshal(prior)
			right, _ := json.Marshal(layout)
			if !bytes.Equal(left, right) {
				return noop, fmt.Errorf("retained generic nominal generation collides for %s", layout.Name)
			}
		}
		nominals[name] = layout
	}
	compilingDynamicGlobals = &dynamicGlobalContext{files: globals.Files, origins: globals.Origins, prior: globals.Prior,
		nominals: nominals, prefixes: globals.Prefixes, callables: globals.Callables, unavailable: globals.Unavailable}
	dynamicDeclarationContext = &struct {
		file    string
		origins map[string]string
	}{image.File, image.Origins}
	if image.Available != nil || image.Retained != nil {
		restore := func(records map[string]scopedTypeImport) map[string]dynamicTypeImport {
			result := map[string]dynamicTypeImport{}
			for key, record := range records {
				result[key] = dynamicTypeImport{record.Package, record.Declarations, record.Imports}
			}
			return result
		}
		incomingDynamicTypeImports = &dynamicTypeImportContext{available: restore(image.Available), retained: restore(image.Retained), used: map[string]dynamicTypeImport{}, scopes: map[string]*pkgScope{}, loading: map[string]bool{}}
	} else {
		incomingDynamicTypeImports = nil
	}
	dynamicEvaluationFile, dynamicEvaluationBindings = image.EvalFile, image.EvalBindings
	compilingUnit = image.Unit
	return func() {
		compilingDynamicGlobals, dynamicDeclarationContext, incomingDynamicTypeImports = previousGlobals, previousDeclarations, previousImports
		dynamicEvaluationFile, dynamicEvaluationBindings = previousEval, previousBindings
		compilingUnit = previousUnit
	}, nil
}
