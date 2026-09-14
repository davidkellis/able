package programlower

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
)

// ProgramClosureCoverage compares a frozen image with the complete module
// graph that must be available before a semantic instance starts.
type ProgramClosureCoverage struct {
	Modules                int
	ExpectedFunctions      int
	CataloguedFunctions    int
	ExpectedDefinitions    int
	CataloguedDefinitions  int
	ExpectedGlobals        int
	CataloguedGlobals      int
	ExpectedInitializers   int
	CataloguedInitializers int
	UnfrozenInitializers   int
	MissingFunctions       []string
	MissingDefinitions     []string
}

// Complete reports whether all executable declarations in the loaded program
// are represented in the image.
func (c ProgramClosureCoverage) Complete() bool {
	return c.Modules > 0 &&
		c.ExpectedFunctions == c.CataloguedFunctions &&
		c.ExpectedDefinitions == c.CataloguedDefinitions &&
		c.ExpectedGlobals == c.CataloguedGlobals &&
		c.ExpectedInitializers == c.CataloguedInitializers &&
		c.UnfrozenInitializers == 0 &&
		len(c.MissingFunctions) == 0 &&
		len(c.MissingDefinitions) == 0
}

// AuditProgramClosure prevents a package-local image from being mistaken for
// a whole-program image. It is deliberately independent of call reachability:
// M2's contract freezes the complete loaded program before instance creation.
func AuditProgramClosure(loaded *driver.Program, image *semanticabi.ProgramImage) (ProgramClosureCoverage, error) {
	if loaded == nil || loaded.Entry == nil || len(loaded.Modules) == 0 {
		return ProgramClosureCoverage{}, fmt.Errorf("semanticabi program lowering: loaded program is empty")
	}
	if image == nil {
		return ProgramClosureCoverage{}, fmt.Errorf("semanticabi program lowering: program image is nil")
	}
	actualFunctions, actualDefinitions, err := imageCatalogues(image)
	if err != nil {
		return ProgramClosureCoverage{}, err
	}
	coverage := ProgramClosureCoverage{
		Modules:                len(loaded.Modules),
		CataloguedFunctions:    len(actualFunctions),
		CataloguedDefinitions:  len(actualDefinitions),
		CataloguedGlobals:      len(image.Globals),
		CataloguedInitializers: len(image.Initializers),
	}
	expectedFunctions := make(map[string]struct{})
	expectedDefinitions := make(map[string]struct{})
	for _, module := range loaded.Modules {
		if module == nil || module.AST == nil || module.Package == "" {
			return ProgramClosureCoverage{}, fmt.Errorf("semanticabi program lowering: loaded module is incomplete")
		}
		collectModuleClosure(module, expectedFunctions, expectedDefinitions, &coverage)
	}
	coverage.ExpectedFunctions = len(expectedFunctions)
	coverage.ExpectedDefinitions = len(expectedDefinitions)
	if coverage.ExpectedInitializers > coverage.CataloguedInitializers {
		coverage.UnfrozenInitializers = coverage.ExpectedInitializers - coverage.CataloguedInitializers
	}
	coverage.MissingFunctions = missingCatalogueEntries(expectedFunctions, actualFunctions)
	coverage.MissingDefinitions = missingCatalogueEntries(expectedDefinitions, actualDefinitions)
	return coverage, nil
}

// ValidateProgramClosure returns a compact preflight error when an image does
// not own the entire loaded program.
func ValidateProgramClosure(loaded *driver.Program, image *semanticabi.ProgramImage) error {
	coverage, err := AuditProgramClosure(loaded, image)
	if err != nil {
		return err
	}
	if coverage.Complete() {
		return nil
	}
	return fmt.Errorf(
		"semanticabi program lowering: incomplete whole-program image: modules=%d functions=%d/%d definitions=%d/%d unfrozen_initializers=%d missing_functions=%s missing_definitions=%s",
		coverage.Modules,
		coverage.CataloguedFunctions,
		coverage.ExpectedFunctions,
		coverage.CataloguedDefinitions,
		coverage.ExpectedDefinitions,
		coverage.UnfrozenInitializers,
		compactMissing(coverage.MissingFunctions),
		compactMissing(coverage.MissingDefinitions),
	)
}

func imageCatalogues(image *semanticabi.ProgramImage) (map[string]struct{}, map[string]struct{}, error) {
	functions := make(map[string]struct{}, len(image.Functions))
	for _, function := range image.Functions {
		pkg, err := imageString(image, function.Package)
		if err != nil {
			return nil, nil, err
		}
		qualified, err := imageString(image, function.QualifiedName)
		if err != nil {
			return nil, nil, err
		}
		addClosureOccurrence(functions, pkg, qualified)
	}
	definitions := make(map[string]struct{}, len(image.Definitions))
	for _, definition := range image.Definitions {
		pkg, err := imageString(image, definition.Package)
		if err != nil {
			return nil, nil, err
		}
		name, err := imageString(image, definition.Name)
		if err != nil {
			return nil, nil, err
		}
		definitions[definitionKey(definition.Kind, pkg, name)] = struct{}{}
	}
	return functions, definitions, nil
}

