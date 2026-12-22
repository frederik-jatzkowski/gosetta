package eliminatemodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func TestRewriteBlock(t *testing.T) {
	a := machine.MakeZeroSlot()
	b := machine.Slot{Block: 4}
	load := machine.MakeMemory(machine.Load, a)
	store := machine.MakeMemory(machine.Store, a)
	other := machine.MakeMemory(machine.Load, b)
	add := machine.MakeMemory(machine.Add, b)
	sub := machine.MakeMemory(machine.Sub, b)
	immediate := machine.MakeImmediate(1)
	out := machine.MakeOutput()
	for _, tt := range []struct {
		name string
		code []machine.Instruction
		want []machine.Instruction
	}{
		{"redundant reload and write-back", []machine.Instruction{store, load, store}, []machine.Instruction{store}},
		{"output preserves accumulator", []machine.Instruction{load, out, load}, []machine.Instruction{load, out}},
		{"immediate invalidates", []machine.Instruction{load, immediate, load}, nil},
		{"addition invalidates", []machine.Instruction{load, add, store}, nil},
		{"subtraction invalidates", []machine.Instruction{load, sub, load}, nil},
		{"distinct slots", []machine.Instruction{load, other, store}, nil},
		{"unknown at entry", []machine.Instruction{load}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			label := machine.Label{Block: 1}
			end := machine.MakeJump(machine.Label{Block: 2})
			block := machine.MakeBlock(label, instructionList(tt.code), end)
			got := RewriteBlock(block)
			if tt.want == nil {
				if got.IsSome() {
					t.Fatal("rewrote a block with no redundant instructions")
				}
				return
			}
			want := machine.MakeBlock(label, instructionList(tt.want), end)
			if !got.IsSome() || !reflect.DeepEqual(got.UnwrapOr(block), want) {
				t.Fatal("rewrite did not preserve the expected instructions, label, and terminator")
			}
		})
	}
}

func instructionList(items []machine.Instruction) lean.List[machine.Instruction] {
	var list lean.List[machine.Instruction]
	for i := len(items) - 1; i >= 0; i-- {
		list = lean.Cons(items[i], list)
	}
	return list
}
