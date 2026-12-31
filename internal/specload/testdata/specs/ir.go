//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// want "undefined IR sort"
func UndefinedListSort() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.ListField("Ops", f.Sort("Missing"))))
}

// want "undefined IR sort"
func UndefinedOptionalSort() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.OptionalField("Other", f.Sort("Missing"))))
}

// want "non-finite IR zero value"
func InfiniteEnum() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Enum(root, f.Variant("Loop", f.SortField("Next", root))))
}

// want "non-finite IR zero value"
func InfiniteRecords() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root, other := f.Sort("Program"), f.Sort("Other")
	return f.Spec(root, f.Record(root, f.SortField("Other", other)), f.Record(other, f.SortField("Program", root)))
}

// want "contains itself through optional fields"
func OptionalSelf() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.OptionalField("Next", root)))
}

// want "contains itself through optional fields"
func OptionalCycle() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root, other := f.Sort("Program"), f.Sort("Other")
	return f.Spec(root, f.Record(root, f.SortField("Other", other)), f.Record(other, f.OptionalField("Program", root)))
}

// want "unsupported attribute type"
func NestedLists() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Field[lean.List[lean.List[string]]]("Names")))
}

// want "unsupported attribute type"
func FunctionList() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Field[lean.List[func()]]("Names")))
}

// want "field name Span is reserved"
func ReservedSpan() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Field[string]("Span")))
}

// want "requires compiler types"
func SpanWithoutTypes() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.Span()))
}

func RecordInOwnList() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Record(root, f.ListField("Children", root)))
}

func RecordsThroughList() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root, other := f.Sort("Program"), f.Sort("Other")
	return f.Spec(root, f.Record(root, f.ListField("Others", other)), f.Record(other, f.SortField("Program", root)))
}

func EnumAndRecord() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root, other := f.Sort("Program"), f.Sort("Other")
	return f.Spec(root,
		f.Enum(root, f.Variant("Leaf"), f.Variant("Branch", f.SortField("Other", other))),
		f.Record(other, f.SortField("Program", root), f.OptionalField("Next", root)))
}

func OptionalInFirstVariant() *gosetta.IRSpec {
	f := gosetta.IR().Factory(nil)
	root := f.Sort("Program")
	return f.Spec(root, f.Enum(root, f.Variant("Chain", f.OptionalField("Next", root))))
}
