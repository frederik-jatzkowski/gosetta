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
	load := machine.MakeMemory(machine.Load, slot)
	add := machine.MakeMemory(machine.Add, slot)
	immediate := machine.MakeImmediate(1)
	out := machine.MakeOutput()
	halt := machine.MakeHalt()
	jump := machine.MakeJump(next)
	branch := machine.MakeBranch(machine.Zero, next, other)
	data := lean.Cons(machine.MakeData(slot, 0), lean.List[machine.Data]{})
	var empty lean.List[machine.Instruction]
	for _, tt := range []struct {
		name   string
		blocks []machine.Block
		want   []machine.Block
	}{
		{
			"successor overwrites accumulator",
			[]machine.Block{machine.MakeBlock(entry, items(load), jump), machine.MakeBlock(next, items(immediate, out), halt)},
			[]machine.Block{machine.MakeBlock(entry, empty, jump), machine.MakeBlock(next, items(immediate, out), halt)},
		},
		{
			"one successor reads accumulator",
			[]machine.Block{machine.MakeBlock(entry, items(immediate), branch), machine.MakeBlock(next, items(out), halt), machine.MakeBlock(other, empty, halt)},
			nil,
		},
		{
			"back edge carries accumulator",
			[]machine.Block{machine.MakeBlock(entry, empty, jump), machine.MakeBlock(next, items(out, load, immediate), machine.MakeJump(entry))},
			[]machine.Block{machine.MakeBlock(entry, empty, jump), machine.MakeBlock(next, items(out, immediate), machine.MakeJump(entry))},
		},
		{
			"arithmetic flags survive",
			[]machine.Block{machine.MakeBlock(entry, items(immediate, add, load), branch), machine.MakeBlock(next, empty, halt), machine.MakeBlock(other, empty, halt)},
			[]machine.Block{machine.MakeBlock(entry, items(immediate, add), branch), machine.MakeBlock(next, empty, halt), machine.MakeBlock(other, empty, halt)},
		},
		{
			"missing successor leaves input alone",
			[]machine.Block{machine.MakeBlock(entry, items(load), jump)},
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
