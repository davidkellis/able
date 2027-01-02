package ast

import "strings"

// FunctionLabel renders a definition's signature (`pick<T>(T, i32) -> T`) for
// diagnostics that list functions.
func FunctionLabel(def *FunctionDefinition) string {
	if def == nil {
		return "_"
	}
	params := def.Params
	if def.IsMethodShorthand && (len(params) == 0 || !selfParameter(params[0])) {
		params = append([]*FunctionParameter{NewFunctionParameter(ID("self"), Ty("Self"))}, params...)
	}
	return signatureLabel(def.ID, def.GenericParams, params, def.ReturnType)
}

// SignatureLabel renders an interface method's signature like FunctionLabel.
func SignatureLabel(sig *FunctionSignature) string {
	if sig == nil {
		return "_"
	}
	return signatureLabel(sig.Name, sig.GenericParams, sig.Params, sig.ReturnType)
}

// ParameterLabel renders a type parameter as `<...>` declares it: `T`, `F _`.
func ParameterLabel(param *GenericParameter) string {
	return param.Name.Name + strings.Repeat(" _", param.Places)
}

func selfParameter(param *FunctionParameter) bool {
	if param == nil {
		return false
	}
	name, ok := param.Name.(*Identifier)
	return ok && name.Name == "self"
}

func signatureLabel(name *Identifier, generics []*GenericParameter, params []*FunctionParameter, ret TypeExpression) string {
	var b strings.Builder
	if name != nil {
		b.WriteString(name.Name)
	}
	if len(generics) > 0 {
		names := make([]string, 0, len(generics))
		for _, generic := range generics {
			if generic != nil && generic.Name != nil {
				names = append(names, ParameterLabel(generic))
			}
		}
		b.WriteString("<" + strings.Join(names, ", ") + ">")
	}
	labels := make([]string, len(params))
	for i, param := range params {
		switch {
		case param == nil:
			labels[i] = "_"
		case param.ParamType == nil && selfParameter(param):
			labels[i] = "Self"
		default:
			labels[i] = TypeLabel(param.ParamType)
		}
	}
	b.WriteString("(" + strings.Join(labels, ", ") + ")")
	if ret != nil {
		b.WriteString(" -> " + TypeLabel(ret))
	}
	return b.String()
}
