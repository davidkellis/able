package typechecker

import (
	"fmt"
	"slices"
	"strings"
)

type interfaceResolution struct {
	iface InterfaceType
	args  []Type
	name  string
	err   string
}

func (c *Checker) resolveObligations() []Diagnostic {
	return c.evaluateObligations(c.obligations)
}

func (c *Checker) evaluateObligations(obligations []ConstraintObligation) []Diagnostic {
	if len(obligations) == 0 {
		return nil
	}
	methodObligation := map[string]bool{}
	for _, ob := range obligations {
		if strings.HasPrefix(ob.Owner, "methods for ") && strings.Contains(ob.Owner, "::") {
			label := strings.TrimSpace(strings.TrimPrefix(ob.Owner, "methods for "))
			if parts := strings.Split(label, "::"); len(parts) > 0 {
				methodObligation[parts[0]] = true
			}
		}
	}
	filtered := make([]ConstraintObligation, 0, len(obligations))
	for _, ob := range obligations {
		if strings.HasPrefix(ob.Owner, "methods for ") && !strings.Contains(ob.Owner, "::") && ob.Context == "via method set" {
			label := strings.TrimSpace(strings.TrimPrefix(ob.Owner, "methods for "))
			if methodObligation[label] {
				continue
			}
		}
		filtered = append(filtered, ob)
	}
	var diags []Diagnostic
	reported := map[string]bool{}
	for _, ob := range filtered {
		if strings.HasPrefix(ob.Owner, "methods for ") && c.structBoundFailures[structBoundFailureKey(ob)] {
			continue
		}
		previousDesignations := c.designations
		if ob.designations != nil {
			c.designations = ob.designations
		}
		obDiags := c.evaluateObligation(ob)
		c.designations = previousDesignations
		for _, diag := range obDiags {
			// The same unmet constraint can arrive through several owners
			// (a method's block and the method itself); report it once per site.
			if detail := strings.Index(diag.Message, " is not satisfied: "); detail >= 0 && ob.Node != nil {
				key := fmt.Sprintf("%p|%s", ob.Node, diag.Message[detail:])
				if reported[key] {
					continue
				}
				reported[key] = true
			}
			diags = append(diags, diag)
		}
	}
	return diags
}

