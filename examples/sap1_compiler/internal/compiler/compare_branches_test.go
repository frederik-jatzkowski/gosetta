package compiler

import (
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/comparebranches"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestCompareBranchesExecute(t *testing.T) {
	source := []byte(`func main() {
if (255 == 255) { print(1); } else { print(9); }
if (0 == 255) { print(9); } else { print(2); }
if (0 != 255) { print(3); } else { print(9); }
if (255 != 255) { print(9); } else { print(4); }
if (0 < 255) { print(5); } else { print(9); }
if (255 < 0) { print(9); } else { print(6); }
if (255 < 255) { print(9); } else { print(7); }
}
`)
	enabled := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableConstantExpressionFolding: true, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableSlotAllocation: true}, source))
	disabled := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableConstantExpressionFolding: true, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableCompareBranchFusion: true, DisableSlotAllocation: true,
	}, source))
	for _, program := range []testMachine{enabled, disabled} {
		got, halted, _ := program.execute(40000)
		if !halted || !slices.Equal(got, []byte{1, 2, 3, 4, 5, 6, 7}) {
			t.Fatalf("output %v, halted %v", got, halted)
		}
	}
	if len(disabled.code)-len(enabled.code) != 70 || len(disabled.data)-len(enabled.data) != 7 {
		t.Fatal("expected seven comparisons to fuse when enabled")
	}
}

func TestCompareBranchesPreservesOtherUses(t *testing.T) {
	left := ssa.Register{Site: 1, Type: typedir.U8}
	right := ssa.Register{Site: 2, Type: typedir.U8}
	condition := ssa.Register{Site: 3, Type: typedir.Bool}
	param := ssa.Register{Site: 4, Type: typedir.Bool}
	negated := ssa.Register{Site: 5, Type: typedir.Bool}
	byteParam := ssa.Register{Site: 6, Type: typedir.U8}
	noParams := ssaList[ssa.Parameter]()
	noCode := ssaList[ssa.Instruction]()
	for _, tc := range []struct {
		name        string
		args        []ssa.Parameter
		params      []ssa.Parameter
		code        []ssa.Instruction
		wantChanged bool
	}{
		{name: "branch only", wantChanged: true,
			args: []ssa.Parameter{ssa.MakeParameter(left)}, params: []ssa.Parameter{ssa.MakeParameter(byteParam)}},
		{name: "edge argument", args: []ssa.Parameter{ssa.MakeParameter(condition)}, params: []ssa.Parameter{ssa.MakeParameter(param)}},
		{name: "dominated instruction", code: []ssa.Instruction{ssa.MakeNot(negated, condition)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := ssa.MakeProgram(ssaList(
				ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(left, 0), ssa.MakeLiteral(right, 255),
					ssa.MakeBinary(condition, ssa.Less, left, right)),
					ssa.MakeBranch(condition, ssa.MakeEdge(1, ssaList(tc.args...)), ssa.MakeEdge(2, noParams))),
				ssa.MakeBlock(1, ssaList(tc.params...), ssaList(tc.code...), ssa.MakeHalt()),
				ssa.MakeBlock(2, noParams, noCode, ssa.MakeHalt()),
			))
			settings := build.Settings{OptimizationLevel: 1, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}
			result := comparebranches.RunTracked(settings, program)
			step := result.Value().UnwrapOr(transform.Step[ssa.Program]{})
			if !result.IsOk() || step.Changed != tc.wantChanged {
				t.Fatalf("changed = %v, want %v", step.Changed, tc.wantChanged)
			}
			if checked := analysis.Validate(settings, step.Value); !checked.IsOk() {
				t.Fatal(messages(checked.Error().UnwrapOr(build.Diagnostics{})))
			}
		})
	}
}
