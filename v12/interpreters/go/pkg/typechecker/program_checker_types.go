package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// ModuleDiagnostic ties a diagnostic to the package/files that produced it.
type ModuleDiagnostic struct {
	Package    string
	Files      []string
	Diagnostic Diagnostic
	Source     SourceHint
	Notes      []NoteHint
}

// SourceHint provides a best-effort reference to the originating file.
type SourceHint struct {
	Path      string
	Line      int
	Column    int
	EndLine   int
	EndColumn int
}

// DescribeModuleDiagnostic formats a module diagnostic for human-readable output.
func DescribeModuleDiagnostic(diag ModuleDiagnostic) string {
	message := diag.Diagnostic.Message
	warning := diag.Diagnostic.Severity == SeverityWarning
	if warning {
		message = strings.TrimPrefix(message, "typechecker: ")
	} else if diag.Package != "" {
		message = fmt.Sprintf("%s: %s", diag.Package, message)
	}
	location := formatSourceHint(diag.Source)
	if location == "" && len(diag.Files) > 0 {
		location = fmt.Sprintf("e.g., %s", diag.Files[0])
	}
	prefix := "typechecker: "
	if warning {
		prefix = "warning: " // `warning: main.able:4:3 ...`: nothing failed
	}
	text := prefix + message
	if location != "" {
		text = fmt.Sprintf("%s%s %s", prefix, location, message)
	}
	for _, note := range diag.Notes {
		text += "\n" + strings.TrimSpace("note: "+formatSourceHint(note.Source)) + " " + note.Message
	}
	return text
}

func formatSourceHint(hint SourceHint) string {
	path := strings.TrimSpace(hint.Path)
	line := hint.Line
	column := hint.Column
	switch {
	case path != "" && line > 0 && column > 0:
		return fmt.Sprintf("%s:%d:%d", path, line, column)
	case path != "" && line > 0:
		return fmt.Sprintf("%s:%d", path, line)
	case path != "":
		return path
	case line > 0 && column > 0:
		return fmt.Sprintf("line %d, column %d", line, column)
	case line > 0:
		return fmt.Sprintf("line %d", line)
	default:
		return ""
	}
}

// withoutRepeats keeps the first of several equal messages at one place. The
// checker may visit an expression more than once, for example a block argument
// tried against each overload.
func withoutRepeats(diagnostics []ModuleDiagnostic) []ModuleDiagnostic {
	type key struct {
		source   SourceHint
		severity DiagnosticSeverity
		message  string
	}
	seen := map[key]bool{}
	var kept []ModuleDiagnostic
	for _, diag := range diagnostics {
		id := key{diag.Source, diag.Diagnostic.Severity, diag.Diagnostic.Message}
		if diag.Source.Path != "" && diag.Source.Line > 0 {
			if seen[id] {
				continue
			}
			seen[id] = true
		}
		kept = append(kept, diag)
	}
	return kept
}

// ExportedSymbolSummary summarises a binding exposed by a package.
type ExportedSymbolSummary struct {
	Type       string `json:"type"`
	Visibility string `json:"visibility"`
}

// ExportedGenericParamSummary summarises a generic parameter and its constraints.
type ExportedGenericParamSummary struct {
	Name        string   `json:"name"`
	Constraints []string `json:"constraints,omitempty"`
}

// ExportedWhereConstraintSummary records a where-clause requirement.
type ExportedWhereConstraintSummary struct {
	TypeParam   string   `json:"typeParam"`
	Constraints []string `json:"constraints,omitempty"`
}

// ExportedObligationSummary captures solver obligations that arose while collecting exports.
type ExportedObligationSummary struct {
	Owner      string `json:"owner,omitempty"`
	TypeParam  string `json:"typeParam"`
	Constraint string `json:"constraint"`
	Subject    string `json:"subject"`
	Context    string `json:"context,omitempty"`
}

// ExportedFunctionSummary describes the callable surface of a function or method.
type ExportedFunctionSummary struct {
	Parameters  []string                         `json:"parameters,omitempty"`
	ReturnType  string                           `json:"returnType"`
	TypeParams  []ExportedGenericParamSummary    `json:"typeParams,omitempty"`
	Where       []ExportedWhereConstraintSummary `json:"where,omitempty"`
	Obligations []ExportedObligationSummary      `json:"obligations,omitempty"`
}

// ExportedStructSummary summarises a public struct definition.
type ExportedStructSummary struct {
	TypeParams []ExportedGenericParamSummary    `json:"typeParams,omitempty"`
	Fields     map[string]string                `json:"fields,omitempty"`
	Positional []string                         `json:"positional,omitempty"`
	Where      []ExportedWhereConstraintSummary `json:"where,omitempty"`
}

// ExportedInterfaceSummary summarises a public interface definition.
type ExportedInterfaceSummary struct {
	TypeParams []ExportedGenericParamSummary      `json:"typeParams,omitempty"`
	Methods    map[string]ExportedFunctionSummary `json:"methods,omitempty"`
	Where      []ExportedWhereConstraintSummary   `json:"where,omitempty"`
}

