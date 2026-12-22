//go:build gosetta

package gosetta

import (
	"strings"
	"testing"
)

func TestLeanTransformIndexBinders(t *testing.T) {
	r := &attrRender{
		ast: "example.test/ir",
		sorts: []attrSort{
			{name: "Root", variants: []attrVariant{{fields: []attrField{{sort: "Leaf", list: true}}}}},
			{name: "Leaf", variants: []attrVariant{{}}},
			{name: "Plain", variants: []attrVariant{{}}},
		},
	}
	rules := map[string]string{"Root": "rewriteRoot index0", "Leaf": "rewriteLeaf index1", "Plain": "rewritePlain"}
	names, types := []string{"index0", "index1"}, []string{"IndexA", "IndexB"}
	params := leanTransformParams(names, types, "", true)
	for _, topDown := range []bool{true, false} {
		var out strings.Builder
		renderLeanTransform(&out, r, rules, "walk", topDown, names, types, params, leanArgs(names))
		for _, want := range []string{
			"def walkRoot (index0 : IndexA) (index1 : IndexB)",
			"def walkLeaf (_ : IndexA) (index1 : IndexB)",
			"def walkPlain (_ : IndexA) (_ : IndexB)",
			"def walkLeafList (index0 : IndexA) (index1 : IndexB)",
			"walkLeaf index0 index1 head",
			"match rewriteLeaf index1 ",
		} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("topDown=%t: missing %q in generated Lean:\n%s", topDown, want, out.String())
			}
		}
	}
}
