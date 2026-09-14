package programlower

import (
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

type functionEvent struct {
	node   ast.Node
	source uint32
}

func scanFunction(builder *programBuilder, entry *functionEntry, imports map[string]string, locals map[string]uint32, packageName string, options Options) (bool, int, error) {
	hasConcurrency := false
	unsupported := false
	astNodes := 0
	events := make([]functionEvent, 0)
	var scanErr error
	ast.Walk(entry.function, func(node ast.Node) bool {
		if scanErr != nil {
			return false
		}
		astNodes++
		switch value := node.(type) {
		case *ast.SpawnExpression:
			hasConcurrency = true
		case *ast.AwaitExpression:
			hasConcurrency = true
		case *ast.FunctionCall:
			if _, _, ok := concurrencyCapabilityName(expressionName(value.Callee), imports, true); ok {
				hasConcurrency = true
			}
		}
		indexAssignment := false
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			_, indexAssignment = assignment.Left.(*ast.IndexExpression)
		}
		switch node.(type) {
		case *ast.SpawnExpression, *ast.AwaitExpression, *ast.DynImportStatement,
			*ast.FunctionCall, *ast.IndexExpression, *ast.RangeExpression:
			source, err := builder.source(node, entry.source)
			if err != nil {
				scanErr = err
				return false
			}
			events = append(events, functionEvent{node: node, source: source})
		default:
			if indexAssignment {
				source, err := builder.source(node, entry.source)
				if err != nil {
					scanErr = err
					return false
				}
				events = append(events, functionEvent{node: node, source: source})
			}
		}
		return true
	})
	if scanErr != nil {
		return false, astNodes, scanErr
	}
	for _, event := range events {
		switch value := event.node.(type) {
		case *ast.SpawnExpression:
			addRequiredCapability(builder, semanticabi.ProgramFeatureConcurrency, "able.host.future.spawn", event.source, entry.index, semanticabi.ProgramEffectFuture)
		case *ast.AwaitExpression:
			addRequiredCapability(builder, semanticabi.ProgramFeatureConcurrency, "able.host.future.await", event.source, entry.index, semanticabi.ProgramEffectFuture)
		case *ast.DynImportStatement:
			builder.feature(semanticabi.ProgramFeatureDynamic, importPath(value.PackagePath), event.source, entry.index, semanticabi.NoIndex)
			unsupported = true
		case *ast.FunctionCall:
			if err := addCall(builder, entry, value, event.source, imports, locals, packageName, options, hasConcurrency, &unsupported); err != nil {
				return false, astNodes, err
			}
		case *ast.IndexExpression:
			addIndexProtocolCall(
				builder,
				entry.index,
				semanticabi.NoIndex,
				event.source,
				"get",
				1,
				semanticabi.ProgramCallIndexGet,
			)
		case *ast.AssignmentExpression:
			addIndexProtocolCall(
				builder,
				entry.index,
				semanticabi.NoIndex,
				event.source,
				"set",
				2,
				semanticabi.ProgramCallIndexSet,
			)
		case *ast.RangeExpression:
			addRangeProtocolCall(
				builder,
				entry.index,
				semanticabi.NoIndex,
				event.source,
				value,
			)
		}
	}
	return unsupported, astNodes, nil
}

func addRangeProtocolCall(
	builder *programBuilder,
	caller, initializer, source uint32,
	expression *ast.RangeExpression,
) {
	name := "exclusive_range"
	flags := semanticabi.ProgramCallRangeExclusive
	if expression != nil && expression.Inclusive {
		name = "inclusive_range"
		flags = semanticabi.ProgramCallRangeInclusive
	}
	builder.program.Calls = append(builder.program.Calls, semanticabi.ProgramCall{
		Caller: caller, CallerInitializer: initializer,
		Source: source, Kind: semanticabi.CallTargetMember,
		PackageName:          semanticabi.NoIndex,
		OwnerType:            builder.typeIndex("dynamic"),
		Name:                 builder.symbol(name),
		Arity:                2,
		TargetFunction:       semanticabi.NoIndex,
		Capability:           semanticabi.NoIndex,
		InterfaceDefinition:  semanticabi.NoIndex,
		InterfaceSourceType:  semanticabi.NoIndex,
		InterfaceUpcast:      semanticabi.NoIndex,
		InterfaceUpcastCount: 0,
		Constraint:           semanticabi.NoIndex,
		Flags:                flags,
	})
}

