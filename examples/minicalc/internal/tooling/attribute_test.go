package tooling

import (
	"regexp"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestAttributeRules(t *testing.T) {
	sources := spectest.Run(t, "testdata/attributes", "")
	if source := sources["SelectedTable"]; !strings.Contains(source, "entered.Input0.ResolveAt(\"variables\", node.Name, entered.Clock)") {
		t.Error(source)
	}
	if got := len(regexp.MustCompile(`Weight +uint64`).FindAllString(sources["OnAllVariants"], -1)); got != 3 {
		t.Errorf("got %d attributed variants", got)
	}
}

func TestStatefulAttributeRules(t *testing.T) {
	spectest.Run(t, "testdata/stateful", "testdata/lists/stateful/slots/model")
}
