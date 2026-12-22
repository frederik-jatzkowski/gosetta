package promotemodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

func TestRewriteProgram(t *testing.T) {
	left := ssa.Register{Site: 1, Type: typedir.U8}
	operand := ssa.Register{Site: 2, Type: typedir.U8}
	value := ssa.Register{Site: 3, Type: typedir.U8}
	noParams := lean.List[ssa.Parameter]{}
	noCode := lean.List[ssa.Instruction]{}
	edge := ssa.MakeEdge(1, noParams)
	halt := ssa.MakeHalt()
	binary := ssa.MakeBinary(value, ssa.Sub, left, operand)
	literal := ssa.MakeLiteral(operand, 7)
	static := ssa.MakeStaticLiteral(operand, 7)

	for _, tt := range []struct {
		name    string
		code    lean.List[ssa.Instruction]
		end     ssa.End
		promote bool
	}{
		{"right operand across a block", items(binary), halt, true},
		{"fused comparison", noCode, ssa.MakeCompareBranch(ssa.Equal, left, operand, edge, edge), true},
		{"also read by output", items(binary, ssa.MakeOutput(operand)), halt, false},
		{"also passed on an edge", items(binary), ssa.MakeJump(ssa.MakeEdge(1, items(ssa.MakeParameter(operand)))), false},
		{"used as both operands", items(ssa.MakeBinary(value, ssa.Sub, operand, operand)), halt, false},
		{"unused literal", noCode, halt, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			consumer := ssa.MakeBlock(1, noParams, tt.code, tt.end)
			entry := ssa.MakeBlock(0, noParams, items(ssa.MakeLiteral(left, 9), literal), ssa.MakeJump(edge))
			input := ssa.MakeProgram(items(entry, consumer))
			got := RewriteProgram(input)
			if !tt.promote {
				if got.IsSome() {
					t.Fatal("unexpected promotion")
				}
				return
			}
			want := ssa.MakeProgram(items(ssa.MakeBlock(0, noParams, items(ssa.MakeLiteral(left, 9), static), ssa.MakeJump(edge)), consumer))
			if !got.IsSome() || !reflect.DeepEqual(got.UnwrapOr(input), want) {
				t.Fatal("unexpected promotion")
			}
		})
	}
}

func items[T any](values ...T) lean.List[T] {
	var list lean.List[T]
	for i := len(values) - 1; i >= 0; i-- {
		list = lean.Cons(values[i], list)
	}
	return list
}
