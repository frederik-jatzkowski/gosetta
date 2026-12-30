//go:build gosetta

package firstcheck

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/firstcheck/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/syntax"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(syntax.Spec())
	return f.Pass(f.Check(firstcheckmodel.Number))
}
