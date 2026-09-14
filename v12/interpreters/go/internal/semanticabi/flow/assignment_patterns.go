package flow

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

type arrayAssignmentTarget struct {
	binding binding
	isNew   bool
}

// lowerArrayPatternAssignment composes assignment control flow with the
// shared frozen match-pattern graph. PatternBind writes only staging
// registers; source bindings and captures change after the full match and all
// required interface conversions succeed.
func (lower *lowerer) lowerArrayPatternAssignment(
	assignment *ast.AssignmentExpression,
	pattern *ast.ArrayPattern,
	right uint32,
) (uint32, error) {
	if assignment.Operator != ast.AssignmentDeclare &&
		assignment.Operator != ast.AssignmentAssign {
		return 0, fmt.Errorf(
			"semanticabi flow: compound assignment %q is not valid for Array patterns",
			assignment.Operator,
		)
	}
	bindingStart := uint32(len(lower.image.PatternBinds))
	patternID, err := lower.freezePattern(pattern, lower.registerType(right))
	if err != nil {
		return 0, err
	}
	bindingCount := uint32(len(lower.image.PatternBinds)) - bindingStart
	targets, newBindings := lower.arrayAssignmentTargets(
		bindingStart,
		bindingCount,
		assignment.Operator,
	)
	if assignment.Operator == ast.AssignmentDeclare && newBindings == 0 {
		return 0, fmt.Errorf("semanticabi flow: := requires at least one new binding")
	}

	origin := lower.current
	result := lower.newRegister(lower.dynamicType())
	condition := lower.newRegister(lower.boolType())
	successBlock := lower.newBlock()
	failureBlock := lower.newBlock()
	mergeBlock := lower.newBlock()
	siteID := uint32(len(lower.image.MatchSites))
	clauseStart := uint32(len(lower.image.MatchClauses))
	targetStart := uint32(len(lower.image.PatternAssignmentTargets))
	for offset, target := range targets {
		flags := uint32(0)
		capture := semanticabi.NoIndex
		if target.isNew {
			flags |= semanticabi.PatternAssignmentTargetNewBinding
		}
		if target.binding.captured {
			flags |= semanticabi.PatternAssignmentTargetCaptured
			capture = target.binding.capture
		}
		lower.image.PatternAssignmentTargets = append(
			lower.image.PatternAssignmentTargets,
			semanticabi.PatternAssignmentTargetRecord{
				Binding:  bindingStart + uint32(offset),
				Register: target.binding.register,
				Type:     target.binding.typeID,
				Capture:  capture,
				Flags:    flags,
			},
		)
	}
	lower.image.MatchClauses = append(
		lower.image.MatchClauses,
		semanticabi.MatchClauseRecord{
			Function: 0, Pattern: patternID,
			BindingStart: bindingStart, BindingCount: bindingCount,
			TestBlock: origin, GuardBlock: semanticabi.NoIndex,
			BodyBlock: successBlock, NextBlock: failureBlock,
		},
	)
	lower.image.MatchSites = append(
		lower.image.MatchSites,
		semanticabi.MatchSiteRecord{
			Function: 0, ClauseStart: clauseStart, ClauseCount: 1,
			AssignmentTargetStart: targetStart,
			AssignmentTargetCount: bindingCount,
			Flags:                 semanticabi.MatchSiteFlagAssignment,
		},
	)
	if err := lower.emitTo(
		origin,
		assignment,
		semanticabi.OpPatternTest,
		condition,
		right,
		siteID,
		0,
	); err != nil {
		return 0, err
	}
	if err := lower.emitTo(
		origin,
		assignment,
		semanticabi.OpBranch,
		condition,
		successBlock,
		failureBlock,
	); err != nil {
		return 0, err
	}

	lower.setCurrent(successBlock)
	staged := make([]uint32, bindingCount)
	for offset := uint32(0); offset < bindingCount; offset++ {
		patternBinding := lower.image.PatternBinds[bindingStart+offset]
		staged[offset] = lower.newRegister(patternBinding.Type)
		if err := lower.emit(
			assignment.Left,
			semanticabi.OpPatternBind,
			staged[offset],
			patternBinding.Type,
			siteID,
			0,
			offset,
		); err != nil {
			return 0, err
		}
	}
	for offset, target := range targets {
		converted, err := lower.stageArrayAssignmentValue(
			assignment,
			target.binding,
			staged[offset],
		)
		if err != nil {
			return 0, err
		}
		staged[offset] = converted
	}
	for offset, target := range targets {
		if err := lower.emit(
			assignment,
			semanticabi.OpMoveValue,
			target.binding.register,
			staged[offset],
		); err != nil {
			return 0, err
		}
		if target.binding.captured {
			if err := lower.emit(
				assignment,
				semanticabi.OpStoreCapture,
				target.binding.capture,
				target.binding.register,
			); err != nil {
				return 0, err
			}
		}
	}
	if err := lower.emit(
		assignment,
		semanticabi.OpMoveValue,
		result,
		right,
	); err != nil {
		return 0, err
	}
	if err := lower.emit(assignment, semanticabi.OpJump, mergeBlock); err != nil {
		return 0, err
	}

	lower.setCurrent(failureBlock)
	if err := lower.emit(
		assignment,
		semanticabi.OpPatternMismatch,
		result,
		siteID,
	); err != nil {
		return 0, err
	}
	if err := lower.emit(assignment, semanticabi.OpJump, mergeBlock); err != nil {
		return 0, err
	}
	lower.setCurrent(mergeBlock)
	return result, nil
}

func (lower *lowerer) arrayAssignmentTargets(
	bindingStart uint32,
	bindingCount uint32,
	operator ast.AssignmentOperator,
) ([]arrayAssignmentTarget, int) {
	targets := make([]arrayAssignmentTarget, bindingCount)
	newBindings := 0
	for offset := uint32(0); offset < bindingCount; offset++ {
		record := lower.image.PatternBinds[bindingStart+offset]
		name := lower.image.Strings[record.Name]
		var target binding
		var found bool
		if operator == ast.AssignmentDeclare {
			target, found = lower.scopes[len(lower.scopes)-1][name]
		} else {
			target, found = lower.lookup(name)
		}
		if !found {
			target = binding{
				register: lower.newRegister(record.Type),
				typeID:   record.Type,
			}
			lower.bind(name, target)
			newBindings++
		}
		targets[offset] = arrayAssignmentTarget{binding: target, isNew: !found}
	}
	return targets, newBindings
}

func (lower *lowerer) stageArrayAssignmentValue(
	assignment *ast.AssignmentExpression,
	target binding,
	value uint32,
) (uint32, error) {
	if target.typeID == lower.registerType(value) {
		return value, nil
	}
	targetName := lower.image.Strings[lower.image.Types[target.typeID].Name]
	if !lower.interfaceTypes[baseFlowTypeName(targetName)] {
		return value, nil
	}
	converted := lower.newRegister(target.typeID)
	err := lower.emit(
		assignment,
		semanticabi.OpInterfaceUpcast,
		converted,
		target.typeID,
		value,
		lower.nextInterfaceUpcastSite(),
	)
	return converted, err
}
