package compiler

import (
	"os"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/constantbranchfolding"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/copypropagation"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestConstantBranchFolding(t *testing.T) {
	condition := ssa.Register{Site: 1, Type: typedir.Bool}
	copiedCondition := ssa.Register{Site: 4, Type: typedir.Bool}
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
		target  uint64
	}{
		{"false", 0, 1, true, 16},
		{"true", 1, 2, true, 8},
		{"noncanonical", 2, 2, false, 0},
		{"disabled", 1, 0, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := ssaList(ssa.MakeLiteral(condition, tc.value), ssa.MakeLiteral(arg, 7))
			branchCondition := condition
			if tc.name == "false" {
				code = ssaList(ssa.MakeLiteral(condition, tc.value), ssa.MakeCopy(copiedCondition, condition), ssa.MakeLiteral(arg, 7))
				branchCondition = copiedCondition
			}
			entry := ssa.MakeBlock(0, noParams, code, ssa.MakeBranch(branchCondition, yes, no))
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

func TestUnreachableBlocks(t *testing.T) {
	condition := ssa.Register{Site: 1, Type: typedir.Bool}
	arg := ssa.Register{Site: 2}
	param := ssa.Register{Site: 3}
	noParams := ssaList[ssa.Parameter]()
	noCode := ssaList[ssa.Instruction]()
	const liveID, deadID = 1<<32 + 200, 1<<32 + 900
	live := ssa.MakeEdge(liveID, ssaList(ssa.MakeParameter(arg)))
	dead := ssa.MakeEdge(deadID, noParams)
	for _, tc := range []struct {
		name     string
		end      ssa.End
		settings build.Settings
		want     []uint64
	}{
		{"cleanup only", ssa.MakeJump(live), build.Settings{OptimizationLevel: 1, DisableConstantBranchFolding: true}, []uint64{0, liveID, 8}},
		{"folding only", ssa.MakeBranch(condition, live, dead), build.Settings{OptimizationLevel: 1, DisableUnreachableBlockElimination: true}, []uint64{0, liveID, deadID, 8, 42}},
		{"both in one round", ssa.MakeBranch(condition, live, dead), build.Settings{OptimizationLevel: 1}, []uint64{0, liveID, 8}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := ssa.MakeProgram(ssaList(
				ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(condition, 1), ssa.MakeLiteral(arg, 7)), tc.end),
				ssa.MakeBlock(liveID, ssaList(ssa.MakeParameter(param)), ssaList(ssa.MakeOutput(param)), ssa.MakeJump(ssa.MakeEdge(8, noParams))),
				ssa.MakeBlock(deadID, noParams, noCode, ssa.MakeJump(ssa.MakeEdge(42, noParams))),
				ssa.MakeBlock(8, noParams, noCode, ssa.MakeJump(live)),
				ssa.MakeBlock(42, noParams, noCode, ssa.MakeJump(dead)),
			))
			result := optimize.RunTracked(tc.settings, program)
			if !result.IsOk() {
				t.Fatal(messages(result.Error().UnwrapOr(build.Diagnostics{})))
			}
			step := result.Value().UnwrapOr(transform.Step[ssa.Program]{})
			if !step.Changed {
				t.Fatal("expected a rewrite")
			}
			var ids []uint64
			lean.FoldList(step.Value.Blocks, false, func(block ssa.Block, _ bool) bool {
				ids = append(ids, block.ID)
				if block.ID == 0 || block.ID == 8 {
					jump, ok := block.End.Case().(ssa.Jump)
					args := lean.FoldList(jump.Edge.Arguments, nil, func(p ssa.Parameter, args []ssa.Register) []ssa.Register {
						return append(args, p.Register)
					})
					if !ok || jump.Edge.Target != live.Target || !slices.Equal(args, []ssa.Register{arg}) {
						t.Errorf("block %d did not preserve the live edge", block.ID)
					}
				}
				return true
			})
			if !slices.Equal(ids, tc.want) {
				t.Fatalf("block order = %v, want %v", ids, tc.want)
			}
			if tc.settings.ShouldEliminateUnreachableBlocks() {
				if checked := analysis.Validate(tc.settings, step.Value); !checked.IsOk() {
					t.Fatal(messages(checked.Error().UnwrapOr(build.Diagnostics{})))
				}
			}
			repeated := optimize.RunTracked(tc.settings, step.Value)
			if !repeated.IsOk() || repeated.Value().UnwrapOr(transform.Step[ssa.Program]{}).Changed {
				t.Fatal("expected convergence after the first round")
			}
		})
	}
}

