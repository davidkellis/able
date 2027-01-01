package ast

// Definitions

type StructFieldDefinition struct {
	nodeImpl

	Name      *Identifier    `json:"name,omitempty"`
	FieldType TypeExpression `json:"fieldType"`
}

func NewStructFieldDefinition(fieldType TypeExpression, name *Identifier) *StructFieldDefinition {
	return &StructFieldDefinition{nodeImpl: newNodeImpl(NodeStructFieldDefinition), Name: name, FieldType: fieldType}
}

type StructKind string

const (
	StructKindSingleton  StructKind = "singleton"
	StructKindNamed      StructKind = "named"
	StructKindPositional StructKind = "positional"
)

type StructDefinition struct {
	nodeImpl
	statementMarker

	ID            *Identifier              `json:"id"`
	GenericParams []*GenericParameter      `json:"genericParams,omitempty"`
	Fields        []*StructFieldDefinition `json:"fields"`
	WhereClause   []*WhereClauseConstraint `json:"whereClause,omitempty"`
	Kind          StructKind               `json:"kind"`
	IsPrivate     bool                     `json:"isPrivate,omitempty"`
}

func NewStructDefinition(id *Identifier, fields []*StructFieldDefinition, kind StructKind, genericParams []*GenericParameter, whereClause []*WhereClauseConstraint, isPrivate bool) *StructDefinition {
	return &StructDefinition{nodeImpl: newNodeImpl(NodeStructDefinition), ID: id, Fields: fields, Kind: kind, GenericParams: genericParams, WhereClause: whereClause, IsPrivate: isPrivate}
}

type StructFieldInitializer struct {
	nodeImpl

	Name        *Identifier `json:"name,omitempty"`
	Value       Expression  `json:"value"`
	IsShorthand bool        `json:"isShorthand"`
}

func NewStructFieldInitializer(value Expression, name *Identifier, isShorthand bool) *StructFieldInitializer {
	return &StructFieldInitializer{nodeImpl: newNodeImpl(NodeStructFieldInitializer), Name: name, Value: value, IsShorthand: isShorthand}
}

type StructLiteral struct {
	nodeImpl
	expressionMarker
	statementMarker

	StructType              *Identifier               `json:"structType,omitempty"`
	Fields                  []*StructFieldInitializer `json:"fields"`
	IsPositional            bool                      `json:"isPositional"`
	FunctionalUpdateSources []Expression              `json:"functionalUpdateSources,omitempty"`
	// UpdateOffsets[i] counts the Fields written before the i-th spread; nil
	// when every spread comes first. See Entries.
	UpdateOffsets []int            `json:"updateOffsets,omitempty"`
	TypeArguments []TypeExpression `json:"typeArguments,omitempty"`
	// Each stands for one initializer per field, in a derive rule only.
	Each *EachField `json:"each,omitempty"`
}

// EachField is `each field => value` in a struct literal of a derive rule.
type EachField struct {
	nodeImpl

	Binding *Identifier `json:"binding"`
	Value   Expression  `json:"value"`
}

func NewEachField(binding *Identifier, value Expression) *EachField {
	return &EachField{nodeImpl: newNodeImpl(NodeEachField), Binding: binding, Value: value}
}

func NewStructLiteral(fields []*StructFieldInitializer, isPositional bool, structType *Identifier, functionalUpdateSources []Expression, typeArgs []TypeExpression) *StructLiteral {
	return &StructLiteral{nodeImpl: newNodeImpl(NodeStructLiteral), StructType: structType, Fields: fields, IsPositional: isPositional, FunctionalUpdateSources: functionalUpdateSources, TypeArguments: typeArgs}
}

type UnionDefinition struct {
	nodeImpl
	statementMarker

	ID            *Identifier              `json:"id"`
	GenericParams []*GenericParameter      `json:"genericParams,omitempty"`
	Variants      []TypeExpression         `json:"variants"`
	WhereClause   []*WhereClauseConstraint `json:"whereClause,omitempty"`
	IsPrivate     bool                     `json:"isPrivate,omitempty"`
}

func NewUnionDefinition(id *Identifier, variants []TypeExpression, genericParams []*GenericParameter, whereClause []*WhereClauseConstraint, isPrivate bool) *UnionDefinition {
	return &UnionDefinition{nodeImpl: newNodeImpl(NodeUnionDefinition), ID: id, Variants: variants, GenericParams: genericParams, WhereClause: whereClause, IsPrivate: isPrivate}
}

