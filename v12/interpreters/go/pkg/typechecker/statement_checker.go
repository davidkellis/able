package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkStatement(env *Environment, stmt ast.Statement) []Diagnostic {
	clear(c.indexTrials)
	if diags := c.localDeclaration(env, stmt); diags != nil {
		return diags
	}
	switch s := stmt.(type) {
	case *ast.AssignmentExpression:
		defer markTypeNamespaceAlias(env, s, assignsTypeName(env, s))
		if idx, ok := s.Left.(*ast.IndexExpression); ok {
			c.infer.set(s, UnknownType{})
			return c.checkIndexAssignment(env, s, idx)
		}
		member, explicitMember := s.Left.(*ast.MemberAccessExpression)
		implicit, implicitMember := s.Left.(*ast.ImplicitMemberExpression)
		if explicitMember || implicitMember {
			var target ast.Expression = member
			if implicitMember {
				target = implicit
			}
			var diags []Diagnostic
			if s.Operator == ast.AssignmentDeclare {
				diags = append(diags, Diagnostic{
					Message: "typechecker: cannot declare new binding on member assignment",
					Node:    s,
				})
			}
			memberDiags, memberType := c.checkExpression(env, target)
			diags = append(diags, memberDiags...)
			if memberType == nil {
				memberType = UnknownType{}
			}
			var valueContext Type
			if s.Operator == ast.AssignmentAssign {
				valueContext = memberType
			}
			rhsDiags, rhsType := c.checkExpressionWithExpectedType(env, s.Right, valueContext)
			diags = append(diags, rhsDiags...)
			if rhsType == nil {
				rhsType = UnknownType{}
			}
			if place := c.openPlaceOf(env, target); place != nil && s.Operator == ast.AssignmentAssign {
				c.narrowPlace(place, typeWithoutLiteralMetadata(rhsType), openCollection(s.Right))
				memberType = place.current
			}
			if s.Operator == ast.AssignmentAssign {
				overloadDiags, selected := c.assignedOverload(s.Right, rhsType, memberType)
				diags = append(diags, overloadDiags...)
				rhsType = selected
			}
			if _, compound := compoundBinaryOperator(s.Operator); compound {
				compoundDiags, _ := c.checkCompoundAssignment(s, memberType, rhsType, true)
				diags = append(diags, compoundDiags...)
				c.infer.set(s, memberType)
				return diags
			}
			if detail := c.staticInterfaceUpcastAmbiguity(rhsType, memberType); detail != "" {
				diags = append(diags, Diagnostic{Message: "typechecker: " + detail, Node: s.Right})
			}
			if !isUnknownType(memberType) && !isUnknownType(rhsType) && !c.typeAssignableInExpectedContext(rhsType, memberType) {
				if msg, ok := literalMismatchMessage(rhsType, memberType); ok {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: %s", msg),
						Node:    s.Right,
					})
				} else {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: cannot assign %s to member (expected %s)%s", typeName(rhsType), typeName(memberType), c.ambiguityNote(rhsType, memberType)),
						Node:    s,
					})
				}
			}
			diags = append(diags, c.unboundedLiteralDiagnostics(s.Right, memberType)...)
			c.infer.set(s, assignmentValueType(rhsType, memberType))
			return diags
		}
		diags := c.earlyAssignment(env, s)
		if len(diags) != 0 {
			return diags
		}
		var intent *patternIntent
		if s.Operator == ast.AssignmentDeclare {
			newNames, hasAny := analyzeAssignmentTargets(env, s.Left)
			if hasAny && len(newNames) == 0 {
				diags = append(diags, Diagnostic{Message: redeclaredMessage(s.Left), Node: s.Left})
			}
			intent = &patternIntent{declarationNames: newNames, reportMismatch: true}
			diags = append(diags, c.bindWholePattern(env, s.Left, UnknownType{}, true, intent)...)
			if !c.declaresPackageVariable(s) { // package variables see one another
				env.hideDeclared(newNames)
			}
		}
		expectedType := Type(UnknownType{})
		var declaredTarget Type
		reassignsExistingIdentifier := false
		if typed, ok := s.Left.(*ast.TypedPattern); ok && typed.TypeAnnotation != nil {
			expectedType = c.resolveLocalTypeReference(env, typed.TypeAnnotation)
			if s.Operator == ast.AssignmentAssign {
				if name, ok := typed.Pattern.(*ast.Identifier); ok {
					declaredTarget, _ = env.declaredBindingType(name.Name)
					if declaredTarget == nil {
						declaredTarget, _ = env.Lookup(name.Name)
					}
				}
			}
		} else if s.Operator == ast.AssignmentAssign {
			if ident, ok := s.Left.(*ast.Identifier); ok && ident.Name != "" {
				if existing, ok := env.bindingTypeOf(ident.Name); ok {
					expectedType = existing
					reassignsExistingIdentifier = true
				}
			}
		}
		rhsExpected := expectedType
		if reassignsExistingIdentifier && isVoidType(expectedType) {
			rhsExpected = UnknownType{} // a void binding does not make the value void (5.1.3)
		}
		if len(c.returnTypeStack) == 0 && s.Operator == ast.AssignmentDeclare { // package level
			c.typeNameReceiver = s.Right
		}
		if call, ok := s.Right.(*ast.FunctionCall); ok && s.Operator == ast.AssignmentDeclare {
			c.declaredCall = call
		}
		openBefore := len(c.openValues)
		rhsDiags, typ := c.checkExpressionWithExpectedType(env, s.Right, rhsExpected)
		diags = append(diags, rhsDiags...)
		if typ == nil {
			typ = UnknownType{}
		}
		if s.Operator == ast.AssignmentDeclare && len(c.openValues) > openBefore {
			// A callee's own name for an open type argument means nothing here.
			typ = c.withoutUnboundParameters(typ)
		}
		diags = append(diags, c.refutableDeclarationDiagnostics(env, s, typ)...)
		adoptedLiteral := false
		if ident, ok := s.Left.(*ast.Identifier); ok && !reassignsExistingIdentifier {
			if declared := c.nilDeclaration(env, s, ident); declared != nil {
				typ = declared
				adoptedLiteral = true
			}
		} else if ok && s.Operator == ast.AssignmentAssign && !hasErrors(rhsDiags) {
			c.noteStoredValue(env, ident.Name, s.Right, typ)
		}
		if ident, ok := s.Left.(*ast.Identifier); ok && reassignsExistingIdentifier && s.Operator == ast.AssignmentAssign {
			// The value may have fixed a pending literal binding (`n = do { n = 7_i64; 2 }`).
			if current, ok := env.bindingTypeOf(ident.Name); ok {
				expectedType = current
			}
			adoptedLiteral = adoptedLiteral || c.adoptLiteralInit(env, ident.Name, typ) || c.narrowLocalFromAssignment(env, ident, s.Right, typ)
		}
		if !adoptedLiteral {
			diags = append(diags, c.bindingTypeDiagnostics(s, typ, expectedType, reassignsExistingIdentifier)...)
			if ident, ok := s.Left.(*ast.Identifier); ok && reassignsExistingIdentifier && s.Operator == ast.AssignmentAssign {
				c.recordBindingConversion(ident, typ, expectedType)
			}
		} else {
			expectedType = typ
		}
		resultType := typ
		if simpleAssignmentTarget(s.Left) {
			destination := expectedType
			if declaredTarget != nil {
				destination = declaredTarget
			}
			resultType = assignmentValueType(typ, destination)
			if _, guarded := s.Left.(*ast.TypedPattern); guarded && (c.assignmentGuardCanFail(typ, expectedType) || declaredTarget != nil && !exactTypeEquivalent(expectedType, declaredTarget)) {
				resultType = AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{resultType}}
			}
		}
		c.infer.set(s, resultType)
		if _, compound := compoundBinaryOperator(s.Operator); compound {
			if ident, ok := s.Left.(*ast.Identifier); ok && ident != nil && ident.Name != "" {
				target, declared := env.declaredBindingType(ident.Name)
				found := declared
				if !found {
					target, found = env.Lookup(ident.Name)
				}
				if found {
					pending := !declared && c.compoundLiteralPending(env, s, ident.Name, target, typ)
					if operand, ok := c.pendingLiteralOperand(env, s, ident.Name, typ); ok && pending {
						target = operand
						env.Assign(ident.Name, operand)
					}
					compoundDiags, result := c.checkCompoundAssignment(s, target, typ, declared || !pending)
					diags = append(diags, compoundDiags...)
					c.infer.set(s, result)
					if pending && result != nil && !isUnknownType(result) {
						env.takeLiteralInit(ident.Name)
						if !sameType(result, target) {
							env.Assign(ident.Name, result)
							c.infer.set(ident, result)
						}
					}
				}
			}
			return diags
		}
		if detail := c.staticInterfaceUpcastAmbiguity(typ, expectedType); detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    s.Right,
			})
		}
		if s.Operator == ast.AssignmentDeclare {
			diags = append(diags, c.bindWholePattern(env, s.Left, typ, true, intent)...)
			if name, open := c.openDeclaration(env, s, typ, openBefore); open && c.declaresPackageVariable(s) {
				if hasErrors(rhsDiags) {
					return diags
				}
				return append(diags, c.openPackageVariable(name))
			}
			noted := c.notePendingLocal(env, s, typ, openBefore)
			if noted {
				c.pendingLocals[len(c.pendingLocals)-1].reported = hasErrors(rhsDiags)
			} else if !c.declaresPackageVariable(s) {
				c.noteOpenLiteralLocal(env, s, typ)
			}
			using, usingDiags := c.takeDeferredUsing(noted)
			diags = append(diags, usingDiags...)
			if using != nil {
				pending := &c.pendingLocals[len(c.pendingLocals)-1]
				pending.using = using
				if pending.resolved {
					c.resolveDeferredUsing(pending, env.symbols[pending.name])
				}
			}
			if ident, ok := s.Left.(*ast.Identifier); ok && ident != nil && untypedNumericExpression(s.Right) && !c.declaresPackageVariable(s) {
				env.markLiteralInit(ident, s.Right)
			}
			ident, identifierBinding := s.Left.(*ast.Identifier)
			lambda, lambdaBinding := s.Right.(*ast.LambdaExpression)
			if identifierBinding && ident != nil && c.isPlaceholderLambda(env, s.Right) {
				env.definePlaceholderLambda(ident.Name, s.Right)
			}
			if identifierBinding && lambdaBinding && ident != nil && ident.Name != "" &&
				lambda != nil {
				if fnType, ok := typ.(FunctionType); ok && !completeMonomorphicFunctionType(fnType) {
					env.defineLocalLambda(ident.Name, lambda, c.breakTargets)
				}
			}
			return diags
		}
		if s.Operator == ast.AssignmentAssign {
			_, plainIdentifier := s.Left.(*ast.Identifier)
			assignIntent := &patternIntent{allowFallback: true, reportMismatch: !plainIdentifier}
			boundType := typ
			if reassignsExistingIdentifier {
				boundType = resultType
			}
			diags = append(diags, c.bindWholePattern(env, s.Left, boundType, false, assignIntent)...)
			if ident, ok := s.Left.(*ast.Identifier); ok && ident != nil {
				if !reassignsExistingIdentifier && untypedNumericExpression(s.Right) && !c.declaresPackageVariable(s) {
					env.markLiteralInit(ident, s.Right)
				}
				if reassignsExistingIdentifier {
					env.clearLocalLambda(ident.Name)
				} else if lambda, ok := s.Right.(*ast.LambdaExpression); ok &&
					lambda != nil {
					if fnType, ok := typ.(FunctionType); ok &&
						!completeMonomorphicFunctionType(fnType) {
						env.defineLocalLambda(ident.Name, lambda, c.breakTargets)
					}
				}
			}
			return diags
		}
		return diags
	case *ast.WhileLoop:
		diags, _ := c.checkWhileLoop(env, s, nil)
		return diags
	case *ast.ForLoop:
		diags, _ := c.checkForLoop(env, s, nil)
		return diags
	case *ast.RaiseStatement:
		return c.checkRaiseStatement(env, s)
	case *ast.RethrowStatement:
		return c.checkRethrowStatement(s)
	case *ast.BreakStatement:
		return c.checkBreakStatement(env, s)
	case *ast.ContinueStatement:
		return c.checkContinueStatement(s)
	case *ast.StructDefinition, *ast.UnionDefinition:
		return nil
	case *ast.InterfaceDefinition:
		return c.checkInterfaceDefaultBodies(env, s)
	case *ast.TypeAliasDefinition:
		return c.aliasBoundDiagnostics(s)
	case *ast.ImportStatement:
		return c.checkBlockImport(env, s)
	case *ast.UsingDeclaration:
		return c.applyBlockDesignation(env, s)
	case *ast.ReplaceStatement:
		return c.checkReplaceStatement(env, s)
	case *ast.DynImportStatement:
		placeholder := Type(UnknownType{})
		if s.IsWildcard {
			c.allowDynamicLookups = true
		}
		if s.Alias != nil && s.Alias.Name != "" {
			env.Define(s.Alias.Name, placeholder)
		} else if len(s.Selectors) == 0 && !s.IsWildcard && len(s.PackagePath) != 0 {
			// `dynimport a.b` binds the package under its last segment (§13.4).
			if last := s.PackagePath[len(s.PackagePath)-1]; last != nil && last.Name != "" {
				env.Define(last.Name, placeholder)
			}
		}
		for _, sel := range s.Selectors {
			if sel == nil {
				continue
			}
			if sel.Alias != nil && sel.Alias.Name != "" {
				env.Define(sel.Alias.Name, placeholder)
				continue
			}
			if sel.Name != nil && sel.Name.Name != "" {
				env.Define(sel.Name.Name, placeholder)
			}
		}
		return nil
	case *ast.ExportStatement:
		// ProgramChecker validates package re-exports after the module's public
		// surface and imported package summaries are available.
		return nil
	case *ast.FunctionDefinition:
		return c.checkFunctionDefinition(env, s)
	case *ast.ImplementationDefinition:
		return c.checkImplementationDefinition(env, s)
	case *ast.MethodsDefinition:
		return c.checkMethodsDefinition(env, s)
	case *ast.ExternFunctionBody:
		if s == nil || s.Signature == nil {
			return nil
		}
		return c.checkFunctionDefinition(env, s.Signature)
	case *ast.PreludeStatement:
		return nil
	case *ast.DeriveRuleDefinition:
		return nil // checked with a probe (derive_rules.go)
	case *ast.ReturnStatement:
		return c.checkReturnStatement(env, s)
	case ast.Expression:
		diags, _ := c.checkExpression(env, s)
		return diags
	default:
		return []Diagnostic{{Message: fmt.Sprintf("typechecker: unsupported statement %T", stmt), Node: stmt}}
	}
}