func addIndexProtocolCall(
	builder *programBuilder,
	caller, initializer, source uint32,
	name string,
	arity uint32,
	flags uint32,
) {
	builder.program.Calls = append(builder.program.Calls, semanticabi.ProgramCall{
		Caller: caller, CallerInitializer: initializer,
		Source: source, Kind: semanticabi.CallTargetMember,
		PackageName:          semanticabi.NoIndex,
		OwnerType:            builder.typeIndex("dynamic"),
		Name:                 builder.symbol(name),
		Arity:                arity,
		TargetFunction:       semanticabi.NoIndex,
		Capability:           semanticabi.NoIndex,
		InterfaceDefinition:  semanticabi.NoIndex,
		InterfaceSourceType:  semanticabi.NoIndex,
		InterfaceUpcast:      semanticabi.NoIndex,
		InterfaceUpcastCount: 0,
		Constraint:           semanticabi.NoIndex,
		Flags:                flags,
	})
}

func addCall(builder *programBuilder, entry *functionEntry, call *ast.FunctionCall, source uint32, imports map[string]string, locals map[string]uint32, packageName string, options Options, concurrencyContext bool, unsupported *bool) error {
	fullName := expressionName(call.Callee)
	if fullName == "" {
		if member, implicit := call.Callee.(*ast.ImplicitMemberExpression); implicit &&
			member != nil && member.Member != nil {
			fullName = member.Member.Name
		} else if _, callable := call.Callee.(*ast.LambdaExpression); callable {
			fullName = "<callable>"
		} else {
			fullName = "<dynamic-call>"
			builder.feature(semanticabi.ProgramFeatureDynamic, fullName, source, entry.index, semanticabi.NoIndex)
			*unsupported = true
		}
	}
	record := semanticabi.ProgramCall{
		Caller: entry.index, CallerInitializer: semanticabi.NoIndex,
		Source: source, Kind: semanticabi.CallTargetBuiltin,
		PackageName: semanticabi.NoIndex, OwnerType: semanticabi.NoIndex,
		Name: builder.symbol(fullName), Arity: uint32(len(call.Arguments)),
		TargetFunction: semanticabi.NoIndex, Capability: semanticabi.NoIndex,
		InterfaceDefinition:  semanticabi.NoIndex,
		InterfaceSourceType:  semanticabi.NoIndex,
		InterfaceUpcast:      semanticabi.NoIndex,
		InterfaceUpcastCount: 0,
		Constraint:           semanticabi.NoIndex,
	}
	if _, implicit := call.Callee.(*ast.ImplicitMemberExpression); implicit {
		record.Kind = semanticabi.CallTargetMember
		record.OwnerType = builder.typeIndex("dynamic")
	}
	if target, ok := locals[fullName]; ok {
		record.Kind = semanticabi.CallTargetLocal
		record.PackageName = builder.symbol(packageName)
		record.TargetFunction = target
	} else if qualifier, member, ok := splitQualified(fullName); ok {
		record.Name = builder.symbol(member)
		if imported, exists := imports[qualifier]; exists {
			record.Kind = semanticabi.CallTargetImported
			record.PackageName = builder.symbol(imported)
			record.OwnerType = builder.typeIndex(qualifier)
		} else {
			record.Kind = semanticabi.CallTargetMember
			record.OwnerType = builder.typeIndex("dynamic")
		}
	}
	if name, effectKind, ok := hostCapabilityName(fullName, imports, options); ok {
		record.Capability = builder.capability(name, effectKind)
		builder.feature(semanticabi.ProgramFeatureHostEffect, name, source, entry.index, semanticabi.NoIndex)
	}
	if name, effectKind, ok := concurrencyCapabilityName(fullName, imports, concurrencyContext); ok {
		record.Capability = builder.capability(name, effectKind)
		builder.feature(semanticabi.ProgramFeatureConcurrency, name, source, entry.index, semanticabi.NoIndex)
	}
	builder.program.Calls = append(builder.program.Calls, record)
	return nil
}