func (c *Checker) evaluateObligation(ob ConstraintObligation) []Diagnostic {
	res := c.resolveConstraintInterfaceType(ob.Constraint)
	contextLabel := ""
	if ob.Context != "" {
		contextLabel = " (" + ob.Context + ")"
	}
	if ob.Context == "via method set" && strings.HasPrefix(ob.Owner, "methods for ") {
		contextLabel = ""
	}
	if res.err != "" {
		diags := []Diagnostic{{
			Message: fmt.Sprintf("typechecker: %s constraint on %s%s %s", ob.Owner, ob.TypeParam, contextLabel, res.err),
			Node:    ob.Node,
		}}
		if ob.Subject != nil && !isUnknownType(ob.Subject) && !isTypeParameter(ob.Subject) {
			subject := formatType(ob.Subject)
			interfaceLabel := res.name
			if interfaceLabel == "" && res.iface.InterfaceName != "" {
				interfaceLabel = res.iface.InterfaceName
			}
			if len(res.args) > 0 {
				interfaceLabel = formatInterfaceApplication(res.iface, res.args)
			}
			if interfaceLabel == "" {
				interfaceLabel = "<unknown>"
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: %s constraint on %s%s is not satisfied: %s does not implement %s", ob.Owner, ob.TypeParam, contextLabel, subject, interfaceLabel),
				Node:    ob.Node,
			})
		}
		return diags
	}
	totalParams := len(res.iface.TypeParams)
	explicitParams := interfaceExplicitParamCountFromType(res.iface)
	providedArgs := len(res.args)
	subjectIsParam := ob.Subject == nil || isUnknownType(ob.Subject) || isTypeParameter(ob.Subject)
	if explicitParams > 0 && providedArgs == 0 {
		if subjectIsParam {
			return nil
		}
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: %s constraint on %s%s requires %d type argument(s) for interface '%s'", ob.Owner, ob.TypeParam, contextLabel, explicitParams, res.iface.InterfaceName),
			Node:    ob.Node,
		}}
	}
	inferredArgs := false
	if explicitParams == 0 && totalParams == 1 && providedArgs == 0 {
		arg := ob.Subject
		if arg == nil || isUnknownType(arg) {
			arg = UnknownType{}
		}
		res.args = []Type{arg}
		providedArgs = 1
		inferredArgs = true
	}
	if providedArgs != 0 && !inferredArgs && explicitParams != providedArgs {
		if subjectIsParam {
			return nil
		}
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: %s constraint on %s%s expected %d type argument(s) for interface '%s', got %d", ob.Owner, ob.TypeParam, contextLabel, explicitParams, res.iface.InterfaceName, providedArgs),
			Node:    ob.Node,
		}}
	}
	if ok, detail := c.obligationSatisfied(ob, res); !ok {
		name, callee, open := openBoundParameter(ob, res.args)
		if note, implements := c.openBoundNote(ob, res); open && implements {
			return []Diagnostic{{
				Message: fmt.Sprintf("typechecker: cannot infer type argument %s of this call to %s%s; write it explicitly, as in %s%s(...)", name, callee, note, callee, explicitArguments(ob)),
				Node:    ob.Node,
			}}
		}
		subject := formatType(ob.Subject)
		interfaceLabel := formatInterfaceApplication(res.iface, writtenBoundArguments(res.args, ob.places))
		reason := ""
		if detail != "" {
			reason = ": " + detail
		}
		if strings.HasPrefix(detail, severalSelections) {
			return []Diagnostic{{Message: "typechecker: " + detail, Node: ob.Node}}
		}
		return []Diagnostic{{
			Message: fmt.Sprintf("typechecker: %s constraint on %s%s is not satisfied: %s does not implement %s%s", ob.Owner, ob.TypeParam, contextLabel, subject, interfaceLabel, reason),
			Node:    ob.Node,
		}}
	}
	return nil
}

func (c *Checker) resolveConstraintInterfaceType(t Type) interfaceResolution {
	switch val := t.(type) {
	case InterfaceType:
		if val.Methods == nil && val.Bases == nil {
			// An interface's own signatures name it before it is complete.
			if full := c.interfaceFromName(val.InterfaceName); full.err == "" && full.name == val.InterfaceName && len(full.args) == 0 {
				return full
			}
		}
		return interfaceResolution{iface: val, name: val.InterfaceName}
	case AppliedType:
		base := c.resolveConstraintInterfaceType(val.Base)
		if base.err != "" {
			return base
		}
		args := append([]Type{}, val.Arguments...)
		return interfaceResolution{iface: base.iface, args: args, name: base.iface.InterfaceName}
	case StructType:
		return c.interfaceFromName(val.StructName)
	case StructInstanceType:
		return c.interfaceFromName(val.StructName)
	default:
		return interfaceResolution{err: fmt.Sprintf("must reference an interface (got %s)", typeName(t)), name: typeName(t)}
	}
}

func (c *Checker) interfaceFromName(name string) interfaceResolution {
	if name == "" {
		return interfaceResolution{err: "must reference an interface (got <unknown>)", name: "<unknown>"}
	}
	if c.global == nil {
		return interfaceResolution{err: fmt.Sprintf("references unknown interface '%s'", name), name: name}
	}
	decl, ok := lookupTypeNameIn(c.global, name)
	if !ok {
		text := fmt.Sprintf("references unknown interface '%s'", name)
		if !c.importsMissing { // else the name may be right, and nobody reads the message
			text += similarInterfaceNote(c.global, name)
		}
		return interfaceResolution{err: text, name: name}
	}
	iface, args, ok := resolveInterfaceDecl(decl, nil)
	if !ok {
		return interfaceResolution{err: fmt.Sprintf("references '%s' which is not an interface", name), name: name}
	}
	return interfaceResolution{iface: iface, args: args, name: iface.InterfaceName}
}

