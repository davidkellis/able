//go:build !(js && wasm)

package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/runtime"
	"able/interpreter-go/pkg/typechecker"
)

// ProgramEvaluationOptions configures EvaluateProgram behaviour.
type ProgramEvaluationOptions struct {
	// SkipTypecheck bypasses the program-wide typechecker. Use this when diagnostics
	// have already been collected via TypecheckProgram.
	SkipTypecheck bool
	// AllowDiagnostics permits evaluation to proceed even when the typechecker
	// reports diagnostics. Diagnostics are still returned to the caller.
	AllowDiagnostics bool
}

// EvaluateProgram executes the modules in the provided program according to their
// dependency order. If typechecking is enabled (default), diagnostics are returned
// and evaluation is skipped when issues are detected.
func (i *Interpreter) EvaluateProgram(program *driver.Program, opts ProgramEvaluationOptions) (runtime.Value, *runtime.Environment, ProgramCheckResult, error) {
	if program == nil {
		return nil, nil, ProgramCheckResult{}, fmt.Errorf("interpreter: program is nil")
	}
	if program.Entry == nil || program.Entry.AST == nil {
		return nil, nil, ProgramCheckResult{}, fmt.Errorf("interpreter: program missing entry module")
	}
	i.SetNodeOrigins(cachedProgramNodeOrigins(program))

	var check ProgramCheckResult
	var restoreBytecodeInferenceFacts func()
	var restoreBytecodeMethodSelections func()
	if !opts.SkipTypecheck {
		var err error
		check, err = TypecheckProgram(program)
		if err != nil {
			return nil, nil, ProgramCheckResult{}, err
		}
		if typechecker.HasErrors(check.Diagnostics) && !opts.AllowDiagnostics {
			return nil, nil, check, nil
		}
		restoreBytecodeInferenceFacts, restoreBytecodeMethodSelections = i.installCheckedProgram(program, check)
	} else if err := cachedPrepareProgramForEvaluation(program); err != nil {
		return nil, nil, ProgramCheckResult{}, err
	} else {
		i.installRuntimeInferenceFacts(nil)
		i.installRuntimeUsingCallTargets(ProgramCheckResult{}, nil)
		restoreBytecodeInferenceFacts = i.pushBytecodeInferenceFacts(nil)
		restoreBytecodeMethodSelections = i.pushBytecodeMethodSelections(nil)
	}
	defer restoreBytecodeInferenceFacts()
	defer restoreBytecodeMethodSelections()

	prevEnabled := i.typecheckerEnabled
	prevStrict := i.typecheckerStrict
	prevChecker := i.typechecker
	if prevEnabled {
		i.DisableTypechecker()
		defer i.EnableTypechecker(TypecheckConfig{Checker: prevChecker, FailFast: prevStrict})
	}
	if _, err := i.prepareExternHostImageForProgram(program); err != nil {
		return nil, nil, check, err
	}

	var entryEnv *runtime.Environment
	var entryValue runtime.Value = runtime.NilValue{}
	for _, mod := range program.Modules {
		if mod == nil || mod.AST == nil {
			continue
		}
		val, env, err := i.evaluateLoadedProgramModule(mod)
		if err != nil {
			source := "<unknown>"
			if len(mod.Files) > 0 {
				source = mod.Files[0]
			}
			return nil, nil, check, fmt.Errorf("interpreter: evaluation error in package %s (e.g., %s): %w", mod.Package, source, err)
		}
		if mod.Package == program.Entry.Package {
			entryEnv = env
			entryValue = val
		}
	}

	if entryEnv == nil {
		entryEnv = i.GlobalEnvironment()
	}
	return entryValue, entryEnv, check, nil
}

// UseCheckedProgram installs a checked program's results (the types the
// checker gave contextual literals and bindings, and its implementation
// selections) for modules evaluated afterwards, as EvaluateProgram does for
// its own check. The returned function restores the previous state.
func (i *Interpreter) UseCheckedProgram(program *driver.Program, check ProgramCheckResult) func() {
	restoreFacts, restoreSelections := i.installCheckedProgram(program, check)
	return func() {
		restoreSelections()
		restoreFacts()
	}
}

func (i *Interpreter) installCheckedProgram(program *driver.Program, check ProgramCheckResult) (func(), func()) {
	facts := bytecodeInferenceFactsForCheckedProgram(program, check)
	i.installRuntimeInferenceFacts(facts)
	i.installRuntimeUsingCallTargets(check, facts)
	restoreFacts := i.pushBytecodeInferenceFacts(facts)
	restoreSelections := i.pushBytecodeMethodSelections(bytecodeMethodSelectionsForCheckedProgram(program, check))
	return restoreFacts, restoreSelections
}

func mergeNodeOrigins(modules []*driver.Module) map[ast.Node]string {
	if len(modules) == 0 {
		return nil
	}
	origins := make(map[ast.Node]string)
	for _, mod := range modules {
		if mod == nil || len(mod.NodeOrigins) == 0 {
			continue
		}
		for node, origin := range mod.NodeOrigins {
			if node == nil {
				continue
			}
			origins[node] = origin
		}
	}
	if len(origins) == 0 {
		return nil
	}
	return origins
}
