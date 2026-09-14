package semanticruntime

import "able/interpreter-go/internal/semanticabi"

// frozenStaticArrayAssociation reconciles the intentional kind mismatch left
// by whole-program lowering for static Array constructors: the
// self-contained flow image knows the imported nominal call while the merged
// program still carries an unselected builtin placeholder. The rule is tied
// to the language's native static-Array carrier, not to arbitrary nominal
// types, and every frozen identity must agree before a function is selected.
func (executor *Executor) frozenStaticArrayAssociation(
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	call semanticabi.ProgramCall,
	imageSource uint32,
	name string,
) (uint32, bool) {
	if image == nil || target.Kind != semanticabi.CallTargetImported ||
		target.Flags != 0 || target.PackageName == semanticabi.NoIndex ||
		target.OwnerType == semanticabi.NoIndex ||
		call.Kind != semanticabi.CallTargetBuiltin || call.Flags != 0 ||
		call.TargetFunction != semanticabi.NoIndex ||
		call.Capability != semanticabi.NoIndex ||
		call.InterfaceDefinition != semanticabi.NoIndex ||
		call.InterfaceSourceType != semanticabi.NoIndex ||
		call.InterfaceUpcast != semanticabi.NoIndex ||
		call.InterfaceUpcastCount != 0 ||
		call.Constraint != semanticabi.NoIndex ||
		!executor.exactCallSourceMatches(image, imageSource, call.Source) {
		return semanticabi.NoIndex, false
	}
	packageName, ok := imageSymbolAt(image, target.PackageName)
	if !ok || packageName != "able.kernel" ||
		executor.symbol(call.PackageName) != packageName {
		return semanticabi.NoIndex, false
	}
	imageName, ok := imageSymbolAt(image, target.Name)
	validSignature := staticArrayConstructorSignature(imageName, target.Arity) &&
		imageName == name
	if !ok || !validSignature ||
		executor.symbol(call.Name) != name || call.Arity != target.Arity {
		return semanticabi.NoIndex, false
	}
	imageOwner, ok := imageTypeAt(image, target.OwnerType)
	if !ok || !executor.staticArrayCarrierType(imageOwner) ||
		call.OwnerType == semanticabi.NoIndex ||
		int(call.OwnerType) >= len(executor.program.Types) {
		return semanticabi.NoIndex, false
	}
	programOwner := executor.symbol(executor.program.Types[call.OwnerType].Name)
	if !executor.staticArrayCarrierType(programOwner) ||
		executor.normalizeProgramOwner(imageOwner) !=
			executor.normalizeProgramOwner(programOwner) {
		return semanticabi.NoIndex, false
	}

	functionIndex, ok := executor.staticNominalMember(imageOwner, name)
	if !ok || int(functionIndex) >= len(executor.program.Functions) {
		return semanticabi.NoIndex, false
	}
	function := executor.program.Functions[functionIndex]
	if executor.symbol(function.Package) != packageName ||
		executor.symbol(function.Name) != name ||
		function.ParameterCount != target.Arity ||
		int(function.ReturnType) >= len(executor.program.Types) ||
		!executor.staticArrayCarrierType(
			executor.symbol(executor.program.Types[function.ReturnType].Name),
		) {
		return semanticabi.NoIndex, false
	}
	return functionIndex, true
}

func staticArrayConstructorSignature(name string, arity uint32) bool {
	return name == "new" && arity == 0 ||
		name == "with_capacity" && arity == 1
}

// staticArrayCarrierType recognizes the single language-level nominal carrier
// that the semantic runtime represents directly. Alias and re-export names are
// normalized through the same immutable nominal index used for member lookup.
func (executor *Executor) staticArrayCarrierType(name string) bool {
	owner := executor.normalizeProgramOwner(baseTypeName(name))
	arrayOwner := executor.normalizeProgramOwner("Array")
	return owner != "" && owner != "dynamic" &&
		arrayOwner != "" && arrayOwner != "dynamic" && owner == arrayOwner
}

func imageSymbolAt(image *semanticabi.Image, index uint32) (string, bool) {
	if image == nil || index == semanticabi.NoIndex || int(index) >= len(image.Strings) {
		return "", false
	}
	return image.Strings[index], true
}

func imageTypeAt(image *semanticabi.Image, index uint32) (string, bool) {
	if image == nil || index == semanticabi.NoIndex || int(index) >= len(image.Types) {
		return "", false
	}
	return imageSymbolAt(image, image.Types[index].Name)
}
