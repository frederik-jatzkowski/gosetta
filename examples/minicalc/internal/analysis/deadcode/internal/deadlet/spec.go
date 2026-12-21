//go:build gosetta

package deadlet

import (
	deadletmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.Passes().TransformFactory(optir.Spec())
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.FromIndex(reachability.Spec(), deadletmodel.ReplaceDeadLet)))
}
