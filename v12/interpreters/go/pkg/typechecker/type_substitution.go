package typechecker

func substituteFunctionType(fn FunctionType, subst map[string]Type) FunctionType {
	if len(subst) == 0 {
		return fn
	}
	params := make([]Type, len(fn.Params))
	for i, param := range fn.Params {
		params[i] = substituteType(param, subst)
	}
	ret := substituteType(fn.Return, subst)
	where := substituteWhereSpecs(fn.Where, subst)
	obligations := substituteObligations(fn.Obligations, subst)
	typeParams := fn.TypeParams
	if len(typeParams) > 0 {
		filtered := make([]GenericParamSpec, 0, len(typeParams))
		for _, param := range typeParams {
			if param.Name == "" {
				filtered = append(filtered, param)
				continue
			}
			if _, ok := subst[param.Name]; ok {
				continue
			}
			filtered = append(filtered, param)
		}
		typeParams = filtered
	}
	receivers := make([]boundFunctionReceiver, len(fn.boundReceivers))
	for i, receiver := range fn.boundReceivers {
		receivers[i] = boundFunctionReceiver{
			parameter: substituteType(receiver.parameter, subst),
			value:     substituteType(receiver.value, subst),
		}
	}
	return FunctionType{
		Params:           params,
		Return:           ret,
		TypeParams:       typeParams,
		Where:            where,
		Obligations:      obligations,
		Definition:       fn.Definition,
		boundReceivers:   receivers,
		receiverParam:    fn.receiverParam,
		receiverConcrete: fn.receiverConcrete,
	}
}

func substituteType(t Type, subst map[string]Type) Type {
	if t == nil {
		return nil
	}
	switch v := t.(type) {
	case TypeParameterType:
		if replacement, ok := subst[v.ParameterName]; ok {
			return replacement
		}
		return v
	case FunctionType:
		return substituteFunctionScope(v, subst)
	case ArrayType:
		return ArrayType{Element: substituteType(v.Element, subst)}
	case NullableType:
		return nullableOf(substituteType(v.Inner, subst))
	case RangeType:
		return RangeType{Element: substituteType(v.Element, subst)}
	case UnionType:
		params := make([]GenericParamSpec, len(v.TypeParams))
		for i, param := range v.TypeParams {
			constraints := make([]Type, len(param.Constraints))
			for j, constraint := range param.Constraints {
				constraints[j] = substituteType(constraint, subst)
			}
			params[i] = GenericParamSpec{
				Name:            param.Name,
				Constraints:     constraints,
				ConstraintNodes: param.ConstraintNodes,
				IsInferred:      param.IsInferred,
				Places:          param.Places,
			}
		}
		where := substituteWhereSpecs(v.Where, subst)
		variants := make([]Type, len(v.Variants))
		for i, variant := range v.Variants {
			variants[i] = substituteType(variant, subst)
		}
		return UnionType{
			UnionName:  v.UnionName,
			TypeParams: params,
			Where:      where,
			Variants:   variants,
			declared:   v.declared,
			arguments:  substituteTypes(v.arguments, subst),
		}
	case AppliedType:
		base := substituteType(v.Base, subst)
		if parameter, ok := v.Base.(TypeParameterType); ok && parameter.ParameterName == "Self" {
			if constructor, exists := subst[appliedSelfConstructorSubstitution]; exists {
				base = constructor
			}
		}
		args := make([]Type, len(v.Arguments))
		for i, arg := range v.Arguments {
			args[i] = substituteType(arg, subst)
		}
		if applied, ok := applyNullableConstructor(base, args); ok {
			return applied
		}
		return applyConstructor(base, args)
	case UnionLiteralType:
		members := make([]Type, len(v.Members))
		for i, member := range v.Members {
			members[i] = substituteType(member, subst)
		}
		return UnionLiteralType{Members: members}
	case FutureType:
		return FutureType{Result: substituteType(v.Result, subst)}
	case IteratorType:
		return IteratorType{Element: substituteType(v.Element, subst)}
	case MapType:
		return MapType{Key: substituteType(v.Key, subst), Value: substituteType(v.Value, subst)}
	case StructInstanceType:
		if len(v.TypeArgs) == 0 {
			return v
		}
		fields := make(map[string]Type, len(v.Fields))
		for name, field := range v.Fields {
			fields[name] = substituteType(field, subst)
		}
		return StructInstanceType{StructName: v.StructName, Package: v.Package, Fields: fields, Positional: substituteTypes(v.Positional, subst), TypeArgs: substituteTypes(v.TypeArgs, subst)}
	}
	return t
}