func analyzeAssignmentTargets(env *Environment, target ast.AssignmentTarget) (map[string]struct{}, bool) {
	names := make(map[string]struct{})
	collectAssignmentTargetIdentifiers(target, names)
	newNames := make(map[string]struct{})
	for name := range names {
		if !env.HasInCurrentScope(name) {
			newNames[name] = struct{}{}
		}
	}
	return newNames, len(names) > 0
}

func collectAssignmentTargetIdentifiers(target ast.AssignmentTarget, into map[string]struct{}) {
	switch t := target.(type) {
	case *ast.Identifier:
		if t.Name != "" {
			into[t.Name] = struct{}{}
		}
	case *ast.StructPattern:
		for _, field := range t.Fields {
			if field == nil {
				continue
			}
			if field.Binding != nil && field.Binding.Name != "" {
				into[field.Binding.Name] = struct{}{}
			}
			if inner, ok := field.Pattern.(ast.AssignmentTarget); ok {
				collectAssignmentTargetIdentifiers(inner, into)
			}
		}
	case *ast.ArrayPattern:
		for _, elem := range t.Elements {
			if inner, ok := elem.(ast.AssignmentTarget); ok {
				collectAssignmentTargetIdentifiers(inner, into)
			}
		}
		if rest, ok := t.RestPattern.(*ast.Identifier); ok && rest.Name != "" {
			into[rest.Name] = struct{}{}
		}
	case *ast.TypedPattern:
		if inner, ok := t.Pattern.(ast.AssignmentTarget); ok {
			collectAssignmentTargetIdentifiers(inner, into)
		}
	}
}

