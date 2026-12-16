//go:build gosetta

package second

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

func Spec() *gosetta.IRSpec {
	program, entry := gosetta.IRSort("Program"), gosetta.IRSort("Entry")
	return gosetta.NewIRSpec().Root(program).
		Record(program).ListField("Entries", entry).EndRecord().
		Record(entry).Field[string]("Name").Field[uint32]("Slot").EndRecord()
}
