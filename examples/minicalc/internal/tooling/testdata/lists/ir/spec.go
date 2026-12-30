//go:build gosetta

// Package ir declares sorts that contain each other.
package ir

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.IRSpec {
	f := gosetta.IR().Factory(build.Types())
	module, decl, param := f.Sort("Module"), f.Sort("Decl"), f.Sort("Param")
	typ, item, op, value := f.Sort("Type"), f.Sort("Item"), f.Sort("Op"), f.Sort("Value")
	return f.Spec(module,
		f.Record(module, f.ListField("Decls", decl)),
		f.Enum(decl,
			f.Variant("Alias", f.Field[string]("Name"), f.SortField("Type", typ)),
			f.Variant("Function", f.Field[string]("Name"), f.ListField("Params", param), f.OptionalField("Result", typ), f.ListField("Body", op)),
		),
		f.Record(param, f.Field[string]("Name"), f.SortField("Type", typ)),
		f.Enum(typ,
			f.Variant("Scalar", f.Field[uint64]("Size")),
			f.Variant("Composite", f.ListField("Items", item)),
		),
		f.Record(item, f.Field[string]("Name"), f.SortField("Type", typ)),
		f.Enum(op,
			f.Variant("Declare", f.Field[uint32]("ID")),
			f.Variant("Assign", f.Field[uint32]("ID"), f.SortField("Value", value)),
			f.Variant("Branch"),
			f.Variant("Output", f.ListField("Values", value)),
			f.Variant("Labels", f.Field[lean.List[string]]("Names")),
		),
		f.Enum(value,
			f.Variant("Constant", f.Field[uint64]("Value")),
			f.Variant("Load", f.Field[uint32]("ID")),
			f.Variant("Group", f.ListField("Values", value)),
			f.Variant("Pair", f.SortField("First", value), f.OptionalField("Second", value)),
		),
	)
}
