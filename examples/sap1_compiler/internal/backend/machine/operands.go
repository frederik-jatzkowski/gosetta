package machine

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"
)

type Label struct {
	Block    uint64
	Sequence uint
	Role     uint
}

//golean:export
func (l Label) Equals(other Label) bool {
	return l.Block == other.Block && l.Sequence == other.Sequence && l.Role == other.Role
}

type Slot struct {
	Register ssa.Register
	Block    uint64
	Edge     uint
	Kind     uint
}

//golean:export
func (s Slot) Equals(other Slot) bool {
	return s.Kind == other.Kind && s.Block == other.Block && s.Edge == other.Edge && s.Register.Equals(other.Register)
}

//golean:export
func (s Slot) IsScratch() bool {
	return s.Kind == 2
}

//golean:export
func (s Slot) IsRegister() bool {
	return s.Kind == 0
}

//golean:export
func MakeRegisterSlot(reg ssa.Register) Slot {
	return Slot{Register: reg, Block: 0, Edge: 0, Kind: 0}
}

//golean:export
func MakeLiteralSlot(reg ssa.Register) Slot {
	return Slot{Register: reg, Block: 0, Edge: 0, Kind: 1}
}

//golean:export
func MakeScratchSlot(reg ssa.Register, block uint64, edge uint) Slot {
	return Slot{Register: reg, Block: block, Edge: edge, Kind: 2}
}

//golean:export
func MakeZeroSlot() Slot {
	return Slot{Register: ssa.Register{Site: 0, Role: 0, Binding: 0, Type: typedir.U8}, Block: 0, Edge: 0, Kind: 3}
}

type MemoryOp uint8

const (
	Load MemoryOp = iota
	Store
	Add
	Sub
)

type Flag uint8

const (
	Zero Flag = iota
	Carry
)
