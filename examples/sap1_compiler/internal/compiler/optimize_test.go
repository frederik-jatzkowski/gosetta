package compiler

import (
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestConstantBranchFolding(t *testing.T) {
	condition := ssa.Register{Site: 1, Type: typedir.Bool}
	arg := ssa.Register{Site: 2}
	param := ssa.Register{Site: 3}
	noParams := ssaList[ssa.Parameter]()
	yes := ssa.MakeEdge(8, ssaList(ssa.MakeParameter(arg)))
	no := ssa.MakeEdge(16, noParams)
	for _, tc := range []struct {
		name    string
		value   int64
		limit   uint
		changed bool
		target  uint
	}{
		{"false", 0, 1, true, 16},
		{"true", 1, 2, true, 8},
		{"noncanonical", 2, 2, false, 0},
		{"disabled", 1, 0, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(condition, tc.value), ssa.MakeLiteral(arg, 7)),
				ssa.MakeBranch(condition, yes, no))
			program := ssa.MakeProgram(ssaList(entry,
				ssa.MakeBlock(8, ssaList(ssa.MakeParameter(param)), ssaList(ssa.MakeOutput(param)), ssa.MakeJump(no)),
				ssa.MakeBlock(16, noParams, ssaList[ssa.Instruction](), ssa.MakeJump(yes))))
			settings := build.Settings{OptimizationLevel: tc.limit}
			result := optimize.RunTracked(settings, program)
			if !result.IsOk() {
				t.Fatal(messages(result.Error().UnwrapOr(build.Diagnostics{})))
			}
			step := result.Value().UnwrapOr(transform.Step[ssa.Program]{})
			if step.Changed != tc.changed {
				t.Fatalf("changed = %v, want %v", step.Changed, tc.changed)
			}
			block := lean.FoldListUntil(step.Value.Blocks, ssa.Block{}, func(block, _ ssa.Block) lean.FoldControl[ssa.Block] {
				return lean.FoldControl[ssa.Block]{State: block, Stop: true}
			}).State
			if !tc.changed {
				if _, ok := block.End.Case().(ssa.Branch); !ok {
					t.Fatal("expected original branch")
				}
				return
			}
			jump, ok := block.End.Case().(ssa.Jump)
			if !ok || jump.Edge.Target != tc.target {
				t.Fatalf("expected jump to %d, got %v", tc.target, block.End.Case())
			}
			if tc.target == yes.Target {
				arguments := lean.FoldList(jump.Edge.Arguments, nil, func(p ssa.Parameter, args []ssa.Register) []ssa.Register {
					return append(args, p.Register)
				})
				if len(arguments) != 1 || arguments[0] != arg {
					t.Fatalf("unexpected edge arguments %v", arguments)
				}
			}
			if checked := analysis.Validate(settings, step.Value); !checked.IsOk() {
				t.Fatal(messages(checked.Error().UnwrapOr(build.Diagnostics{})))
			}
			repeated := optimize.RunTracked(settings, step.Value)
			if !repeated.IsOk() || repeated.Value().UnwrapOr(transform.Step[ssa.Program]{}).Changed {
				t.Fatal("expected convergence after branch folding")
			}
		})
	}
}

func TestConstantBranchFoldingOptional(t *testing.T) {
	condition := ssa.Register{Site: 1, Type: typedir.Bool}
	noParams := ssaList[ssa.Parameter]()
	edge := ssa.MakeEdge(8, noParams)
	for _, tc := range []struct {
		name  string
		level uint
		code  ssa.Block
	}{
		{"disabled", 0, ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(condition, 1)), ssa.MakeBranch(condition, edge, edge))},
		{"nonlocal", 1, ssa.MakeBlock(0, ssaList(ssa.MakeParameter(condition)), ssaList[ssa.Instruction](), ssa.MakeBranch(condition, edge, edge))},
		{"halt", 1, ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(condition, 1)), ssa.MakeHalt())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := constantbranchfolding.RunTracked(build.Settings{OptimizationLevel: tc.level}, ssa.MakeProgram(ssaList(tc.code)))
			if !result.IsOk() || result.Value().UnwrapOr(transform.Step[ssa.Program]{}).Changed {
				t.Fatal("expected the optional pass to leave this block unchanged")
			}
		})
	}
}