func TestCopyPropagationAcrossBlocks(t *testing.T) {
	original := ssa.Register{Site: 1, Type: typedir.Bool}
	first := ssa.Register{Site: 2, Type: typedir.Bool}
	second := ssa.Register{Site: 3, Type: typedir.Bool}
	value := ssa.Register{Site: 4, Type: typedir.U8}
	copiedValue := ssa.Register{Site: 5, Type: typedir.U8}
	param := ssa.Register{Site: 6, Type: typedir.U8}
	noParams := ssaList[ssa.Parameter]()
	program := ssa.MakeProgram(ssaList(
		ssa.MakeBlock(0, noParams, ssaList(ssa.MakeLiteral(original, 1), ssa.MakeCopy(first, original),
			ssa.MakeLiteral(value, 7), ssa.MakeCopy(copiedValue, value)), ssa.MakeJump(ssa.MakeEdge(8, noParams))),
		ssa.MakeBlock(16, ssaList(ssa.MakeParameter(param)), ssaList(ssa.MakeOutput(param)), ssa.MakeHalt()),
		ssa.MakeBlock(8, noParams, ssaList(ssa.MakeCopy(second, first), ssa.MakeOutput(copiedValue)),
			ssa.MakeBranch(second, ssa.MakeEdge(16, ssaList(ssa.MakeParameter(copiedValue))),
				ssa.MakeEdge(16, ssaList(ssa.MakeParameter(value))))),
	))
	settings := build.Settings{OptimizationLevel: 1}
	if checked := analysis.Validate(settings, program); !checked.IsOk() {
		t.Fatal(messages(checked.Error().UnwrapOr(build.Diagnostics{})))
	}
	result := copypropagation.RunTracked(settings, program)
	step := result.Value().UnwrapOr(transform.Step[ssa.Program]{})
	if !result.IsOk() || !step.Changed {
		t.Fatal("expected copy propagation to change the program")
	}
	if checked := analysis.Validate(settings, step.Value); !checked.IsOk() {
		t.Fatal(messages(checked.Error().UnwrapOr(build.Diagnostics{})))
	}
	blocks := lean.FoldList(step.Value.Blocks, nil, func(block ssa.Block, blocks []ssa.Block) []ssa.Block {
		return append(blocks, block)
	})
	if len(blocks) != 3 || blocks[0].ID != 0 || blocks[1].ID != 16 || blocks[2].ID != 8 {
		t.Fatal("expected the original block order")
	}
	branch, ok := blocks[2].End.Case().(ssa.Branch)
	if !ok || !branch.Condition.Equals(original) || branch.Yes.Target != 16 || branch.No.Target != 16 {
		t.Fatal("expected the original branch with its condition resolved")
	}
	arg := lean.FoldList(branch.Yes.Arguments, ssa.Register{}, func(arg ssa.Parameter, _ ssa.Register) ssa.Register {
		return arg.Register
	})
	instruction := lean.FoldList(blocks[2].Code, ssa.Instruction{}, func(inst ssa.Instruction, _ ssa.Instruction) ssa.Instruction {
		return inst
	})
	output, ok := instruction.Case().(ssa.Output)
	if !ok || !arg.Equals(value) || !output.Value.Equals(value) {
		t.Fatal("expected the original value in the output and edge argument")
	}
	for _, block := range blocks {
		hasCopy := lean.FoldList(block.Code, false, func(inst ssa.Instruction, found bool) bool {
			_, isCopy := inst.Case().(ssa.Copy)
			return found || isCopy
		})
		if hasCopy {
			t.Fatalf("block %d still has a copy", block.ID)
		}
	}
	repeated := copypropagation.RunTracked(settings, step.Value)
	if !repeated.IsOk() || repeated.Value().UnwrapOr(transform.Step[ssa.Program]{}).Changed {
		t.Fatal("expected convergence in one round")
	}
	settings.DisableCopyPropagation = true
	disabled := copypropagation.RunTracked(settings, program)
	if !disabled.IsOk() || disabled.Value().UnwrapOr(transform.Step[ssa.Program]{}).Changed {
		t.Fatal("expected the pass to respect its settings toggle")
	}
}