func (c *Checker) obligationSatisfied(ob ConstraintObligation, res interfaceResolution) (bool, string) {
	subject := ob.Subject
	if subject == nil || isUnknownType(subject) {
		return true, ""
	}
	subject = openApplication(subject, ob.places)
	if parameter, ok := subject.(TypeParameterType); ok && c.provingParameters > 0 {
		return c.parameterImplements(parameter, res.iface, res.args), ""
	}
	if fn, ok := subject.(FunctionType); ok && c.genericFunctionValue(fn) && res.iface.InterfaceName != applyInterface {
		if ok, _ := c.typeProvesBound(subject, res.iface, res.args); ok {
			return true, "" // by an implementation for every type
		}
		return false, "a generic function does not implement " + formatInterfaceApplication(res.iface, res.args)
	}
	if isTypeParameter(subject) || implementationTargetUsesTypeParams(subject) {
		if c.callUsing != nil {
			if handled, ok, detail := c.selectedCallImplementation(subject, res.iface, res.args); handled {
				return ok, detail
			}
			c.callUsing.proofs = append(c.callUsing.proofs, callUsingProof{subject: subject, iface: res.iface.InterfaceName, chosen: -1})
		}
		return true, ""
	}
	ok, detail := c.typeProvesBound(subject, res.iface, res.args)
	if !ok {
		return false, detail
	}
	return true, ""
}

// genericFunctionValue reports a declared function, or a method of a generic
// type, that keeps type parameters of its own as a value.
func (c *Checker) genericFunctionValue(fn FunctionType) bool {
	return len(fn.TypeParams) != 0 || fn.Definition != nil && slices.ContainsFunc(typeParameterNames(fn), func(name string) bool { return !c.typeParamInScope(name) })
}

func (c *Checker) typeImplementsInterfaceUncached(subject Type, iface InterfaceType, args []Type) (bool, string) {
	if c.callUsing != nil {
		if handled, ok, detail := c.selectedCallImplementation(subject, iface, args); handled {
			return ok, detail
		}
	}
	if handled, ok, detail := c.designatedImplementation(subject, iface, args); handled {
		return ok, detail
	}
	if implementsIntrinsicInterface(subject, iface.InterfaceName, args) {
		return true, ""
	}
	if c.unionHasStructuralEquality(subject, iface, args) || c.implementsThroughDerivedInterface(subject, iface, args) {
		return true, ""
	}
	if subjectMatchesInterface(subject, iface, args) {
		return true, "" // also a composite's own interface value
	}
	if have, haveArgs, ok := interfaceFromType(subject); ok && baseInterfacesInclude(have, haveArgs, subject, iface, args, 0) {
		return true, ""
	}
	if iface.Composite {
		// An explicit implementation of the composite decides, also when it is
		// ambiguous; otherwise its constituents do.
		if ok, detail := c.implementationProvidesInterface(subject, iface, args); ok || isAmbiguousImplementationDetail(detail) {
			return ok, detail
		}
		if ok, detail := c.implementsComposite(subject, iface, args); ok || detail != "" {
			return ok, detail
		}
	}
	var implDetail string
	switch val := subject.(type) {
	case NullableType:
		if ok, detail := c.implementationProvidesInterface(subject, iface, args); ok {
			return true, ""
		} else if detail != "" {
			implDetail = detail
		}
		ok, detail := c.typeImplementsInterface(val.Inner, iface, args)
		if !ok {
			if detail != "" {
				return false, detail
			}
			if implDetail != "" {
				return false, implDetail
			}
			return false, ""
		}
		return true, ""
	case UnionLiteralType:
		if ok, detail := c.implementationProvidesInterface(subject, iface, args); ok {
			return true, ""
		} else if detail != "" {
			implDetail = detail
		}
		for _, member := range val.Members {
			ok, detail := c.typeImplementsInterface(member, iface, args)
			if !ok {
				if detail != "" {
					return false, detail
				}
				if implDetail != "" {
					return false, implDetail
				}
				return false, detail
			}
		}
		return true, ""
	}
	if subjectMatchesInterface(subject, iface, args) {
		return true, ""
	}
	if ok, detail := c.implementationProvidesInterface(subject, iface, args); ok {
		return true, ""
	} else if detail != "" {
		implDetail = detail
	}
	if isAmbiguousImplementationDetail(implDetail) {
		return false, implDetail
	}
	return false, implDetail
}