func hostCapabilityName(name string, imports map[string]string, options Options) (string, semanticabi.ProgramEffectKind, bool) {
	if name == "print" {
		return "able.host.print", semanticabi.ProgramEffectNativeCall, true
	}
	qualified := name
	if qualifier, member, ok := splitQualified(name); ok {
		if packageName, imported := imports[qualifier]; imported {
			qualified = packageName + "." + member
		}
	}
	if effect, ok := options.HostEffects[qualified]; ok {
		return qualified, effect.EffectKind, true
	}
	_, ok := options.HostFunctions[qualified]
	return qualified, semanticabi.ProgramEffectNativeCall, ok
}

func concurrencyCapabilityName(name string, imports map[string]string, context bool) (string, semanticabi.ProgramEffectKind, bool) {
	switch name {
	case "__able_mutex_new":
		return "able.host.mutex.new", semanticabi.ProgramEffectMutex, true
	case "__able_mutex_lock":
		return "able.host.mutex.lock", semanticabi.ProgramEffectMutex, true
	case "__able_mutex_unlock":
		return "able.host.mutex.unlock", semanticabi.ProgramEffectMutex, true
	case "__able_channel_new":
		return "able.host.channel.new", semanticabi.ProgramEffectChannel, true
	case "__able_channel_send":
		return "able.host.channel.send", semanticabi.ProgramEffectChannel, true
	case "__able_channel_receive":
		return "able.host.channel.receive", semanticabi.ProgramEffectChannel, true
	case "__able_channel_try_send":
		return "able.host.channel.try_send", semanticabi.ProgramEffectChannel, true
	case "__able_channel_try_receive":
		return "able.host.channel.try_receive", semanticabi.ProgramEffectChannel, true
	case "__able_channel_close":
		return "able.host.channel.close", semanticabi.ProgramEffectChannel, true
	case "__able_channel_is_closed":
		return "able.host.channel.is_closed", semanticabi.ProgramEffectChannel, true
	}
	switch name {
	case "future_yield":
		return "able.host.future.yield", semanticabi.ProgramEffectFuture, true
	case "future_cancelled":
		return "able.host.future.cancelled", semanticabi.ProgramEffectFuture, true
	case "future_flush":
		return "able.host.future.flush", semanticabi.ProgramEffectFuture, true
	case "future_pending_tasks":
		return "able.host.future.pending_tasks", semanticabi.ProgramEffectFuture, true
	}
	if qualifier, member, ok := splitQualified(name); ok {
		if (imports[qualifier] == "able.kernel" ||
			imports[qualifier] == "able.concurrency") &&
			qualifier == "Channel" && member == "new" {
			return "able.host.channel.new", semanticabi.ProgramEffectChannel, true
		}
		if imports[qualifier] == "able.kernel" && qualifier == "Mutex" && member == "new" {
			return "able.host.mutex.new", semanticabi.ProgramEffectMutex, true
		}
		if context {
			switch member {
			case "send", "receive", "try_send", "try_receive", "close", "is_closed":
				return "able.host.channel." + member, semanticabi.ProgramEffectChannel, true
			case "cancel", "value", "status":
				return "able.host.future." + member, semanticabi.ProgramEffectFuture, true
			case "lock", "unlock":
				return "able.host.mutex." + member, semanticabi.ProgramEffectMutex, true
			}
		}
	}
	return "", 0, false
}

func addRequiredCapability(builder *programBuilder, kind semanticabi.ProgramFeatureKind, name string, source, ownerFunction uint32, effectKind semanticabi.ProgramEffectKind) {
	builder.capability(name, effectKind)
	builder.feature(kind, name, source, ownerFunction, semanticabi.NoIndex)
}

func importPath(parts []*ast.Identifier) string {
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != nil {
			names = append(names, part.Name)
		}
	}
	if len(names) == 0 {
		return "<dynamic-import>"
	}
	return strings.Join(names, ".")
}
