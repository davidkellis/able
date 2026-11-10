package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type implicitReceiverBinding struct {
	value runtime.Value
	owner *runtime.Environment
	name  string
}

func (s *evalState) pushImplicitReceiver(value runtime.Value) {
	if s != nil {
		s.implicitReceivers = append(s.implicitReceivers, implicitReceiverBinding{value: value})
	}
}

func (s *evalState) pushImplicitReceiverForCall(value runtime.Value, env *runtime.Environment, declaration ast.Node) {
	if s == nil {
		return
	}
	frame := implicitReceiverBinding{value: value}
	if name := implicitParameterName(declaration); name != "" && env != nil {
		if _, owner, found := env.LookupWithOwner(name); found {
			frame.owner, frame.name = owner, name
		}
	}
	s.implicitReceivers = append(s.implicitReceivers, frame)
}

func (s *evalState) popImplicitReceiver() {
	if s == nil || len(s.implicitReceivers) == 0 {
		return
	}
	last := len(s.implicitReceivers) - 1
	s.implicitReceivers[last] = implicitReceiverBinding{}
	s.implicitReceivers = s.implicitReceivers[:last]
}

func (s *evalState) currentImplicitReceiver() (runtime.Value, bool) {
	if s == nil || len(s.implicitReceivers) == 0 {
		return nil, false
	}
	frame := s.implicitReceivers[len(s.implicitReceivers)-1]
	if frame.owner != nil {
		if value, found := frame.owner.LookupInCurrentScope(frame.name); found {
			return value, true
		}
	}
	return frame.value, true
}

func implicitParameterName(declaration ast.Node) string {
	var params []*ast.FunctionParameter
	switch fn := declaration.(type) {
	case *ast.FunctionDefinition:
		if fn == nil || fn.IsMethodShorthand {
			return ""
		}
		params = fn.Params
	case *ast.LambdaExpression:
		if fn == nil {
			return ""
		}
		params = fn.Params
	}
	if len(params) != 0 && params[0] != nil {
		if id, ok := params[0].Name.(*ast.Identifier); ok && id != nil {
			return id.Name
		}
	}
	return ""
}

func mutableImplicitParameter(def *ast.FunctionDefinition) bool {
	name := implicitParameterName(def)
	if name == "" || !blockUsesImplicitMember(def.Body) {
		return false
	}
	written := false
	ast.Walk(def.Body, func(node ast.Node) bool {
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			ast.Walk(assignment.Left, func(target ast.Node) bool {
				switch target.(type) {
				case *ast.MemberAccessExpression, *ast.IndexExpression:
					return false
				}
				if id, ok := target.(*ast.Identifier); ok && id.Name == name {
					written = true
				}
				return true
			})
		}
		return !written
	})
	return written
}
