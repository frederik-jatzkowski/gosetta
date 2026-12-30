//go:build gosetta

package gosetta

import (
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"strings"
	"testing"
)

func TestIRRejectsInvalidReferencesAndDefaults(t *testing.T) {
	f := IR().Factory(nil)
	root, missing := f.Sort("Program"), f.Sort("Missing")
	for _, tt := range []struct {
		spec *IRSpec
		want string
	}{
		{f.Spec(root, f.Record(root, f.ListField("Ops", missing))), "undefined IR sort"},
		{f.Spec(root, f.Enum(root, f.Variant("Loop", f.SortField("Next", root)))), "non-finite IR zero value"},
		{f.Spec(root, f.Record(root, f.Field[string]("Span"))), "field name Span is reserved"},
		{f.Spec(root, f.Record(root, f.Span())), "requires compiler types"},
	} {
		if _, err := specgen.Render(tt.spec, stageContext{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("want %q, got %v", tt.want, err)
		}
	}
}
