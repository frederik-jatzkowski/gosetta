package lower

import (
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability"
	"github.com/frederik-jatzkowski/gosetta/internal/specload/spectest"
)

func TestGraphIndexAlias(t *testing.T) {
	sources := spectest.Run(t, "testdata/specs", ".")
	for _, name := range []string{"Alias", "Model"} {
		if !strings.Contains(sources[name], reflect.TypeFor[reachability.Index]().PkgPath()) {
			t.Errorf("%s: missing index defining package in generated output", name)
		}
	}
}