func TestReferenceOptimizationOutput(t *testing.T) {
	source, err := os.ReadFile("../../testdata/reference.sap")
	if err != nil {
		t.Fatal(err)
	}
	baseline := readListing(t, compileListing(t, string(source)))
	foldingOnly := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableUnreachableBlockElimination: true, DisableCopyPropagation: true,
		DisableEdgeTransferOptimization: true, DisableCompareBranchFusion: true, DisableSlotAllocation: true,
	}, source))
	withoutCopiesPass := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableCopyPropagation: true, DisableEdgeTransferOptimization: true, DisableCompareBranchFusion: true,
		DisableSlotAllocation: true,
	}, source))
	withoutEdgeTransfersPass := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableEdgeTransferOptimization: true, DisableCompareBranchFusion: true, DisableSlotAllocation: true,
	}, source))
	withoutFusion := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableCompareBranchFusion: true, DisableSlotAllocation: true,
	}, source))
	withoutAllocation := readListing(t, compileListingWithSettings(t, build.Settings{
		OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableSlotAllocation: true,
	}, source))
	allocated := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}, source))
	accumulatorOptimized := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}, source))
	if len(allocated.code) != 45 || len(allocated.data) != 3 || len(accumulatorOptimized.code) != 33 || len(accumulatorOptimized.data) != 3 {
		t.Fatalf("accumulator optimization changed reference size from %d+%d to %d+%d, want 45+3 to 33+3",
			len(allocated.code), len(allocated.data), len(accumulatorOptimized.code), len(accumulatorOptimized.data))
	}
	deadWritesEliminated := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}, source))
	if len(deadWritesEliminated.code) != 27 || len(deadWritesEliminated.data) != 3 {
		t.Fatalf("dead accumulator elimination produced %d instructions and %d data bytes, want 27 and 3",
			len(deadWritesEliminated.code), len(deadWritesEliminated.data))
	}
	compacted := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}, source))
	if len(compacted.code) != 21 || len(compacted.data) != 3 {
		t.Fatalf("branch compaction produced %d instructions and %d data bytes, want 21 and 3",
			len(compacted.code), len(compacted.data))
	}
	deadStoresEliminated := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}, source))
	if len(deadStoresEliminated.code) != 18 || len(deadStoresEliminated.data) != 3 {
		t.Fatalf("dead store elimination produced %d instructions and %d data bytes, want 18 and 3",
			len(deadStoresEliminated.code), len(deadStoresEliminated.data))
	}
	redundantStoresEliminated := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true, DisableStaticInitializerPromotion: true}, source))
	if len(redundantStoresEliminated.code) != 14 || len(redundantStoresEliminated.data) != 3 {
		t.Fatalf("redundant store elimination produced %d instructions and %d data bytes, want 14 and 3",
			len(redundantStoresEliminated.code), len(redundantStoresEliminated.data))
	}
	promoted := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 1, DisableStaticOperands: true}, source))
	if len(promoted.code) != 12 || len(promoted.data) != 3 || promoted.data["D1"] != 1 {
		t.Fatalf("static initialization produced %d instructions, %d data bytes, and D1=%d, want 12, 3, and 1",
			len(promoted.code), len(promoted.data), promoted.data["D1"])
	}
	// The listing packs code first and data immediately after it.
	for label, target := range promoted.labels {
		if target < 0 || target >= len(promoted.code) || target > 0xF {
			t.Fatalf("invalid packed jump target %s at %d", label, target)
		}
	}
	for offset := 0; offset < len(promoted.data); offset++ {
		address := len(promoted.code) + offset
		if address < len(promoted.code) || address > 0xF {
			t.Fatalf("invalid packed data address %d", address)
		}
	}
	allPasses := readListing(t, compileListingWithSettings(t, build.Settings{OptimizationLevel: 2}, source))
	if len(allPasses.code)+len(allPasses.data) > 16 {
		t.Fatalf("fully optimized reference exceeds 16 bytes")
	}
	want, _, _ := baseline.execute(40000)
	for _, program := range []testMachine{foldingOnly, withoutCopiesPass, withoutEdgeTransfersPass, withoutFusion, withoutAllocation, allocated, accumulatorOptimized, deadWritesEliminated, compacted, deadStoresEliminated, redundantStoresEliminated, promoted, allPasses} {
		got, halted, _ := program.execute(40000)
		if halted || len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
			t.Fatalf("reference output differs from baseline (outputs %d, halted %v)", len(got), halted)
		}
	}
	t.Logf("comparison fusion reduced the reference from %d instructions and %d data bytes to %d instructions and %d data bytes",
		len(withoutFusion.code), len(withoutFusion.data), len(withoutAllocation.code), len(withoutAllocation.data))
	t.Logf("slot allocation reduced the reference to %d instructions and %d data bytes", len(allocated.code), len(allocated.data))
	if len(withoutCopiesPass.code) >= len(foldingOnly.code) {
		t.Fatal("expected unreachable-block removal to reduce instruction count")
	}
	if len(withoutEdgeTransfersPass.code) >= len(withoutCopiesPass.code) || len(withoutEdgeTransfersPass.data) >= len(withoutCopiesPass.data) {
		t.Fatal("expected copy propagation to reduce code and data")
	}
	if len(withoutFusion.code) != 55 || len(withoutFusion.data) != 13 {
		t.Fatalf("edge transfer optimization produced %d instructions and %d data bytes, want 55 and 13",
			len(withoutFusion.code), len(withoutFusion.data))
	}
	if len(withoutAllocation.code) != 45 || len(withoutAllocation.data) != 12 {
		t.Fatalf("comparison fusion produced %d instructions and %d data bytes, want 45 and 12",
			len(withoutAllocation.code), len(withoutAllocation.data))
	}
	if len(allocated.code) != len(withoutAllocation.code) || len(allocated.data) >= len(withoutAllocation.data) {
		t.Fatalf("slot allocation produced %d instructions and %d data bytes",
			len(allocated.code), len(allocated.data))
	}
}
