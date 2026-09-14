package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

// EffectValue is the pointer-free payload admitted at a structured host
// boundary. Identity-bearing values cross only as generation-checked host IDs.
type EffectValue struct {
	Tag    uint32
	Aux    uint32
	Scalar uint64
	Bytes  []byte
	HostID semanticabi.ObjectID
}

// EffectRequest describes one declared host operation. Ordinary Able calls,
// values, collections, and control flow never use this path.
type EffectRequest struct {
	Kind       EffectKind
	Capability string
	Source     uint32
	Arguments  []EffectValue
}

type EffectStatus uint8

const (
	EffectResolved EffectStatus = iota + 1
	EffectRejected
	EffectFailed
)

// EffectResult is an explicit completion record rather than a runtime.Value
// callback. Retained semantic cells stay in the HostRegistry.
type EffectResult struct {
	Status EffectStatus
	Value  EffectValue
	Error  string
}

type EffectHandler func(EffectRequest) EffectResult

// FeatureSupport is the complete capability surface implemented by the
// semantic executor. Selection and audit callers share this list so retained
// executor support cannot drift out of admission accounting.
func FeatureSupport() []semanticabi.ProgramFeatureSupport {
	result := []semanticabi.ProgramFeatureSupport{
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.host.print"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "able.math.hypot"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "fs_read_lines_prefix_text_fast"},
		{Kind: semanticabi.ProgramFeatureHostEffect, Name: "fs_split_lines_fast"},
	}
	return append(result, M4FeatureSupport()...)
}

// M4FeatureSupport is the structured-concurrency subset implemented by the
// semantic executor.
func M4FeatureSupport() []semanticabi.ProgramFeatureSupport {
	names := []string{
		"able.host.future.spawn",
		"able.host.future.await",
		"able.host.future.yield",
		"able.host.future.cancelled",
		"able.host.future.flush",
		"able.host.future.pending_tasks",
		"able.host.future.cancel",
		"able.host.future.value",
		"able.host.future.status",
		"able.host.channel.new",
		"able.host.channel.send",
		"able.host.channel.receive",
		"able.host.channel.try_send",
		"able.host.channel.try_receive",
		"able.host.channel.close",
		"able.host.channel.is_closed",
		"able.host.mutex.new",
		"able.host.mutex.lock",
		"able.host.mutex.unlock",
	}
	result := make([]semanticabi.ProgramFeatureSupport, len(names))
	for index, name := range names {
		result[index] = semanticabi.ProgramFeatureSupport{
			Kind: semanticabi.ProgramFeatureConcurrency,
			Name: name,
		}
	}
	return result
}

func (executor *Executor) structuredHostEffect(
	name string,
	kind EffectKind,
	source uint32,
	arguments []executionValue,
) (executionValue, error) {
	if executor.hosts.Effect == nil {
		return executionValue{}, fmt.Errorf("semanticruntime: undeclared host effect %s", name)
	}
	request := EffectRequest{
		Kind: kind, Capability: name, Source: source,
		Arguments: make([]EffectValue, len(arguments)),
	}
	for index, argument := range arguments {
		value, err := executor.effectValue(argument)
		if err != nil {
			return executionValue{}, fmt.Errorf("semanticruntime: effect %s argument %d: %w", name, index, err)
		}
		request.Arguments[index] = value
	}
	result := executor.hosts.Effect(request)
	switch result.Status {
	case EffectResolved:
		return executor.executionEffectValue(result.Value)
	case EffectRejected:
		return executionValue{}, fmt.Errorf("semanticruntime: host rejected effect %s: %s", name, result.Error)
	case EffectFailed:
		return executionValue{}, fmt.Errorf("semanticruntime: host effect %s failed: %s", name, result.Error)
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: host effect %s returned invalid status %d", name, result.Status)
	}
}

func (executor *Executor) effectValue(value executionValue) (EffectValue, error) {
	if value.isWide() {
		cell, err := executor.materializeValue(value)
		if err != nil {
			return EffectValue{}, err
		}
		value = executionCell(cell)
	}
	descriptor, ok := semanticabi.KindByTag(value.tag())
	if !ok {
		return EffectValue{}, fmt.Errorf("unknown semantic tag %d", value.tag())
	}
	result := EffectValue{Tag: value.tag(), Aux: value.aux()}
	switch descriptor.Class {
	case semanticabi.KindImmediate:
		if value.cell.IsIndirectImmediate() {
			return EffectValue{}, fmt.Errorf("identity-bearing wide scalar is not a copied effect payload")
		}
		result.Scalar = value.payload()
	case semanticabi.KindHostRegistry:
		result.HostID = semanticabi.ObjectID(value.payload())
	case semanticabi.KindSharedHeap:
		if value.tag() != semanticabi.TagKindString {
			return EffectValue{}, fmt.Errorf("identity-bearing semantic graph requires preflight rejection")
		}
		text, err := executor.stringValue(value)
		if err != nil {
			return EffectValue{}, err
		}
		result.Bytes = []byte(text)
	default:
		return EffectValue{}, fmt.Errorf("unsupported semantic class %d", descriptor.Class)
	}
	return result, nil
}

func (executor *Executor) executionEffectValue(value EffectValue) (executionValue, error) {
	descriptor, ok := semanticabi.KindByTag(value.Tag)
	if !ok {
		return executionValue{}, fmt.Errorf("structured effect returned unknown tag %d", value.Tag)
	}
	switch descriptor.Class {
	case semanticabi.KindImmediate:
		return executionImmediate(value.Tag, value.Aux, value.Scalar)
	case semanticabi.KindHostRegistry:
		cell, err := executor.instance.Hosts().Cell(value.Tag, value.HostID)
		return executionCell(cell), err
	case semanticabi.KindSharedHeap:
		if value.Tag != semanticabi.TagKindString {
			return executionValue{}, fmt.Errorf("structured effect cannot reconstruct semantic tag %d", value.Tag)
		}
		cell, err := executor.newString(string(value.Bytes))
		return executionCell(cell), err
	default:
		return executionValue{}, fmt.Errorf("structured effect returned unsupported class %d", descriptor.Class)
	}
}