type TypeAliasDefinition struct {
	nodeImpl
	statementMarker

	ID            *Identifier              `json:"id"`
	GenericParams []*GenericParameter      `json:"genericParams,omitempty"`
	TargetType    TypeExpression           `json:"targetType"`
	WhereClause   []*WhereClauseConstraint `json:"whereClause,omitempty"`
	IsPrivate     bool                     `json:"isPrivate,omitempty"`
}

func NewTypeAliasDefinition(id *Identifier, target TypeExpression, genericParams []*GenericParameter, whereClause []*WhereClauseConstraint, isPrivate bool) *TypeAliasDefinition {
	return &TypeAliasDefinition{nodeImpl: newNodeImpl(NodeTypeAliasDefinition), ID: id, TargetType: target, GenericParams: genericParams, WhereClause: whereClause, IsPrivate: isPrivate}
}

type FunctionParameter struct {
	nodeImpl

	Name      Pattern        `json:"name"`
	ParamType TypeExpression `json:"paramType,omitempty"`
}

func NewFunctionParameter(name Pattern, paramType TypeExpression) *FunctionParameter {
	return &FunctionParameter{nodeImpl: newNodeImpl(NodeFunctionParameter), Name: name, ParamType: paramType}
}

type FunctionDefinition struct {
	nodeImpl
	statementMarker

	ID                    *Identifier              `json:"id"`
	GenericParams         []*GenericParameter      `json:"genericParams,omitempty"`
	InferredGenericParams []*GenericParameter      `json:"inferredGenericParams,omitempty"`
	Params                []*FunctionParameter     `json:"params"`
	ReturnType            TypeExpression           `json:"returnType,omitempty"`
	Body                  *BlockExpression         `json:"body"`
	WhereClause           []*WhereClauseConstraint `json:"whereClause,omitempty"`
	IsMethodShorthand     bool                     `json:"isMethodShorthand"`
	IsPrivate             bool                     `json:"isPrivate"`
	// SelfByType marks a methods/impl function whose first parameter is
	// written as a type that resolves to the block's Self (`fn f(o: Options)`
	// in `methods Options`). Set by the runtime that resolved it.
	SelfByType bool `json:"-"`
}

func NewFunctionDefinition(id *Identifier, params []*FunctionParameter, body *BlockExpression, returnType TypeExpression, generics []*GenericParameter, whereClause []*WhereClauseConstraint, isMethodShorthand, isPrivate bool) *FunctionDefinition {
	if params == nil {
		params = make([]*FunctionParameter, 0)
	}
	return &FunctionDefinition{nodeImpl: newNodeImpl(NodeFunctionDefinition), ID: id, Params: params, Body: body, ReturnType: returnType, GenericParams: generics, WhereClause: whereClause, IsMethodShorthand: isMethodShorthand, IsPrivate: isPrivate}
}

type FunctionSignature struct {
	nodeImpl

	Name                  *Identifier              `json:"name"`
	GenericParams         []*GenericParameter      `json:"genericParams,omitempty"`
	InferredGenericParams []*GenericParameter      `json:"inferredGenericParams,omitempty"`
	Params                []*FunctionParameter     `json:"params"`
	ReturnType            TypeExpression           `json:"returnType,omitempty"`
	WhereClause           []*WhereClauseConstraint `json:"whereClause,omitempty"`
	DefaultImpl           *BlockExpression         `json:"defaultImpl,omitempty"`
}

func NewFunctionSignature(name *Identifier, params []*FunctionParameter, returnType TypeExpression, generics []*GenericParameter, whereClause []*WhereClauseConstraint, defaultImpl *BlockExpression) *FunctionSignature {
	if params == nil {
		params = make([]*FunctionParameter, 0)
	}
	return &FunctionSignature{nodeImpl: newNodeImpl(NodeFunctionSignature), Name: name, Params: params, ReturnType: returnType, GenericParams: generics, WhereClause: whereClause, DefaultImpl: defaultImpl}
}

type InterfaceDefinition struct {
	nodeImpl
	statementMarker

	ID              *Identifier              `json:"id"`
	GenericParams   []*GenericParameter      `json:"genericParams,omitempty"`
	SelfTypePattern TypeExpression           `json:"selfTypePattern,omitempty"`
	Signatures      []*FunctionSignature     `json:"signatures"`
	WhereClause     []*WhereClauseConstraint `json:"whereClause,omitempty"`
	BaseInterfaces  []TypeExpression         `json:"baseInterfaces,omitempty"`
	IsPrivate       bool                     `json:"isPrivate"`
}

