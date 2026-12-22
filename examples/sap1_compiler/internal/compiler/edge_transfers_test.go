package compiler

import (
	"bytes"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/assembly"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/edgetransfers"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

func TestEdgeTransferOptimization(t *testing.T) {
	first := ssa.Register{Site: 1}
	second := ssa.Register{Site: 2}
	a := machine.MakeRegisterSlot(first)
	b := machine.MakeRegisterSlot(second)
	c := machine.MakeRegisterSlot(ssa.Register{Site: 3})
	d := machine.MakeRegisterSlot(ssa.Register{Site: 4})
	scratchA := machine.MakeScratchSlot(first, 0, 0)
	scratchB := machine.MakeScratchSlot(second, 0, 0)
	entry, target := machine.Label{}, machine.Label{Block: 1}
	load, store := machine.Load, machine.Store
	prefix := machine.MakeImmediate(7)
	for _, tt := range []struct {
		name        string
		sourceA     machine.Slot
		sourceB     machine.Slot
		extraRead   bool
		disabled    bool
		wantChanged bool
	}{
		{name: "disjoint", sourceA: c, sourceB: d, wantChanged: true},
		{name: "swap", sourceA: b, sourceB: a},
		{name: "scratch read elsewhere", sourceA: c, sourceB: d, extraRead: true},
		{name: "disabled", sourceA: c, sourceB: d, disabled: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			originalCode := ssaList(prefix,
				machine.MakeMemory(load, tt.sourceA), machine.MakeMemory(store, scratchA),
				machine.MakeMemory(load, tt.sourceB), machine.MakeMemory(store, scratchB),
				machine.MakeMemory(load, scratchA), machine.MakeMemory(store, a),
				machine.MakeMemory(load, scratchB), machine.MakeMemory(store, b))
			targetCode := ssaList[machine.Instruction]()
			if tt.extraRead {
				targetCode = ssaList(machine.MakeMemory(load, scratchA))
			}
			targetBlock := machine.MakeBlock(target, targetCode, machine.MakeHalt())
			registerData := ssaList(machine.MakeData(a, 0), machine.MakeData(b, 0),
				machine.MakeData(c, 3), machine.MakeData(d, 4))
			data := machine.MakeFragment(ssaList[machine.Block](), registerData)
			scratch := machine.MakeFragment(ssaList[machine.Block](),
				ssaList(machine.MakeData(scratchA, 0), machine.MakeData(scratchB, 0)))
			code := machine.MakeFragment(ssaList(machine.MakeBlock(entry, originalCode, machine.MakeJump(target)),
				targetBlock), ssaList[machine.Data]())
			program := machine.MakeProgram(ssaList(data, scratch, code))
			settings := build.Settings{OptimizationLevel: 1, DisableAccumulatorOptimization: true, DisableDeadAccumulatorElimination: true, DisableBranchCompaction: true, DisableDeadStoreElimination: true, DisableRedundantStoreElimination: true, DisableStaticInitializerPromotion: true, DisableEdgeTransferOptimization: tt.disabled}
			result := edgetransfers.RunTracked(settings, program)
			step := result.Value().UnwrapOr(transform.Step[machine.Program]{})
			if !result.IsOk() || step.Changed != tt.wantChanged {
				t.Fatalf("changed = %v, want %v", step.Changed, tt.wantChanged)
			}
			want := program
			if tt.wantChanged {
				direct := ssaList(prefix, machine.MakeMemory(load, c), machine.MakeMemory(store, a),
					machine.MakeMemory(load, d), machine.MakeMemory(store, b))
				code = machine.MakeFragment(ssaList(machine.MakeBlock(entry, direct, machine.MakeJump(target)),
					targetBlock), ssaList[machine.Data]())
				want = machine.MakeProgram(ssaList(data, code))
			}
			var gotListing, wantListing bytes.Buffer
			if err := assembly.Write(&gotListing, step.Value); err != nil {
				t.Fatal(err)
			}
			if err := assembly.Write(&wantListing, want); err != nil {
				t.Fatal(err)
			}
			if gotListing.String() != wantListing.String() {
				t.Fatalf("listing mismatch\ngot:\n%s\nwant:\n%s", gotListing.String(), wantListing.String())
			}
		})
	}
}