// assignsTypeName reports a value binding whose name is already a type: `type Maker = Factory` beside `Maker := Factory`.
func assignsTypeName(env *Environment, s *ast.AssignmentExpression) bool {
	left, ok := s.Left.(*ast.Identifier)
	return ok && left != nil && env.isTypeNamespace(left.Name)
}

// markTypeNamespaceAlias keeps `HashMap := KernelHashMap` a type namespace:
// the binding names the type, so `HashMap.new()` stays type-qualified.
func markTypeNamespaceAlias(env *Environment, s *ast.AssignmentExpression, wasType bool) {
	left, ok := s.Left.(*ast.Identifier)
	right, rightOK := s.Right.(*ast.Identifier)
	if !ok || !rightOK || left == nil || right == nil || s.Operator != ast.AssignmentDeclare || !env.isTypeNamespace(right.Name) {
		return
	}
	if typ, ok := env.Lookup(right.Name); ok && !wasType {
		if info, isStruct := typ.(StructType); isStruct && len(info.Fields) == 0 && len(info.Positional) == 0 && len(info.TypeParams) == 0 {
			return // `thing := Thing` binds the singleton value only
		}
	}
	for scope := env; scope != nil; scope = scope.parent {
		if _, found := scope.symbols[left.Name]; found {
			scope.typeNamespaces[left.Name] = true
			if scope.typeBindings == nil {
				scope.typeBindings = map[string]bool{}
			}
			scope.typeBindings[left.Name] = true
			return
		}
	}
}

// redeclaredMessage is for a `:=` all of whose names exist in the scope.
func redeclaredMessage(target ast.Node) string {
	if name, ok := target.(*ast.Identifier); ok {
		return fmt.Sprintf("typechecker: %s is already declared; `%s = ...` gives it another value", name.Name, name.Name)
	}
	return "typechecker: ':=' requires at least one new binding; `=` gives the existing names other values"
}
