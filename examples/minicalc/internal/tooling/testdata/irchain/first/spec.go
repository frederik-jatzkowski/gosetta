//go:build gosetta

package first

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

func Spec() *gosetta.IRSpec {
	program, entry := gosetta.IRSort("Program"), gosetta.IRSort("Entry")
	return gosetta.NewIRSpec().Root(program).
		Record(program).ListField("Entries", entry).EndRecord().
		Enum(entry).
		Variant("Declare").Field[string]("Name").EndVariant().
		Variant("Reference").Field[string]("Name").EndVariant().
		EndEnum()
}