func NewInterfaceDefinition(id *Identifier, signatures []*FunctionSignature, generics []*GenericParameter, selfTypePattern TypeExpression, whereClause []*WhereClauseConstraint, baseInterfaces []TypeExpression, isPrivate bool) *InterfaceDefinition {
	for _, signature := range signatures {
		if signature != nil {
			typeSelf(signature.Params)
		}
	}
	return &InterfaceDefinition{nodeImpl: newNodeImpl(NodeInterfaceDefinition), ID: id, Signatures: signatures, GenericParams: generics, SelfTypePattern: selfTypePattern, WhereClause: whereClause, BaseInterfaces: baseInterfaces, IsPrivate: isPrivate}
}

type ImplementationDefinition struct {
	nodeImpl
	statementMarker

	ImplName      *Identifier              `json:"implName,omitempty"`
	GenericParams []*GenericParameter      `json:"genericParams,omitempty"`
	InterfaceName *Identifier              `json:"interfaceName"`
	InterfaceArgs []TypeExpression         `json:"interfaceArgs,omitempty"`
	TargetType    TypeExpression           `json:"targetType"`
	Definitions   []*FunctionDefinition    `json:"definitions"`
	WhereClause   []*WhereClauseConstraint `json:"whereClause,omitempty"`
	IsPrivate     bool                     `json:"isPrivate,omitempty"`
	Derived       bool                     `json:"derived,omitempty"`
	DerivedFields []DerivedField           `json:"-"`
	// DerivedBounds are the interfaces that every one of DerivedFields needs;
	// nil means the implemented interface.
	DerivedBounds []TypeExpression `json:"-"`
	// DerivedRule says, for messages, which derive rule wrote the methods.
	DerivedRule string `json:"-"`
	// DerivedSingle are interfaces that at most one member of a union may have.
	// Each has the name of a member without fields that counts as one, if any.
	DerivedSingle []DerivedField `json:"-"`
	// KindField and MemberNames say how a derive writes a union:
	// `with field "type" { Circle: "circle" }`.
	KindField   *StringLiteral `json:"kindField,omitempty"`
	MemberNames []DerivedField `json:"memberNames,omitempty"`
	// I32Range marks the copy of an `impl I for Range T` for i32 ranges. That of
	// a named implementation has the name too.
	I32Range bool `json:"-"`
}

// DeriveRuleDefinition is `derive rule Interface Args for struct Parameter
// where each field: FieldBounds { Definitions }` (§10.2.7), or the same for a
// union, with a name for the field that says which member a value has. It
// declares nothing by itself: a derive of the interface instantiates it.
type DeriveRuleDefinition struct {
	nodeImpl
	statementMarker

	InterfaceName *Identifier      `json:"interfaceName"`
	InterfaceArgs []TypeExpression `json:"interfaceArgs,omitempty"`
	Parameter     *Identifier      `json:"parameter"`
	IsUnion       bool             `json:"isUnion,omitempty"`
	KindField     *Identifier      `json:"kindField,omitempty"`
	FieldBounds   []TypeExpression `json:"fieldBounds,omitempty"`
	// SingleBounds are the interfaces that at most one member may have:
	// `where one member: Interface`.
	SingleBounds []TypeExpression `json:"singleBounds,omitempty"`
	// EmptyBounds are those that the members without fields count as:
	// `empty member: Interface`.
	EmptyBounds []TypeExpression      `json:"emptyBounds,omitempty"`
	Definitions []*FunctionDefinition `json:"definitions"`
}

func NewDeriveRuleDefinition(interfaceName *Identifier, interfaceArgs []TypeExpression, parameter *Identifier, fieldBounds []TypeExpression, definitions []*FunctionDefinition) *DeriveRuleDefinition {
	return &DeriveRuleDefinition{nodeImpl: newNodeImpl(NodeDeriveRuleDefinition), InterfaceName: interfaceName, InterfaceArgs: interfaceArgs, Parameter: parameter, FieldBounds: fieldBounds, Definitions: definitions}
}

// Form is the keyword of the types that the rule is for.
func (r *DeriveRuleDefinition) Form() string {
	if r.IsUnion {
		return "union"
	}
	return "struct"
}

// EachStatement is `each field in T { ... }` in a derive rule: its body stands
// once for each field of the struct. In a rule for unions it stands once for
// each member that holds something, or with OfEmpty (`each empty member`) once
// for each struct without fields.
type EachStatement struct {
	nodeImpl
	statementMarker

	Binding *Identifier      `json:"binding"`
	OfEmpty bool             `json:"ofEmpty,omitempty"`
	Target  *Identifier      `json:"target"`
	Body    *BlockExpression `json:"body"`
}

func NewEachStatement(binding, target *Identifier, body *BlockExpression) *EachStatement {
	return &EachStatement{nodeImpl: newNodeImpl(NodeEachStatement), Binding: binding, Target: target, Body: body}
}

