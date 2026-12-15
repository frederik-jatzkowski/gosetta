package gosetta

import (
	"strings"
	"testing"
)

func TestIRRejectsInvalidReferencesAndDefaults(t *testing.T) {
	root, missing := IRSort("Program"), IRSort("Missing")
	for _, tt := range []struct {
		spec *IRSpec
		want string
	}{
		{NewIRSpec().Root(root).Record(root).ListField("Ops", missing).EndRecord(), "undefined IR sort"},
		{NewIRSpec().Root(root).Enum(root).Variant("Loop").SortField("Next", root).EndVariant().EndEnum(), "non-finite IR zero value"},
	} {
		if _, err := tt.spec.Generate(StageContext{}); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Fatalf("want %q, got %v", tt.want, err)
		}
	}
}
