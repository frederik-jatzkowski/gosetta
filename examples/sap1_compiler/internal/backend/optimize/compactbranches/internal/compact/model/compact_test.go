package compactmodel

import (
	"reflect"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
)

func TestRewriteProgram(t *testing.T) {
	entry := machine.Label{Block: 1}
	branch := machine.Label{Block: 2}
	hop := machine.Label{Block: 3}
	set := machine.Label{Block: 4}
	clear := machine.Label{Block: 5}
	empty := lean.List[machine.Instruction]{}
	out := items(machine.MakeOutput())
	data := items(machine.MakeData(machine.MakeZeroSlot(), 0))
	first := machine.MakeFragment(items(
		machine.MakeBlock(entry, empty, machine.MakeJump(branch)),
	), data)
	second := machine.MakeFragment(items(
		machine.MakeBlock(hop, empty, machine.MakeJump(set)),
		machine.MakeBlock(branch, empty, machine.MakeBranch(machine.Zero, hop, clear)),
		machine.MakeBlock(set, out, machine.MakeHalt()),
		machine.MakeBlock(clear, empty, machine.MakeJump(hop)),
	), lean.List[machine.Data]{})
	before := machine.MakeProgram(items(first, second))
	wantFirst := machine.MakeFragment(items(machine.MakeBlock(entry, empty, machine.MakeFallthrough(branch))), data)
	wantSecond := machine.MakeFragment(items(
		machine.MakeBlock(branch, empty, machine.MakeBranch(machine.Zero, set, set)),
		machine.MakeBlock(set, out, machine.MakeHalt()),
	), lean.List[machine.Data]{})
	want := machine.MakeProgram(items(wantFirst, wantSecond))
	got := RewriteProgram(before)
	if !got.IsSome() || !reflect.DeepEqual(got.UnwrapOr(before), want) {
		t.Fatal("expected forwarding on both branch arms and fallthrough from the preserved entry across fragments")
	}
	if RewriteProgram(want).IsSome() {
		t.Fatal("compaction changed an already laid out program")
	}
}

func TestRewriteProgramPreservesUnresolvedChains(t *testing.T) {
	entry := machine.Label{Block: 1}
	a := machine.Label{Block: 2}
	b := machine.Label{Block: 3}
	empty := lean.List[machine.Instruction]{}
	for _, tt := range []struct {
		name   string
		blocks []machine.Block
	}{
		{"cycle", []machine.Block{
			machine.MakeBlock(entry, empty, machine.MakeJump(b)),
			machine.MakeBlock(a, empty, machine.MakeJump(a)),
			machine.MakeBlock(b, empty, machine.MakeJump(a)),
		}},
		{"cycle through entry", []machine.Block{
			machine.MakeBlock(entry, empty, machine.MakeJump(b)),
			machine.MakeBlock(a, empty, machine.MakeHalt()),
			machine.MakeBlock(b, empty, machine.MakeJump(entry)),
		}},
		{"unresolved target", []machine.Block{machine.MakeBlock(entry, empty, machine.MakeJump(a))}},
		{"duplicate label", []machine.Block{
			machine.MakeBlock(entry, empty, machine.MakeJump(entry)),
			machine.MakeBlock(entry, empty, machine.MakeHalt()),
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			program := machine.MakeProgram(items(machine.MakeFragment(items(tt.blocks...), lean.List[machine.Data]{})))
			if RewriteProgram(program).IsSome() {
				t.Fatal("unexpected rewrite")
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
