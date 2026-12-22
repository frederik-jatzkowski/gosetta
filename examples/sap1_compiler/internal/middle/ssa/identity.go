package ssa

import "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/semantics/typedir"

// Register identifies one typed SSA definition. Role distinguishes results
// and block parameters derived from the same source occurrence.
type Register struct {
	Site    uint64
	Role    uint64
	Binding uint32
	Type    typedir.Type
}

// Equals reports whether both registers identify the same typed definition.
//
//golean:export
func (r Register) Equals(other Register) bool {
	return r.Site == other.Site &&
		r.Role == other.Role &&
		r.Binding == other.Binding &&
		r.Type == other.Type
}

type Operator uint8

//golean:export
func (op Operator) IsComparison() bool {
	return op == Equal || op == NotEqual || op == Less
}

const (
	Add Operator = iota
	Sub
	Equal
	NotEqual
	Less
)
