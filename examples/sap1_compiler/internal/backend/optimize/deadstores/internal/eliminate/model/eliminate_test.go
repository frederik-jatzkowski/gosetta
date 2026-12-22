package eliminatemodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func TestRewriteProgram(t *testing.T) {
	entry := machine.Label{Block: 1}
	next := machine.Label{Block: 2}
	other := machine.Label{Block: 3}
	slot := machine.MakeZeroSlot()
	store := machine.MakeMemory(machine.Store, slot)
	load := machine.MakeMemory(machine.Load, slot)
	add := machine.MakeMemory(machine.Add, slot)
	sub := machine.MakeMemory(machine.Sub, slot)
	halt := machine.MakeHalt()
	jump := machine.MakeJump(next)
	branch := machine.MakeBranch(machine.Zero, next, other)
	data := items(machine.MakeData(slot, 0))
	var empty lean.List[machine.Instruction]
	for _, tt := range []struct {
		name   string
		blocks []machine.Block
		want   []machine.Block
	}{
		{
			"overwritten across blocks",
			[]machine.Block{machine.MakeBlock(entry, items(store), jump), machine.MakeBlock(next, items(store, load), halt)},
			[]machine.Block{machine.MakeBlock(entry, empty, jump), machine.MakeBlock(next, items(store, load), halt)},
		},
		{
			"one branch reads through arithmetic",
			[]machine.Block{machine.MakeBlock(entry, items(store), branch), machine.MakeBlock(next, items(add), halt), machine.MakeBlock(other, items(store), halt)},
			[]machine.Block{machine.MakeBlock(entry, items(store), branch), machine.MakeBlock(next, items(add), halt), machine.MakeBlock(other, empty, halt)},
		},
		{
			"back edge carries stored value",
			[]machine.Block{machine.MakeBlock(entry, items(sub), jump), machine.MakeBlock(next, items(store, store), machine.MakeJump(entry))},
			[]machine.Block{machine.MakeBlock(entry, items(sub), jump), machine.MakeBlock(next, items(store), machine.MakeJump(entry))},
		},
		{
			"missing successor",
			[]machine.Block{machine.MakeBlock(entry, items(store), jump)},
			nil,
		},
		{
			"undeclared slot",
			[]machine.Block{machine.MakeBlock(entry, items(machine.MakeMemory(machine.Store, machine.Slot{Block: 42})), halt)},
			nil,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			program := machine.MakeProgram(items(machine.MakeFragment(items(tt.blocks...), data)))
			got := RewriteProgram(program)
			if tt.want == nil {
				if got.IsSome() {
					t.Fatal("unexpected rewrite")
				}
				return
			}
			want := machine.MakeProgram(items(machine.MakeFragment(items(tt.want...), data)))
			if !got.IsSome() || !reflect.DeepEqual(got.UnwrapOr(program), want) {
				t.Fatal("unexpected rewritten program")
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
