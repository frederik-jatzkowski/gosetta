//go:build gosetta

package deadlet

import (
	deadletmodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/deadlet/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.TransformSpec {
	f := gosetta.NewTransformPassFactory(optir.Spec())
	live := f.Index(reachability.Spec(), reachability.Stage().Name)
	return f.Pass(f.Driver(f.BottomUp()), f.Rules(f.FromIndex(live, deadletmodel.ReplaceDeadLet)))
}

func Stage() gosetta.Stage {
	return gosetta.Stage{
		Name: "analysis/deadcode/internal/deadlet", Package: "deadlet",
		DependsOn: []string{"optir", "analysis/deadcode/internal/project", reachability.Stage().Name},
		Builder:   Spec(),
	}
}
