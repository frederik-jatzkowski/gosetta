//go:build gosetta

package rewrite

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/optional/rewrite/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(inferred.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.Rewrite(rewritemodel.RewriteLiteral)))
}
