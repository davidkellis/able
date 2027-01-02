package typechecker

import (
	"able/interpreter-go/pkg/ast"
	"math/big"
)

// Type represents an Able v12 type understood by the checker.
type Type interface {
	Name() string
}

type PrimitiveKind string

const (
	PrimitiveNil        PrimitiveKind = "Nil"
	PrimitiveBool       PrimitiveKind = "Bool"
	PrimitiveChar       PrimitiveKind = "Char"
	PrimitiveString     PrimitiveKind = "String"
	PrimitiveInt        PrimitiveKind = "Int"
	PrimitiveFloat      PrimitiveKind = "Float"
	PrimitiveIoHandle   PrimitiveKind = "IoHandle"
	PrimitiveProcHandle PrimitiveKind = "ProcHandle"
)

type PrimitiveType struct {
	Kind PrimitiveKind
}

func (p PrimitiveType) Name() string { return string(p.Kind) }

type IntegerType struct {
	Suffix   string
	Literal  *big.Int
	Explicit bool
	open     *openNumber // open_lambda_numbers.go
}

func (i IntegerType) Name() string {
	return "Int:" + i.Suffix
}

type FloatType struct {
	Suffix string
	open   *openNumber
}

func (f FloatType) Name() string {
	return "Float:" + f.Suffix
}

// GenericParamSpec captures a generic parameter name and its interface constraints.
type GenericParamSpec struct {
	Name            string
	Constraints     []Type
	ConstraintNodes []ast.TypeExpression
	IsInferred      bool
	Places          int // open places of a constructor parameter, constructor_parameters.go
}

// WhereConstraintSpec records a where-clause constraint (e.g. `where T: Display`).
type WhereConstraintSpec struct {
	TypeParam       string
	Subject         Type
	Constraints     []Type
	ConstraintNodes []ast.TypeExpression
	places          int // of a constructor parameter that is the subject
}

type StructType struct {
	StructName string
	Package    string // that declares it; empty where only the name is known
	TypeParams []GenericParamSpec
	Fields     map[string]Type
	Positional []Type
	Where      []WhereConstraintSpec
	// Native runtime signatures supplement ordinary member resolution.
	nativeMembers map[string]FunctionType
}

func (s StructType) Name() string { return "Struct:" + s.StructName }

type StructInstanceType struct {
	StructName string
	Package    string // as in StructType
	Fields     map[string]Type
	Positional []Type
	TypeArgs   []Type
}

// sameStruct compares two structs by name and by the package that declares
// them, where both are known.
func sameStruct(name, pkg, otherName, otherPkg string) bool {
	return name == otherName && (pkg == otherPkg || pkg == "" || otherPkg == "")
}

// sameStructType reports types of one struct, whatever their arguments.
func sameStructType(a, b Type) bool {
	name, pkg, ok := structIdentity(a)
	otherName, otherPkg, otherOK := structIdentity(b)
	return ok && otherOK && sameStruct(name, pkg, otherName, otherPkg)
}

func (s StructInstanceType) Name() string { return "StructInstance:" + s.StructName }

type InterfaceType struct {
	InterfaceName   string
	Bases           []Type
	TypeParams      []GenericParamSpec
	Where           []WhereConstraintSpec
	Methods         map[string]FunctionType
	DefaultMethods  map[string]bool
	ownMethods      map[string]bool // Declared here rather than by a base.
	SelfTypePattern ast.TypeExpression
	Composite       bool // only constituents, no methods of its own (§10.1.5)
}

func (i InterfaceType) Name() string { return "Interface:" + i.InterfaceName }

type AliasType struct {
	AliasName   string
	TypeParams  []GenericParamSpec
	Target      Type
	Where       []WhereConstraintSpec
	Obligations []ConstraintObligation
	Definition  *ast.TypeAliasDefinition
}

func (a AliasType) Name() string {
	if a.AliasName == "" {
		return "Alias"
	}
	return "Alias:" + a.AliasName
}

type PackageType struct {
	Package        string
	Symbols        map[string]Type
	PrivateSymbols map[string]Type
	TypeNamespaces map[string]bool
}

func (p PackageType) Name() string {
	if p.Package == "" {
		return "Package:<unknown>"
	}
	return "Package:" + p.Package
}

type UnionType struct {
	UnionName  string
	TypeParams []GenericParamSpec
	Where      []WhereConstraintSpec
	Variants   []Type

	// A union's own variants, and those of types declared before it, mention
	// it without Variants. The declaration is shared by all its mentions, so
	// that complete can find them.
	declared  *UnionType
	arguments []Type
}

// complete is u with its variants, one level further into a recursive union.
func (u UnionType) complete() UnionType {
	if len(u.Variants) != 0 || u.declared == nil || len(u.declared.Variants) == 0 || len(u.arguments) != len(u.declared.TypeParams) {
		return u
	}
	return instantiateUnionTypeArgs(*u.declared, u.arguments)
}

func (u UnionType) Name() string { return "Union:" + u.UnionName }

type FunctionType struct {
	Params           []Type
	Return           Type
	TypeParams       []GenericParamSpec
	Where            []WhereConstraintSpec
	Obligations      []ConstraintObligation
	Definition       *ast.FunctionDefinition
	external         *ast.FunctionDefinition // the signature of an extern function
	boundReceivers   []boundFunctionReceiver
	receiverParam    string // Inferred namespace receiver; never a source type argument.
	receiverConcrete bool
	pooled           *pooledCallable // see member_nearness.go
	callback         *callbackUse    // see untyped_callbacks.go
	open             []openSource    // see later_types.go
}