func implementsIntrinsicInterface(subject Type, interfaceName string, args []Type) bool {
	compatibleRhs := func() bool {
		if len(args) == 0 {
			return true
		}
		rhs := args[0]
		if rhs == nil || isUnknownType(rhs) || isTypeParameter(rhs) {
			return true
		}
		// An argument of an interface is exact: f64 is no `PartialEq f32`.
		return typeAssignable(rhs, subject) && (isPendingIntegerLiteral(rhs) || !otherNumericType(rhs, subject))
	}
	switch interfaceName {
	case "Awaitable":
		// A task is awaited like `value()` (§12.6).
		future, ok := subject.(FutureType)
		return ok && (len(args) == 0 || args[0] == nil || isUnknownType(args[0]) || isTypeParameter(args[0]) || typeAssignable(futureOutcome(future.Result), args[0]))
	case "Hash", "Eq":
		switch val := subject.(type) {
		case PrimitiveType:
			return val.Kind == PrimitiveString || val.Kind == PrimitiveBool || val.Kind == PrimitiveChar
		case IntegerType:
			return val.Suffix != ""
		}
	case "PartialEq", "PartialOrd":
		if !compatibleRhs() {
			return false
		}
		switch val := subject.(type) {
		case PrimitiveType:
			return val.Kind == PrimitiveString || val.Kind == PrimitiveBool || val.Kind == PrimitiveChar
		case IntegerType:
			return val.Suffix != ""
		case FloatType:
			return val.Suffix != ""
		}
	}
	return false
}

func subjectMatchesInterface(subject Type, iface InterfaceType, args []Type) bool {
	switch val := subject.(type) {
	case InterfaceType:
		return val.InterfaceName == iface.InterfaceName
	case AppliedType:
		baseIface, ok := val.Base.(InterfaceType)
		if !ok || baseIface.InterfaceName != iface.InterfaceName {
			return false
		}
		if len(args) == 0 {
			return true
		}
		return interfaceArgsCompatible(val.Arguments, args)
	default:
		return false
	}
}

func (c *Checker) obligationSetSatisfied(obligations []ConstraintObligation) (bool, string, ConstraintObligation) {
	if len(obligations) == 0 {
		return true, "", ConstraintObligation{}
	}
	appendContext := func(detail string, context string) string {
		if context == "" {
			return detail
		}
		if detail == "" {
			return context
		}
		return detail + " (" + context + ")"
	}
	for _, ob := range obligations {
		if ob.Constraint == nil {
			continue
		}
		res := c.resolveConstraintInterfaceType(ob.Constraint)
		if res.err != "" {
			return false, appendContext(res.err, ob.Context), ob
		}
		if ok, detail := c.obligationSatisfied(ob, res); !ok {
			if detail == "" && ob.Context == "" && ob.Subject != nil && !isUnknownType(ob.Subject) {
				detail = fmt.Sprintf("%s does not implement %s", formatType(ob.Subject), formatInterfaceApplication(res.iface, res.args))
			}
			return false, appendContext(detail, ob.Context), ob
		}
	}
	return true, "", ConstraintObligation{}
}

// openBoundParameter finds the type parameter of a called function that a
// failed bound (`C: Index K V`) still mentions because neither the arguments
// nor the expected type fixed it (spec 7.1.4).
func openBoundParameter(ob ConstraintObligation, args []Type) (name, callee string, open bool) {
	callee, isFunction := strings.CutPrefix(ob.Owner, "fn ")
	if !isFunction || strings.Contains(callee, " ") {
		return "", "", false
	}
	for _, arg := range args {
		for _, name := range typeParameterNames(arg) {
			if slices.Contains(ob.open, name) {
				return name, callee, true
			}
		}
	}
	return "", "", false
}
