package typechecker

// signatureParameters says which type parameter of an implementation's method
// stands for which one of the interface's method. The implementation's own
// parameters stand for themselves.
type signatureParameters struct {
	impl             map[string]struct{}
	expected, actual *signatureParameterSide
}

type signatureParameterSide struct {
	names map[string]struct{} // the method's own parameters
	other map[string]string   // the parameter on the other side
}

func newSignatureParameters(impl, expected, actual []GenericParamSpec) *signatureParameters {
	side := func(params []GenericParamSpec) *signatureParameterSide {
		return &signatureParameterSide{names: collectGenericParamNameSet(params), other: map[string]string{}}
	}
	params := &signatureParameters{impl: collectGenericParamNameSet(impl), expected: side(expected), actual: side(actual)}
	if len(expected) == len(actual) && !hasInferredParameter(expected) && !hasInferredParameter(actual) {
		for i := range expected {
			params.pair(expected[i].Name, actual[i].Name)
		}
	}
	return params
}

func hasInferredParameter(params []GenericParamSpec) bool {
	for _, param := range params {
		if param.IsInferred {
			return true
		}
	}
	return false
}

func (p *signatureParameters) reversed() *signatureParameters {
	if p == nil {
		return nil
	}
	return &signatureParameters{impl: p.impl, expected: p.actual, actual: p.expected}
}

func (p *signatureParameters) pair(expected, actual string) {
	p.expected.other[expected], p.actual.other[actual] = actual, expected
}

// match reports whether two parameters stand for each other. Parameters that
// were inferred have no written order, so the first use of one pairs it. A name
// that could belong to either level is not judged.
func (p *signatureParameters) match(expected, actual string) bool {
	if p == nil {
		return true
	}
	has := func(names map[string]struct{}, name string) bool { _, ok := names[name]; return ok }
	method, implementation := has(p.expected.names, expected), has(p.impl, expected)
	actualMethod, actualImplementation := has(p.actual.names, actual), has(p.impl, actual)
	if method == implementation || actualMethod == actualImplementation {
		return true
	}
	if !method || !actualMethod {
		return method == actualMethod && expected == actual
	}
	paired, known := p.expected.other[expected]
	back, backKnown := p.actual.other[actual]
	if !known && !backKnown {
		p.pair(expected, actual)
		return true
	}
	return known && backKnown && paired == actual && back == expected
}
