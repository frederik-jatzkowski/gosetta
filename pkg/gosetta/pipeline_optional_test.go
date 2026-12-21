//go:build gosetta

package gosetta

import (
	"go/types"
	"reflect"
	"strings"
	"testing"
)

type optionalTestSettings struct{}

//golean:export
func (optionalTestSettings) Enabled() bool { return true }

func UnmodeledOptionalPredicate(optionalTestSettings) bool { return true }

func TestOptionalPredicateRejectsUnmodeledCallable(t *testing.T) {
	settings := reflect.TypeFor[optionalTestSettings]()
	for _, predicate := range []func(optionalTestSettings) bool{
		nil,
		func(optionalTestSettings) bool { return true },
		UnmodeledOptionalPredicate,
	} {
		if _, err := resolveOptionalPredicate(predicate, settings); err == nil {
			t.Errorf("accepted invalid predicate %p", predicate)
		}
	}
	method, err := resolveOptionalPredicate(optionalTestSettings.Enabled, settings)
	if err != nil || method.receiver != "optionalTestSettings" || method.function != "Enabled" {
		t.Fatalf("method = %v, error = %v", method, err)
	}
}

func TestOptionalProjectionRejectsUnrelatedOutput(t *testing.T) {
	from := pipelineTree{pkg: "example.com/input", root: "Program"}
	pkg := types.NewPackage("example.com/other", "other")
	unrelated := types.NewNamed(types.NewTypeName(0, pkg, "Program", nil), types.NewStruct(nil, nil), nil)
	for _, role := range []string{"optional", "fixed-point"} {
		_, err := treePipelineProjection(nil, from, unrelated, nil, role)
		if err == nil || !strings.Contains(err.Error(), role+" pipeline returns") {
			t.Errorf("expected unrelated output error for %s pipeline, got %v", role, err)
		}
	}
}
