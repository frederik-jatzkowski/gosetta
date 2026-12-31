package generator

import (
	"go/types"
	"strings"
	"testing"
)

func TestSettingsCallables(t *testing.T) {
	p := newTestPackages(t)
	p.add("generator.test/other", "package other; import \"generator.test/build\"; func unexported(build.Settings) bool; func Variadic(...build.Settings) bool")
	settings := p.typ(testSettings, "Settings")
	unmodeled := p.fn(testSettings, "Predicate")
	unmodeled.Exported = false
	for _, test := range []struct {
		name     string
		callable any
		result   string
		want     string
	}{
		{"predicate", p.fn(testSettings, "Predicate"), "bool", ""},
		{"method", p.method(testSettings, "Settings", "Enabled"), "bool", ""},
		{"limit", p.fn(testSettings, "Limit"), "uint", ""},
		{"none", nil, "bool", "must be an exported function or settings method expression"},
		{"nil function", (*Func)(nil), "bool", "must be an exported function or settings method expression"},
		{"wrong result", p.method(testSettings, "Settings", "Enabled"), "uint", "of type func(build.Settings) uint"},
		{"variadic", p.fn("generator.test/other", "Variadic"), "bool", "must be an exported function"},
		{"unmodeled", unmodeled, "bool", "must be directly declared with //golean:export"},
		{"unexported", p.fn("generator.test/other", "unexported"), "bool", "unexported must be exported"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := resolveSettingsCallable(test.callable, settings, test.result, "callback")
			if test.want == "" && err != nil || test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
		})
	}
	method, err := resolveSettingsCallable(p.method(testSettings, "Settings", "Enabled"), settings, "bool", "optional predicate")
	if err != nil || method.receiver != "Settings" || method.function != "Enabled" {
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
