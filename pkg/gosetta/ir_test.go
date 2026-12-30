//go:build gosetta

package gosetta

import (
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func TestIRRejectsInvalidReferencesAndDefaults(t *testing.T) {
	f := IR().Factory(nil)
	root, missing, other := f.Sort("Program"), f.Sort("Missing"), f.Sort("Other")
	for _, tt := range []struct {
		spec *IRSpec
		want string
	}{
		{f.Spec(root, f.Record(root, f.ListField("Ops", missing))), "undefined IR sort"},
		{f.Spec(root, f.Enum(root, f.Variant("Loop", f.SortField("Next", root)))), "non-finite IR zero value"},
		{f.Spec(root, f.Record(root, f.SortField("Other", other)), f.Record(other, f.SortField("Program", root))), "non-finite IR zero value"},
		{f.Spec(root, f.Record(root, f.OptionalField("Next", root))), "contains itself through optional fields"},
		{f.Spec(root, f.Record(root, f.SortField("Other", other)), f.Record(other, f.OptionalField("Program", root))), "contains itself through optional fields"},
		{f.Spec(root, f.Record(root, f.OptionalField("Other", missing))), "undefined IR sort"},
		{f.Spec(root, f.Record(root, f.Field[lean.List[lean.List[string]]]("Names"))), "unsupported attribute type"},
		{f.Spec(root, f.Record(root, f.Field[lean.List[func()]]("Names"))), "unsupported attribute type"},
		{f.Spec(root, f.Record(root, f.Field[string]("Span"))), "field name Span is reserved"},
		{f.Spec(root, f.Record(root, f.Span())), "requires compiler types"},
	} {
		if _, err := specgen.Render(tt.spec, stageContext{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("want %q, got %v", tt.want, err)
		}
	}
}

func TestIRAcceptsRecursion(t *testing.T) {
	f := IR().Factory(nil)
	root, other := f.Sort("Program"), f.Sort("Other")
	for name, spec := range map[string]*IRSpec{
		"record in its own list": f.Spec(root, f.Record(root, f.ListField("Children", root))),
		"records through a list": f.Spec(root, f.Record(root, f.ListField("Others", other)), f.Record(other, f.SortField("Program", root))),
		"enum and record": f.Spec(root,
			f.Enum(root, f.Variant("Leaf"), f.Variant("Branch", f.SortField("Other", other))),
			f.Record(other, f.SortField("Program", root), f.OptionalField("Next", root))),
		"optional in the first variant": f.Spec(root, f.Enum(root, f.Variant("Chain", f.OptionalField("Next", root)))),
	} {
		if _, err := specgen.Render(spec, stageContext{StageLocation: stageLocation{Package: "ir", ImportPath: "example.test/ir"}}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