func substituteWhereSpecs(specs []WhereConstraintSpec, subst map[string]Type) []WhereConstraintSpec {
	if len(specs) == 0 || len(subst) == 0 {
		return specs
	}
	out := make([]WhereConstraintSpec, 0, len(specs))
	for _, spec := range specs {
		if param, ok := spec.Subject.(TypeParameterType); ok && param.ParameterName != "" {
			if _, ok := subst[param.ParameterName]; ok {
				// This where-clause references a type parameter that has been
				// substituted with a concrete type; drop the clause because the
				// obligation is now captured via the substituted constraints.
				continue
			}
		}
		constraints := make([]Type, len(spec.Constraints))
		for j, constraint := range spec.Constraints {
			constraints[j] = substituteType(constraint, subst)
		}
		var subject Type
		if spec.Subject != nil {
			subject = substituteType(spec.Subject, subst)
		}
		out = append(out, WhereConstraintSpec{
			TypeParam:   spec.TypeParam,
			Subject:     subject,
			Constraints: constraints,
			places:      spec.places,
		})
	}
	return out
}

func substituteObligations(obligations []ConstraintObligation, subst map[string]Type) []ConstraintObligation {
	if len(obligations) == 0 || len(subst) == 0 {
		return obligations
	}
	out := make([]ConstraintObligation, len(obligations))
	for i, ob := range obligations {
		var subject Type
		if ob.Subject != nil {
			subject = substituteType(ob.Subject, subst)
		} else if replacement, ok := subst[ob.TypeParam]; ok {
			subject = replacement
		}
		out[i] = ConstraintObligation{
			Owner:      ob.Owner,
			TypeParam:  ob.TypeParam,
			Constraint: substituteType(ob.Constraint, subst),
			Subject:    subject,
			Context:    ob.Context,
			Node:       ob.Node,
			places:     ob.places,
		}
	}
	return out
}

func instantiateUnionTypeArgs(union UnionType, args []Type) UnionType {
	if len(union.TypeParams) == 0 {
		if len(union.Variants) == 0 && union.declared != nil && len(union.arguments) == 0 {
			union.arguments = args
		}
		return union
	}
	subst := make(map[string]Type, len(union.TypeParams))
	for idx, param := range union.TypeParams {
		if param.Name == "" {
			continue
		}
		if idx < len(args) && args[idx] != nil {
			subst[param.Name] = args[idx]
		} else {
			subst[param.Name] = UnknownType{}
		}
	}
	inst := substituteType(union, subst)
	if resolved, ok := inst.(UnionType); ok {
		if len(args) >= len(union.TypeParams) {
			resolved.TypeParams = nil
			resolved.arguments = args
		}
		return resolved
	}
	return union
}

func instantiateAlias(alias AliasType, args []Type) (Type, map[string]Type) {
	subst := make(map[string]Type, len(alias.TypeParams))
	for idx, param := range alias.TypeParams {
		if param.Name == "" {
			continue
		}
		if idx < len(args) && args[idx] != nil {
			subst[param.Name] = args[idx]
			continue
		}
		if _, exists := subst[param.Name]; !exists {
			subst[param.Name] = UnknownType{}
		}
	}
	target := alias.Target
	if len(subst) > 0 {
		target = substituteType(target, subst)
	}
	if target == nil {
		target = UnknownType{}
	}
	return target, subst
}

func populateObligationSubjects(obligations []ConstraintObligation, subject Type) []ConstraintObligation {
	if len(obligations) == 0 || subject == nil || isUnknownType(subject) {
		return obligations
	}
	out := make([]ConstraintObligation, len(obligations))
	for i, ob := range obligations {
		if ob.Subject != nil && !isUnknownType(ob.Subject) {
			out[i] = ob
			continue
		}
		out[i] = ob
		out[i].Subject = subject
	}
	return out
}
