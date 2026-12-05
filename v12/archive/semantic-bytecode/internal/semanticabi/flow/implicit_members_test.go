package flow

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func TestImplicitMemberUsesFirstParameterAndRejectsMissingReceiver(t *testing.T) {
	read := ast.Fn(
		"read",
		[]*ast.FunctionParameter{ast.Param("box", ast.Ty("Box"))},
		[]ast.Statement{ast.ImplicitMember("value")},
		ast.Ty("i32"), nil, nil, false, false,
	)
	module := ast.NewModule(
		[]ast.Statement{read}, nil,
		ast.Pkg([]interface{}{"implicit_member"}, false),
	)
	image, _, err := LowerFunction(
		module, "read", "implicit_member.able", 1_830,
	)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, instruction := range image.Instructions {
		if instruction.Opcode == semanticabi.OpGetMemberValue &&
			len(instruction.Operands) == 4 && instruction.Operands[2] == 0 {
			found = true
		}
	}
	if !found {
		t.Fatal("implicit member did not read from parameter zero")
	}

	missing := ast.Fn(
		"missing", nil,
		[]ast.Statement{ast.ImplicitMember("value")},
		ast.Ty("i32"), nil, nil, false, false,
	)
	module = ast.NewModule(
		[]ast.Statement{missing}, nil,
		ast.Pkg([]interface{}{"implicit_member"}, false),
	)
	_, _, err = LowerFunction(
		module, "missing", "implicit_member.able", 1_831,
	)
	if err == nil || !strings.Contains(err.Error(), "requires a first parameter") {
		t.Fatalf("missing implicit receiver error = %v", err)
	}
}

func TestImplicitMemberPipeUsesSubjectForBothPipeOperators(t *testing.T) {
	for index, operator := range []string{"|>", "|>>"} {
		t.Run(operator, func(t *testing.T) {
			body := ast.Bin(
				operator,
				ast.Int(2),
				ast.CallExpr(ast.ImplicitMember("inc")),
			)
			function := ast.Fn(
				"pipe", nil, []ast.Statement{body}, ast.Ty("i32"),
				nil, nil, false, false,
			)
			module := ast.NewModule(
				[]ast.Statement{function}, nil,
				ast.Pkg([]interface{}{"implicit_member_pipe"}, false),
			)
			image, _, err := LowerFunction(
				module,
				"pipe",
				"implicit_member_pipe.able",
				uint64(1_832+index),
			)
			if err != nil {
				t.Fatal(err)
			}
			for _, instruction := range image.Instructions {
				if instruction.Opcode != semanticabi.OpInvoke ||
					len(instruction.Operands) != 4 {
					continue
				}
				target := image.CallTargets[instruction.Operands[1]]
				if target.Kind == semanticabi.CallTargetMember &&
					image.Strings[target.Name] == "inc" {
					return
				}
			}
			t.Fatal("implicit pipe member did not receive one subject operand")
		})
	}
}
