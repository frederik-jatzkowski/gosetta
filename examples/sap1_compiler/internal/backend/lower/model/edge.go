package lowermodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
)

func lowerEnd(ctx Context, e Emitter, end ssa.End) Emitter {
	id := e.Label.Block
	switch node := end.Case().(type) {
	case ssa.Halt:
		return e.finish(machine.MakeHalt())
	case ssa.Jump:
		return finishEdge(ctx, e, node.Edge, 0)
	case ssa.Branch:
		yes := machine.Label{Block: id, Sequence: 0, Role: 1}
		no := machine.Label{Block: id, Sequence: 0, Role: 2}
		check := e.memory(machine.Load, registerSlot(node.Condition)).memory(machine.Sub, zeroSlot())
		branched := check.finish(machine.MakeBranch(machine.Zero, no, yes))
		thenEdge := finishEdge(ctx, branched.withLabel(yes), node.Yes, 1)
		return finishEdge(ctx, thenEdge.withLabel(no), node.No, 2)
	}
	return e.finish(machine.MakeHalt())
}

type Transfer struct {
	Source      machine.Slot
	Destination machine.Slot
	Scratch     machine.Slot
}

type Transfers struct {
	Index    uint
	Target   lean.Array[ssa.Parameter]
	Block    uint64
	Arm      uint
	Reversed lean.List[Transfer]
}

func pairTransfer(arg ssa.Parameter, state Transfers) Transfers {
	param := state.Target.Get(state.Index).UnwrapOr(arg)
	dest := registerSlot(param.Register)
	scratch := machine.MakeScratchSlot(param.Register, state.Block, state.Arm)
	item := Transfer{Source: registerSlot(arg.Register), Destination: dest, Scratch: scratch}
	return Transfers{Index: state.Index + 1, Target: state.Target, Block: state.Block, Arm: state.Arm,
		Reversed: lean.Cons(item, state.Reversed)}
}

func saveSource(item Transfer, e Emitter) Emitter {
	return e.memory(machine.Load, item.Source).memory(machine.Store, item.Scratch).data(item.Scratch, 0)
}

func writeDestination(item Transfer, e Emitter) Emitter {
	return e.memory(machine.Load, item.Scratch).memory(machine.Store, item.Destination)
}

func finishEdge(ctx Context, e Emitter, edge ssa.Edge, arm uint) Emitter {
	params := ctx.Parameters.Find(edge.Target).UnwrapOr(lean.Array[ssa.Parameter]{})
	start := Transfers{Index: 0, Target: params, Block: e.Label.Block, Arm: arm, Reversed: lean.List[Transfer]{}}
	transfers := lean.FoldList(edge.Arguments, start, pairTransfer).Reversed
	saved := lean.FoldList(transfers, e, saveSource)
	written := lean.FoldList(transfers, saved, writeDestination)
	return written.finish(machine.MakeJump(entryLabel(edge.Target)))
}
