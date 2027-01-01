package ast

// Patterns

type Pattern interface {
	Node
	patternNode()
}

type patternMarker struct{}

func (patternMarker) patternNode() {}

type WildcardPattern struct {
	nodeImpl
	patternMarker
	assignmentTargetMarker
}

func NewWildcardPattern() *WildcardPattern {
	return &WildcardPattern{nodeImpl: newNodeImpl(NodeWildcardPattern)}
}

type LiteralPattern struct {
	nodeImpl
	patternMarker
	assignmentTargetMarker

	Literal Literal `json:"literal"`
}

func NewLiteralPattern(literal Literal) *LiteralPattern {
	return &LiteralPattern{nodeImpl: newNodeImpl(NodeLiteralPattern), Literal: literal}
}

type StructPatternField struct {
	nodeImpl

	FieldName      *Identifier    `json:"fieldName,omitempty"`
	Pattern        Pattern        `json:"pattern"`
	Binding        *Identifier    `json:"binding,omitempty"`
	TypeAnnotation TypeExpression `json:"typeAnnotation,omitempty"`
	Tests          bool           `json:"-"` // see TypedPattern
}

func NewStructPatternField(pattern Pattern, fieldName *Identifier, binding *Identifier, typeAnnotation TypeExpression) *StructPatternField {
	return &StructPatternField{nodeImpl: newNodeImpl(NodeStructPatternField), FieldName: fieldName, Pattern: pattern, Binding: binding, TypeAnnotation: typeAnnotation}
}

type StructPattern struct {
	nodeImpl
	patternMarker
	assignmentTargetMarker

	StructType   *Identifier           `json:"structType,omitempty"`
	Fields       []*StructPatternField `json:"fields"`
	IsPositional bool                  `json:"isPositional"`
}

func NewStructPattern(fields []*StructPatternField, isPositional bool, structType *Identifier) *StructPattern {
	return &StructPattern{nodeImpl: newNodeImpl(NodeStructPattern), StructType: structType, Fields: fields, IsPositional: isPositional}
}

type ArrayPattern struct {
	nodeImpl
	patternMarker
	assignmentTargetMarker

	Elements    []Pattern `json:"elements"`
	RestPattern Pattern   `json:"restPattern,omitempty"`
}

func NewArrayPattern(elements []Pattern, rest Pattern) *ArrayPattern {
	return &ArrayPattern{nodeImpl: newNodeImpl(NodeArrayPattern), Elements: elements, RestPattern: rest}
}

type TypedPattern struct {
	nodeImpl
	patternMarker
	assignmentTargetMarker

	Pattern        Pattern        `json:"pattern"`
	TypeAnnotation TypeExpression `json:"typeAnnotation"`
	// Tests is set where the pattern tests for the type and converts nothing
	// (MarkPatternTests).
	Tests bool `json:"-"`
}

func NewTypedPattern(pattern Pattern, typeAnnotation TypeExpression) *TypedPattern {
	return &TypedPattern{nodeImpl: newNodeImpl(NodeTypedPattern), Pattern: pattern, TypeAnnotation: typeAnnotation}
}

// NamedTypePattern is the pattern that the plain name of a type stands for in a
// clause: `_: Circle`, and for a generic struct, whose type arguments the value
// settles, `Box {}` (`Pair { _, _ }` with two positional fields).
func NamedTypePattern(name *Identifier, generic bool, positional int) Pattern {
	var pattern Pattern
	if generic {
		fields := make([]*StructPatternField, positional)
		for i := range fields {
			fields[i] = NewStructPatternField(NewWildcardPattern(), nil, nil, nil)
			SetSpan(fields[i], name.Span())
		}
		pattern = NewStructPattern(fields, positional != 0, name)
	} else {
		typ := Ty(name.Name)
		SetSpan(typ, name.Span())
		pattern = NewTypedPattern(NewWildcardPattern(), typ)
		MarkPatternTests(pattern, true)
	}
	SetSpan(pattern, name.Span())
	return pattern
}

// AnyArrayPattern is the pattern that the name `Array` stands for in a clause.
func AnyArrayPattern(name *Identifier) Pattern {
	pattern := NewArrayPattern(nil, NewWildcardPattern())
	SetSpan(pattern, name.Span())
	return pattern
}
