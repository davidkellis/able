package programlower

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

// CheckedProgram binds one loader result to its authoritative whole-program
// typecheck. Its fields stay private so lowering cannot accidentally consume a
// check result produced for another program.
type CheckedProgram struct {
	loaded *driver.Program
	check  typechecker.CheckResult
}

// CheckProgram performs the whole-program check used by semantic lowering.
func CheckProgram(loaded *driver.Program) (*CheckedProgram, error) {
	if loaded == nil || loaded.Entry == nil || len(loaded.Modules) == 0 {
		return nil, fmt.Errorf("loaded program is empty")
	}
	check, err := typechecker.NewProgramChecker().Check(loaded)
	if err != nil {
		return nil, err
	}
	return &CheckedProgram{loaded: loaded, check: check}, nil
}

// Lower freezes the exact loader result associated with this check.
func (checked *CheckedProgram) Lower(
	sourceRoot string,
	programID uint64,
	options Options,
) (*semanticabi.ProgramImage, ProgramCoverage, error) {
	if checked == nil || checked.loaded == nil {
		return nil, ProgramCoverage{}, fmt.Errorf("semanticabi program lowering: checked program is empty")
	}
	if programID == 0 {
		return nil, ProgramCoverage{}, fmt.Errorf("semanticabi program lowering: program id zero is invalid")
	}
	return lowerCheckedProgram(
		checked.loaded,
		sourceRoot,
		programID,
		options,
		checked.check,
	)
}

// Result returns the authoritative diagnostics and inference facts. Callers
// should request it after Lower so the private lowering copy cannot be changed.
func (checked *CheckedProgram) Result() typechecker.CheckResult {
	if checked == nil {
		return typechecker.CheckResult{}
	}
	return checked.check
}