// DerivedField identifies a component used by a generated implementation.
// An empty name identifies a union member.
type DerivedField struct {
	Name string
	Type TypeExpression
}

func NewImplementationDefinition(interfaceName *Identifier, targetType TypeExpression, definitions []*FunctionDefinition, implName *Identifier, generics []*GenericParameter, interfaceArgs []TypeExpression, whereClause []*WhereClauseConstraint, isPrivate bool) *ImplementationDefinition {
	typeSelfOf(definitions)
	return &ImplementationDefinition{nodeImpl: newNodeImpl(NodeImplementationDefinition), InterfaceName: interfaceName, TargetType: targetType, Definitions: definitions, ImplName: implName, GenericParams: generics, InterfaceArgs: interfaceArgs, WhereClause: whereClause, IsPrivate: isPrivate}
}

type MethodsDefinition struct {
	nodeImpl
	statementMarker

	TargetType    TypeExpression           `json:"targetType"`
	GenericParams []*GenericParameter      `json:"genericParams,omitempty"`
	Definitions   []*FunctionDefinition    `json:"definitions"`
	WhereClause   []*WhereClauseConstraint `json:"whereClause,omitempty"`
	// I32Range marks the copy of a `methods Range T` for i32 ranges.
	I32Range bool `json:"-"`
}

func NewMethodsDefinition(targetType TypeExpression, definitions []*FunctionDefinition, generics []*GenericParameter, whereClause []*WhereClauseConstraint) *MethodsDefinition {
	typeSelfOf(definitions)
	return &MethodsDefinition{nodeImpl: newNodeImpl(NodeMethodsDefinition), TargetType: targetType, Definitions: definitions, GenericParams: generics, WhereClause: whereClause}
}

// Packages & imports

type PackageStatement struct {
	nodeImpl
	statementMarker

	NamePath  []*Identifier `json:"namePath"`
	IsPrivate bool          `json:"isPrivate,omitempty"`
}

func NewPackageStatement(namePath []*Identifier, isPrivate bool) *PackageStatement {
	return &PackageStatement{nodeImpl: newNodeImpl(NodePackageStatement), NamePath: namePath, IsPrivate: isPrivate}
}

type ImportSelector struct {
	nodeImpl

	Name *Identifier `json:"name"`
	// Member names a type-qualified function of Name: `import pkg.{Type.fn}`.
	Member *Identifier `json:"member,omitempty"`
	Alias  *Identifier `json:"alias,omitempty"`
}

func NewImportSelector(name *Identifier, alias *Identifier) *ImportSelector {
	return &ImportSelector{nodeImpl: newNodeImpl(NodeImportSelector), Name: name, Alias: alias}
}

type ImportStatement struct {
	nodeImpl
	statementMarker

	PackagePath []*Identifier     `json:"packagePath"`
	IsWildcard  bool              `json:"isWildcard"`
	Selectors   []*ImportSelector `json:"selectors,omitempty"`
	Alias       *Identifier       `json:"alias,omitempty"`
	// ForRule marks an import that a derive wrote for code of a rule: it may
	// name what is private to the package, and it brings names only, neither
	// implementations nor methods.
	ForRule bool `json:"-"`
}

func NewImportStatement(packagePath []*Identifier, isWildcard bool, selectors []*ImportSelector, alias *Identifier) *ImportStatement {
	return &ImportStatement{nodeImpl: newNodeImpl(NodeImportStatement), PackagePath: packagePath, IsWildcard: isWildcard, Selectors: selectors, Alias: alias}
}

// ReplaceStatement is `replace Target with Replacement` in a test (§17.4).
// The target is a function or, with Interface set, the unnamed implementation
// of Interface for Target. The statement holds until the end of its block.
type ReplaceStatement struct {
	nodeImpl
	statementMarker

	Function      Expression       `json:"function,omitempty"` // an identifier or member access
	InterfaceName *Identifier      `json:"interfaceName,omitempty"`
	InterfaceArgs []TypeExpression `json:"interfaceArgs,omitempty"`
	Target        TypeExpression   `json:"target,omitempty"`
	// Replacement is a lambda or the name of a function or implementation.
	Replacement Expression `json:"replacement"`
}

func NewReplaceStatement(function Expression, replacement Expression) *ReplaceStatement {
	return &ReplaceStatement{nodeImpl: newNodeImpl(NodeReplaceStatement), Function: function, Replacement: replacement}
}

type UsingDeclaration struct {
	nodeImpl
	statementMarker

	Implementations []*Identifier `json:"implementations"`
}