type boundFunctionReceiver struct {
	parameter Type
	value     Type
}

func (f FunctionType) Name() string { return "Function" }

type FunctionOverloadType struct {
	Overloads []FunctionType
}

func (f FunctionOverloadType) Name() string { return "FunctionOverload" }

type FutureType struct {
	Result Type
}

func (f FutureType) Name() string { return "Future" }

type AppliedType struct {
	Base      Type
	Arguments []Type
}

func (a AppliedType) Name() string { return a.Base.Name() + "<applied>" }

type NullableType struct {
	Inner Type
}

func (n NullableType) Name() string { return "Nullable(" + n.Inner.Name() + ")" }

type UnionLiteralType struct {
	Members []Type
}

func (u UnionLiteralType) Name() string { return "UnionLiteral" }

type ImplementationSpec struct {
	ImplName                string
	InterfaceName           string
	Interface               InterfaceType
	TypeParams              []GenericParamSpec
	Target                  Type
	InterfaceArgs           []Type
	Methods                 map[string]FunctionType
	Where                   []WhereConstraintSpec
	MethodWhereClauseCounts map[string]int
	Obligations             []ConstraintObligation
	UnionVariants           []string
	IsBuiltin               bool
	Definition              *ast.ImplementationDefinition
	// Package is the declaring package of an imported implementation; empty
	// means the module being checked.
	Package string
	// methodNames has nameBit of each method of an exported implementation, the
	// interface's defaults included; 0 when unknown.
	methodNames uint64
	// HomePackage reports that Package also declares the interface or a type
	// the target names, so the implementation is visible everywhere (§13.5).
	HomePackage bool
}

type ImplementationNamespaceType struct {
	Impl *ImplementationSpec
}

func (i ImplementationNamespaceType) Name() string {
	if i.Impl != nil && i.Impl.ImplName != "" {
		return "Implementation:" + i.Impl.ImplName
	}
	return "Implementation"
}

func isNamedImplementationNamespaceType(typ Type) bool {
	namespace, ok := typ.(ImplementationNamespaceType)
	return ok && namespace.Impl != nil && namespace.Impl.ImplName != ""
}

// sameNamedImplementation reports two bindings of one named implementation,
// as when it is imported directly and through a re-export.
func sameNamedImplementation(a, b Type) bool {
	left, ok := a.(ImplementationNamespaceType)
	right, both := b.(ImplementationNamespaceType)
	return ok && both && left.Impl != nil && right.Impl != nil && left.Impl.Definition != nil && left.Impl.Definition == right.Impl.Definition
}

type MethodSetSpec struct {
	TypeParams    []GenericParamSpec
	Target        Type
	Methods       map[string]FunctionType
	Overloads     map[string][]MethodOverloadSpec
	TypeQualified map[string]bool
	Where         []WhereConstraintSpec
	Obligations   []ConstraintObligation
	Definition    *ast.MethodsDefinition
	// Package is the declaring package; empty means the module being checked.
	Package string
	// HomePackage reports that Package also defines the target's nominal type
	// (always true for able.kernel). Such method sets are visible wherever a
	// value of the type is used (§9.4).
	HomePackage bool
}

// MethodOverloadSpec preserves the callable and invocation form for each
// declaration in an inherent methods block. Names are descriptive metadata;
// overload resolution uses the complete signature and exact declaration.
type MethodOverloadSpec struct {
	Function      FunctionType
	TypeQualified bool
}

type ConstraintObligation struct {
	Owner      string
	TypeParam  string
	Constraint Type
	Subject    Type
	Context    string
	Node       ast.Node
	// designations are the `using` designations in effect where the
	// obligation arose, for proofs deferred to the end of the module.
	designations *designationSet
	// open lists the called function's type parameters that nothing fixed.
	open []string
	// arguments are the call's type arguments, for a message: "..." where open.
	arguments []string
	// places marks a bound on a constructor parameter: Subject is a constructor.
	places int
	// undetermined marks an obligation of a call that does not fix the type
	// parameter it is about.
	undetermined bool
}

type TypeParameterType struct {
	ParameterName string
}

func (t TypeParameterType) Name() string { return "TypeParam:" + t.ParameterName }

type ArrayType struct {
	Element Type
}

func (a ArrayType) Name() string {
	if a.Element == nil || isUnknownType(a.Element) {
		return "Array[unknown]"
	}
	return "Array[" + a.Element.Name() + "]"
}

type MapType struct {
	Key   Type
	Value Type
}

func (m MapType) Name() string {
	return "Map"
}

type RangeType struct {
	Element Type
	Bounds  []Type
}

func (r RangeType) Name() string {
	elem := "unknown"
	if r.Element != nil && !isUnknownType(r.Element) {
		elem = r.Element.Name()
	}
	return "Range[" + elem + "]"
}

type IteratorType struct {
	Element Type
}

func (i IteratorType) Name() string {
	elem := "unknown"
	if i.Element != nil && !isUnknownType(i.Element) {
		elem = i.Element.Name()
	}
	return "Iterator[" + elem + "]"
}

type UnknownType struct{}

func (UnknownType) Name() string { return "Unknown" }