// ExportedImplementationSummary summarises a public impl block.
type ExportedImplementationSummary struct {
	ImplName      string                             `json:"implName,omitempty"`
	InterfaceName string                             `json:"interface"`
	Target        string                             `json:"target"`
	InterfaceArgs []string                           `json:"interfaceArgs,omitempty"`
	TypeParams    []ExportedGenericParamSummary      `json:"typeParams,omitempty"`
	Methods       map[string]ExportedFunctionSummary `json:"methods,omitempty"`
	Where         []ExportedWhereConstraintSummary   `json:"where,omitempty"`
	Obligations   []ExportedObligationSummary        `json:"obligations,omitempty"`
}

// ExportedMethodSetSummary summarises a public methods block.
type ExportedMethodSetSummary struct {
	TypeParams  []ExportedGenericParamSummary      `json:"typeParams,omitempty"`
	Target      string                             `json:"target"`
	Methods     map[string]ExportedFunctionSummary `json:"methods,omitempty"`
	Where       []ExportedWhereConstraintSummary   `json:"where,omitempty"`
	Obligations []ExportedObligationSummary        `json:"obligations,omitempty"`
}

// PackageSummary captures the public API surface exported by a package.
type PackageSummary struct {
	Name            string                              `json:"name"`
	Visibility      string                              `json:"visibility"`
	Symbols         map[string]ExportedSymbolSummary    `json:"symbols"`
	PrivateSymbols  map[string]ExportedSymbolSummary    `json:"privateSymbols"`
	Structs         map[string]ExportedStructSummary    `json:"structs"`
	Interfaces      map[string]ExportedInterfaceSummary `json:"interfaces"`
	Functions       map[string]ExportedFunctionSummary  `json:"functions"`
	Implementations []ExportedImplementationSummary     `json:"implementations"`
	MethodSets      []ExportedMethodSetSummary          `json:"methodSets"`
}

// CheckResult aggregates diagnostics and package summaries for a program check.
type CheckResult struct {
	Diagnostics []ModuleDiagnostic
	Packages    map[string]PackageSummary
	Inferred    map[string]InferenceMap
	// LaterUse holds, per package, declarations typed by later uses (§5.1.2).
	LaterUse map[string]InferenceMap
	// Bound holds, per package, the bounds that supply members of values typed
	// by type parameters (§9.4).
	Bound map[string]BoundReceiverMap
	// Replacements lists what the `replace` statements of the tests name (§17.4).
	Replacements []Replacement
	Literals     map[string]LiteralTypeMap
	// Returns holds, per package, what InferredReturns gives.
	Returns map[string]LiteralTypeMap
	// Instances has the facts about functions with untyped parameters.
	Instances []*UntypedInstance
	// Failures maps each package to what `!`, `!!` and `or` in generic code take
	// for a failure.
	Failures map[string]map[ast.Node]DeclaredFailure
	// DroppedAssignments maps each package to the assignments in generic code
	// that end a callable and whose value is dropped (spec 4.1.7), with their files.
	DroppedAssignments map[string]map[*ast.AssignmentExpression]string
	Methods            map[string]MethodSelectionMap
	Calls              map[string]CallableSelectionMap
	Coverage           map[string]PatternCoverageMap
}

type packageExports struct {
	module  *ast.Module
	origins map[ast.Node]string
	// nominals are the struct, union and interface names the package declares.
	nominals   map[string]struct{}
	name       string
	visibility string
	symbols    map[string]Type
	private    map[string]Type
	imports    []string
	// dependencies also lists the imports inside blocks and the re-exports.
	dependencies []string
	impls        []ImplementationSpec
	// interfacePackages has the interfacePackage of each of impls, once asked.
	interfacePackages []string
	// exposed caches exposedImplementations.
	exposed        []ImplementationSpec
	methodSets     []MethodSetSpec
	wildcards      []string // packages re-exported with `export * from`
	structs        map[string]StructType
	interfaces     map[string]InterfaceType
	functions      map[string]FunctionType
	typeNamespaces map[string]bool
	// methodFunctions are the symbols that are functions of `methods` blocks, as
	// combineMethodFunctions takes them.
	methodFunctions map[string]Type
	// declared lists the public names the package declares itself; methods
	// are also symbols but are reached through their receiver.
	declared []string
}

type aliasDeclInfo struct {
	node    ast.Node
	origins map[ast.Node]string
	path    string
}

// HasErrors reports whether any diagnostic is an error. Warnings are reported
// but do not stop a program from running.
func HasErrors(diagnostics []ModuleDiagnostic) bool {
	for _, diagnostic := range diagnostics {
		if diagnostic.Diagnostic.Severity != SeverityWarning {
			return true
		}
	}
	return false
}
