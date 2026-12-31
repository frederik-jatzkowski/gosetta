package slotsmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
)

// Pool maps each number to its slot.
type Pool struct {
	Slots lean.OrderedMap[uint64, uint64]
	Next  uint64
}

type Step struct {
	Attribute uint64
	State     Pool
}

//golean:export
func Empty(_ numberedmodel.Program) Pool {
	return Pool{Slots: lean.OrderedMap[uint64, uint64]{}, Next: 0}
}

//golean:export
func AssignSlot(pool Pool, node Number) lean.Result[Step, build.Diagnostics] {
	known := pool.Slots.Find(node.Value)
	if known.IsSome() {
		return lean.Ok[Step, build.Diagnostics](Step{Attribute: known.UnwrapOr(0), State: pool})
	}
	if pool.Next == 3 {
		return lean.Err[Step](lean.Cons(build.NewDiagnostic("slots", "slots.full", "too many numbers", node.Span), build.Diagnostics{}))
	}
	next := Pool{Slots: pool.Slots.Insert(node.Value, pool.Next), Next: pool.Next + 1}
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: pool.Next, State: next})
}

// CountSlots records how many slots the program uses up to the end of the function.
//
//golean:export
func CountSlots(pool Pool, _ FnDecl) lean.Result[Step, build.Diagnostics] {
	return lean.Ok[Step, build.Diagnostics](Step{Attribute: pool.Next, State: pool})
}
