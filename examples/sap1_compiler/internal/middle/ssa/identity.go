package ssa

import "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"

// Register identifies one typed SSA definition. Role distinguishes results
// and block parameters derived from the same source occurrence.
type Register struct {
	Site    uint
	Role    uint
	Binding uint32
	Type    typedir.Type
}

type Operator uint8

const (
	Add Operator = iota
	Sub
	Equal
	NotEqual
	Less
)
