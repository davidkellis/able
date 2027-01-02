package graal

import (
	"os"
	"reflect"
	"slices"

	"able/interpreter-go/internal/moduleenv"
	"able/interpreter-go/pkg/ast"
)

// A compiler process can serve several compilations (compile_server.go). Each
// must find the package-level variables as a new process does, so every one
// that a compilation can change is listed in this file;
// TestCompilerStateIsListed fails for one that is not.

// compilerState holds pointers to the variables that forgetCompilation gives
// back the value they had when the process started.
var compilerState []any

// toolchainState holds what is derived from the JDK, the C compiler and the
// environment. It is the same for each compilation until the environment
// changes, and finding it takes longer than a small compilation.
var toolchainState []any

// startValues are the values of both lists at the start of the process.
var startValues map[any]reflect.Value

// toolchainEnvironment is the environment toolchainState was derived in.
var toolchainEnvironment []string

func init() {
	compilerState = []any{
		&importRegionOf, &blockImportRegions, &activeImportRegion, &classLimits, &storedJars, &largeStringValues,
		&largeStringImages, &activeDeadCode, &deadCodeDisabled, &definitionFactories, &discardedResultMethods,
		&dynamicDeclarationContext, &evaluationFailures, &openValues, &compilingWithoutKernel, &incomingDynamicGeneric,
		&dynamicGenericRequests, &compilingDynamicGlobals, &dynamicSemanticTypes, &incomingDynamicTypeImports,
		&foreignDefaultEntries, &slotCalls, &foreignInterfaceBridges, &generatorFamilies, &iteratorCloseBridges, &genericLambdas,
		&genericLambdaClasses, &genericLambdaFamilies, &genericLambdaFamilyOrder, &genericPlaceholders,
		&javaExternDefinitions, &indexCompoundReads, &compoundOperandAt, &compositeDictionaries, &compositeResolving,
		&incomingInterfaceDemands, &allIfaces, &currentImplementationGoal, &implementationGuards,
		&guardedImplementationPasses, &candidatesByType, &evidenceReads, &genericImplClasses, &guardedGeneration, &writtenSourceFiles, &helperTrees, &specializedSlots, &ambientClasses, &classKeys, &scopeKey, &implementationGeneration, &implementationTransients,
		&followedUnions, &followingUnions, &followingFamilies, &unfollowedUnions, &waitingUnions, &applyingImplementations, &unscannedImplementations, &assumedEqualities,
		&saturatedImplementations, &interfaceImplTemplates, &interfaceImplErrors,
		&opaqueInterfaceProofs, &programEntry, &pendingSelfConstraints, &unionImplLayouts, &primitiveImplLayouts,
		&interfaceViews, &nativeAwaitClasses, &kernelHashHandleFields, &kernelHashScope, &kernelHashAdapters,
		&kernelStructLayouts, &kernelRequired, &kernelUTF8EncodeNeeded, &kernelUTF8DecodeNeeded, &checkedLaterUse,
		&lexicalUFCSNames, &awaitMemberCalls, &ruleFunctionNames, &linkedLibraries, &linkingDisabled, &libraryHashes, &packageSources, &localFunctionNames,
		&localFunctionGroups, &dynamicCode, &arrayChunkSerial, &primitiveDivModTemplate,
		&errorBlankets, &errorBlanketsPending, &funcIfaces, &funcShapes, &lambdaInfos, &lambdaClasses, &lambdaSerial,
		&activeGlobals, &globalFields, &globalInitializers, &dynamicEvaluationFile, &dynamicEvaluationBindings, &evaluatedProgram, &plainEvaluation,
		&ifaceBases, &blanketImpls, &blanketPending, &resolvedTypes, &iterEndEmitClass, &graphemeEmitClass,
		&structTemplates, &pendingStructs, &funcValueClasses, &structResolution, &erasureRestart,
		&structFieldCollection, &structBoundCheck, &structMethodTemplates, &structMethodInfos, &structMethodSeen,
		&typeAliases, &aliasTemplates, &aliasResolving, &aliasHomes, &compileUnions, &unionTemplates, &unionTargets,
		&unionMethodTemplates, &unionMethodInfos, &unionMethodSeen, &mapLiteralHelpers, &mapLiteralInterface,
		&splitSerial, &assignedLocals, &splitRounds, &roundJumps, &methodTargets, &methodTargetNames, &callableKeys, &visibleMethods, &methodValues, &namedGenericValues, &nominalViews, &breakResults,
		&openArraysNeeded, &openArraysShared, &arrayViewsRead, &valueErrorImpls, &openTextPrepared, &allFunctionSpecs, &unusedFailures, &checkerSpoke, &checkedPackages, &recursiveBodies, &libraryCallGraph,
		&sourceDirectory, &scopedProgram, &incomingScopedProgram, &scopedCallsNeeded, &semanticProjectionClasses,
		&compoundOperands, &sourceSites, &partSites, &packageReach, &placeholderFree, &siteNodes, &sourceSiteIDs, &sourceOrigins, &libraryOrigins, &libraryOriginFiles, &inlineSourceOrigins, &specViews,
		&callingLambdas, &testAudit, &compilerIncludeTests, &definitionValues, &definitionKinds, &definitionTypes,
		&allUnions, &allStructs, &bodyEvidence, &appliedBoundCache, &keptApplied, &captureBoundCache, &captureCombos, &captureRoutes, &implCaptureFns,
		&pendingImplRoutes, &designationRegionOf, &releaseRootOnce, &releaseRoot, &releaseRootError,
		&releaseDeclarationPaths, &closedJar, &nativeImage, &expansionVerdicts, &smallBodies, &replacedIn, &replaceCalls, &replacementScopes,
		&carrySources, &carried, &compilingUnit, &dynamicUnitPackage,
	}
	toolchainState = []any{&nativeOSOnce, &nativeOSBinary, &nativeOSError, &dynClassesOnce, &dynClasses, &dynClassesErr,
		&imageClassesOnce, &imageClasses, &imageClassesErr}
	startValues = map[any]reflect.Value{}
	for _, variable := range slices.Concat(compilerState, toolchainState) {
		value := reflect.New(reflect.TypeOf(variable).Elem()).Elem()
		value.Set(reflect.ValueOf(variable).Elem())
		if value.Kind() == reflect.Map && value.Len() != 0 {
			panic("graal: a compiler state map must start empty")
		}
		startValues[variable] = value
	}
}