func collectModuleClosure(module *driver.Module, functions, definitions map[string]struct{}, coverage *ProgramClosureCoverage) {
	for _, statement := range module.AST.Body {
		switch value := statement.(type) {
		case *ast.FunctionDefinition:
			addExpectedFunction(functions, module.Package, "", value)
		case *ast.StructDefinition:
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionStruct, module.Package, identifierName(value.ID))
		case *ast.UnionDefinition:
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionUnion, module.Package, identifierName(value.ID))
		case *ast.TypeAliasDefinition:
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionTypeAlias, module.Package, identifierName(value.ID))
		case *ast.InterfaceDefinition:
			owner := identifierName(value.ID)
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionInterface, module.Package, owner)
			for _, signature := range value.Signatures {
				if signature != nil {
					addExpectedDefinition(definitions, semanticabi.ProgramDefinitionFunctionSignature, module.Package, qualifiedName(owner, identifierName(signature.Name)))
					if signature.DefaultImpl != nil && signature.Name != nil {
						addClosureOccurrence(functions,
							module.Package,
							"default:"+qualifiedName(
								owner,
								signature.Name.Name,
							),
						)
					}
				}
			}
		case *ast.ImplementationDefinition:
			provenance := implementationProvenance(value)
			name := provenance
			if value.ImplName != nil {
				name = value.ImplName.Name
			}
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionImplementation, module.Package, name)
			for _, function := range value.Definitions {
				addExpectedFunction(functions, module.Package, provenance, function)
			}
		case *ast.MethodsDefinition:
			owner := typeName(value.TargetType)
			addExpectedDefinition(definitions, semanticabi.ProgramDefinitionMethods, module.Package, "methods:"+owner)
			for _, function := range value.Definitions {
				addExpectedFunction(functions, module.Package, owner, function)
			}
		case *ast.ExternFunctionBody:
			if value.Signature != nil {
				addExpectedDefinition(definitions, semanticabi.ProgramDefinitionExtern, module.Package, identifierName(value.Signature.ID))
			}
		default:
			if isExecutableTopLevel(statement) {
				coverage.ExpectedInitializers++
				if _, _, ok := topLevelGlobal(statement); ok {
					coverage.ExpectedGlobals++
				}
			}
		}
	}
}

func addExpectedFunction(catalogue map[string]struct{}, pkg, owner string, function *ast.FunctionDefinition) {
	if function == nil || function.ID == nil {
		return
	}
	addClosureOccurrence(catalogue, pkg, qualifiedName(owner, function.ID.Name))
}

func addExpectedDefinition(catalogue map[string]struct{}, kind semanticabi.ProgramDefinitionKind, pkg, name string) {
	if name == "" {
		return
	}
	catalogue[definitionKey(kind, pkg, name)] = struct{}{}
}

func identifierName(identifier *ast.Identifier) string {
	if identifier == nil {
		return ""
	}
	return identifier.Name
}

func closureKey(pkg, name string) string {
	return pkg + "\x00" + name
}

func addClosureOccurrence(catalogue map[string]struct{}, pkg, name string) {
	key := closureKey(pkg, name)
	if _, exists := catalogue[key]; !exists {
		catalogue[key] = struct{}{}
		return
	}
	for ordinal := 2; ; ordinal++ {
		occurrence := fmt.Sprintf("%s\x00#%d", key, ordinal)
		if _, exists := catalogue[occurrence]; !exists {
			catalogue[occurrence] = struct{}{}
			return
		}
	}
}

func definitionKey(kind semanticabi.ProgramDefinitionKind, pkg, name string) string {
	return fmt.Sprintf("%d\x00%s\x00%s", kind, pkg, name)
}

func imageString(image *semanticabi.ProgramImage, index uint32) (string, error) {
	if index == semanticabi.NoIndex || int(index) >= len(image.Strings) {
		return "", fmt.Errorf("semanticabi program lowering: invalid image string index %d", index)
	}
	return image.Strings[index], nil
}

func missingCatalogueEntries(expected, actual map[string]struct{}) []string {
	missing := make([]string, 0)
	for key := range expected {
		if _, ok := actual[key]; ok {
			continue
		}
		missing = append(missing, strings.ReplaceAll(key, "\x00", ":"))
	}
	sort.Strings(missing)
	return missing
}

func compactMissing(missing []string) string {
	const limit = 3
	if len(missing) == 0 {
		return "none"
	}
	if len(missing) <= limit {
		return strings.Join(missing, ",")
	}
	return fmt.Sprintf("%s,+%d", strings.Join(missing[:limit], ","), len(missing)-limit)
}
