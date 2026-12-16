package gosetta

import (
	"strings"
	"testing"
)

func TestIRRejectsInvalidReferencesAndDefaults(t *testing.T) {
	f := NewIRFactory()
	root, missing := f.Sort("Program"), f.Sort("Missing")
	for _, tt := range []struct {
		spec *IRSpec
		want string
	}{
		{f.Spec(root, f.Record(root, f.ListField("Ops", missing))), "undefined IR sort"},
		{f.Spec(root, f.Enum(root, f.Variant("Loop", f.SortField("Next", root)))), "non-finite IR zero value"},
	} {
		if _, err := tt.spec.Generate(StageContext{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("want %q, got %v", tt.want, err)
		}
	}
}