// forgetCompilation puts the compiler in the state of a new process with the
// present environment.
func forgetCompilation() {
	restoreStart(compilerState)
	implementationMemo = implementationMemoMode()
	receiverReuse = receiverReuseMode()
	declaredNominals.byModule = map[*ast.Module]map[string]bool{}
	typeQualifiedCalls.byCall = map[*ast.FunctionCall]typeQualifiedRewrite{}
	typeQualifiedCalls.byMember = map[*ast.MemberAccessExpression]string{}
	moduleenv.RepeatNotes()
	// A failure is not kept: the next attempt can succeed.
	if environment := os.Environ(); nativeOSError != nil || dynClassesErr != nil || !slices.Equal(environment, toolchainEnvironment) {
		restoreStart(toolchainState)
		toolchainEnvironment = environment
	}
}

// rememberCompilation returns a function that puts the compiler back in its
// present state, for another attempt at the same program.
func rememberCompilation() func() {
	variables := append(slices.Clone(compilerState), syntaxMemos()...)
	values := make([]reflect.Value, len(variables))
	for i, variable := range variables {
		values[i] = copyOfState(reflect.ValueOf(variable).Elem())
	}
	return func() {
		for i, variable := range variables {
			reflect.ValueOf(variable).Elem().Set(copyOfState(values[i]))
		}
	}
}

// syntaxMemos are kept by syntax node in variables of other types.
func syntaxMemos() []any {
	return []any{&declaredNominals.byModule, &typeQualifiedCalls.byCall, &typeQualifiedCalls.byMember}
}

func copyOfState(value reflect.Value) reflect.Value {
	result := reflect.New(value.Type()).Elem()
	if value.Kind() != reflect.Map || value.IsNil() {
		result.Set(value)
		return result
	}
	result.Set(reflect.MakeMapWithSize(value.Type(), value.Len()))
	for entries := value.MapRange(); entries.Next(); {
		result.SetMapIndex(entries.Key(), entries.Value())
	}
	return result
}

func restoreStart(variables []any) {
	for _, variable := range variables {
		value := startValues[variable]
		if value.Kind() == reflect.Map && !value.IsNil() {
			value = reflect.MakeMap(value.Type())
		}
		reflect.ValueOf(variable).Elem().Set(value)
	}
}
