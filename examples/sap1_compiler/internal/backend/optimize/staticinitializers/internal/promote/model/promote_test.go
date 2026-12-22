package promotemodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func TestRewriteProgram(t *testing.T) {
	entry := machine.Label{Block: 1}
	next := machine.Label{Block: 2}
	slot := machine.MakeZeroSlot()
	store := machine.MakeMemory(machine.Store, slot)
	load := machine.MakeMemory(machine.Load, slot)
	one := machine.MakeImmediate(1)
	two := machine.MakeImmediate(2)
	out := machine.MakeOutput()
	halt := machine.MakeHalt()
	noBlocks := lean.List[machine.Block]{}
	noData := lean.List[machine.Data]{}
	for _, tt := range []struct {
		name    string
		blocks  lean.List[machine.Block]
		want    lean.List[machine.Block]
		initial int64
		changed bool
	}{
		{
			"last write wins and output still uses accumulator",
			items(machine.MakeBlock(entry, items(one, store, two, store, out), halt)),
			items(machine.MakeBlock(entry, items(one, two, out), halt)),
			2, true,
		},
		{
			"read ends prefix",
			items(machine.MakeBlock(entry, items(one, store, load, two, store), halt)),
			items(machine.MakeBlock(entry, items(one, load, two, store), halt)),
			1, true,
		},
		{
			"entry has a back edge",
			items(machine.MakeBlock(entry, items(one, store), machine.MakeJump(next)),
				machine.MakeBlock(next, items(out), machine.MakeJump(entry))),
			noBlocks, 0, false,
		},
		{
			"unknown accumulator",
			items(machine.MakeBlock(entry, items(store, one, store), halt)),
			noBlocks, 0, false,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			program := machine.MakeProgram(items(
				machine.MakeFragment(noBlocks, items(machine.MakeData(slot, 0))),
				machine.MakeFragment(tt.blocks, noData),
			))
			got := RewriteProgram(program)
			if !tt.changed {
				if got.IsSome() {
					t.Fatal("unexpected rewrite")
				}
				return
			}
			want := machine.MakeProgram(items(
				machine.MakeFragment(noBlocks, items(machine.MakeData(slot, tt.initial))),
				machine.MakeFragment(tt.want, noData),
			))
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