func NewUsingDeclaration(implementations []*Identifier) *UsingDeclaration {
	return &UsingDeclaration{nodeImpl: newNodeImpl(NodeUsingDeclaration), Implementations: implementations}
}

// ExportStatement exposes an existing public binding under this package's
// public surface. A named export re-exports a binding already in scope; a
// wildcard export exposes the public surface of PackagePath unchanged.
type ExportStatement struct {
	nodeImpl
	statementMarker

	Name        *Identifier   `json:"name,omitempty"`
	PackagePath []*Identifier `json:"packagePath,omitempty"`
	IsWildcard  bool          `json:"isWildcard"`
}

func NewExportStatement(name *Identifier, packagePath []*Identifier, isWildcard bool) *ExportStatement {
	return &ExportStatement{nodeImpl: newNodeImpl(NodeExportStatement), Name: name, PackagePath: packagePath, IsWildcard: isWildcard}
}

// Module root

type Module struct {
	nodeImpl

	Package *PackageStatement  `json:"package,omitempty"`
	Imports []*ImportStatement `json:"imports"`
	Exports []*ExportStatement `json:"exports,omitempty"`
	Body    []Statement        `json:"body"`
}

func NewModule(body []Statement, imports []*ImportStatement, pkg *PackageStatement) *Module {
	return &Module{nodeImpl: newNodeImpl(NodeModule), Package: pkg, Imports: imports, Body: body}
}

func NewModuleWithExports(body []Statement, imports []*ImportStatement, exports []*ExportStatement, pkg *PackageStatement) *Module {
	return &Module{nodeImpl: newNodeImpl(NodeModule), Package: pkg, Imports: imports, Exports: exports, Body: body}
}

// Statements

type ReturnStatement struct {
	nodeImpl
	statementMarker

	Argument Expression `json:"argument,omitempty"`
	// TailCall marks a `return` whose operand calls the function itself as its
	// last step (spec 7.4.6); the compiler sets it.
	TailCall bool `json:"-"`
}

func NewReturnStatement(argument Expression) *ReturnStatement {
	return &ReturnStatement{nodeImpl: newNodeImpl(NodeReturnStatement), Argument: argument}
}

type DynImportStatement struct {
	nodeImpl
	statementMarker

	PackagePath []*Identifier     `json:"packagePath"`
	IsWildcard  bool              `json:"isWildcard"`
	Selectors   []*ImportSelector `json:"selectors,omitempty"`
	Alias       *Identifier       `json:"alias,omitempty"`
}

func NewDynImportStatement(packagePath []*Identifier, isWildcard bool, selectors []*ImportSelector, alias *Identifier) *DynImportStatement {
	return &DynImportStatement{nodeImpl: newNodeImpl(NodeDynImportStatement), PackagePath: packagePath, IsWildcard: isWildcard, Selectors: selectors, Alias: alias}
}

// Host interop

type HostTarget string

const (
	HostTargetGo         HostTarget = "go"
	HostTargetCrystal    HostTarget = "crystal"
	HostTargetTypeScript HostTarget = "typescript"
	HostTargetPython     HostTarget = "python"
	HostTargetRuby       HostTarget = "ruby"
	HostTargetJava       HostTarget = "java"
)

type PreludeStatement struct {
	nodeImpl
	statementMarker

	Target HostTarget `json:"target"`
	Code   string     `json:"code"`
}

func NewPreludeStatement(target HostTarget, code string) *PreludeStatement {
	return &PreludeStatement{nodeImpl: newNodeImpl(NodePreludeStatement), Target: target, Code: code}
}

type ExternFunctionBody struct {
	nodeImpl
	statementMarker

	Target    HostTarget          `json:"target"`
	Signature *FunctionDefinition `json:"signature"`
	Body      string              `json:"body"`
}

func NewExternFunctionBody(target HostTarget, signature *FunctionDefinition, body string) *ExternFunctionBody {
	return &ExternFunctionBody{nodeImpl: newNodeImpl(NodeExternFunctionBody), Target: target, Signature: signature, Body: body}
}

// typeSelfOf gives the first parameter `self` of methods, `fn get(self)`, the
// type Self when it is written without one (spec 9.2).
func typeSelfOf(definitions []*FunctionDefinition) {
	for _, method := range definitions {
		if method != nil && !method.IsMethodShorthand {
			typeSelf(method.Params)
		}
	}
}

func typeSelf(params []*FunctionParameter) {
	if len(params) == 0 || params[0] == nil || params[0].ParamType != nil {
		return
	}
	if name, ok := params[0].Name.(*Identifier); ok && name != nil && name.Name == "self" {
		typ := Ty("Self")
		SetSpan(typ, name.Span())
		params[0].ParamType = typ
	}
}
