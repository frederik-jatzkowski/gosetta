package compiler

import (
	"bytes"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/assembly"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/slotallocation"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestSlotAllocation(t *testing.T) {
	first, second := ssa.Register{Site: 1}, ssa.Register{Site: 2}
	a, b := machine.MakeRegisterSlot(first), machine.MakeRegisterSlot(second)
	scratchA := machine.MakeScratchSlot(first, 0, 0)
	scratchB := machine.MakeScratchSlot(second, 0, 0)
	zero := machine.MakeZeroSlot()
	literal := machine.MakeLiteralSlot(first)
	initialized := machine.MakeRegisterSlot(ssa.Register{Site: 3})
	entry, next, other := machine.Label{}, machine.Label{Block: 1}, machine.Label{Block: 2}
	imm, out := machine.MakeImmediate, machine.MakeOutput
	load := func(slot machine.Slot) machine.Instruction { return machine.MakeMemory(machine.Load, slot) }
	store := func(slot machine.Slot) machine.Instruction { return machine.MakeMemory(machine.Store, slot) }
	halt := machine.MakeHalt()
	block := func(label machine.Label, end machine.End, code ...machine.Instruction) machine.Block {
		return machine.MakeBlock(label, ssaList(code...), end)
	}
	data := []machine.Data{machine.MakeData(a, 0), machine.MakeData(b, 0)}
	for _, tt := range []struct {
		name   string
		blocks []machine.Block
		extra  []machine.Data
		want   int
	}{
		{name: "disjoint lifetimes", want: 1, blocks: []machine.Block{
			block(entry, halt, imm(7), store(a), load(a), out(), imm(9), store(b), load(b), out()),
		}},
		{name: "dead store against an initial read", want: 2, blocks: []machine.Block{
			block(entry, halt, imm(9), store(b), load(a), out()),
		}},
		{name: "initialized and literal slots stay distinct", want: 3,
			extra: []machine.Data{machine.MakeData(literal, 128), machine.MakeData(initialized, 42)}, blocks: []machine.Block{
				block(entry, halt, load(literal), out(), load(initialized), out(), imm(7), store(a), load(a), out()),
			}},
		{name: "loop live-in", want: 2, blocks: []machine.Block{
			block(entry, machine.MakeJump(next), imm(7), store(a)),
			block(next, machine.MakeJump(next), load(a), out(), imm(9), store(b)),
		}},
		{name: "live on different branch arms", want: 3, extra: []machine.Data{machine.MakeData(zero, 0)}, blocks: []machine.Block{
			block(entry, machine.MakeBranch(machine.Zero, next, other), imm(7), store(a), imm(9), store(b), imm(0),
				machine.MakeMemory(machine.Sub, zero)),
			block(next, halt, load(a), out()),
			block(other, halt, load(b), out()),
		}},
		{name: "scratch-backed swap", want: 4, extra: []machine.Data{machine.MakeData(scratchA, 0), machine.MakeData(scratchB, 0)},
			blocks: []machine.Block{
				block(entry, machine.MakeJump(next), imm(7), store(a), imm(9), store(b),
					load(a), store(scratchA), load(b), store(scratchB), load(scratchA), store(b), load(scratchB), store(a)),
				block(next, halt, load(a), out(), load(b), out()),
			}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			decls := append(slices.Clone(data), tt.extra...)
			program := machine.MakeProgram(ssaList(machine.MakeFragment(ssaList(tt.blocks...), ssaList(decls...))))
			listing := func(value machine.Program) string {
				t.Helper()
				var buf bytes.Buffer
				if err := assembly.Write(&buf, value); err != nil {
					t.Fatal(err)
				}
				return buf.String()
			}
			run := func(settings build.Settings) string {
				t.Helper()
				result := slotallocation.RunTracked(settings, program)
				if !result.IsOk() {
					t.Fatal(messages(result.Error().UnwrapOr(build.Diagnostics{})))
				}
				return listing(result.Value().UnwrapOr(transform.Step[machine.Program]{}).Value)
			}
			settings := build.Settings{OptimizationLevel: 1, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true}
			optimized := run(settings)
			if run(settings) != optimized {
				t.Fatal("allocation should be deterministic")
			}
			settings.DisableSlotAllocation = true
			if run(settings) != listing(program) {
				t.Fatal("disabling slot allocation should preserve the original listing")
			}
			baseline, allocated := readListing(t, listing(program)), readListing(t, optimized)
			if len(allocated.data) != tt.want || len(allocated.code) != len(baseline.code) {
				t.Fatalf("got %d data slots and %d instructions, want %d slots and %d instructions",
					len(allocated.data), len(allocated.code), tt.want, len(baseline.code))
			}
			want, wantHalt, _ := baseline.execute(200)
			got, gotHalt, _ := allocated.execute(200)
			if !slices.Equal(got, want) || gotHalt != wantHalt {
				t.Fatalf("output %v, halted %v, want %v, halted %v", got, gotHalt, want, wantHalt)
			}
		})
	}
}
