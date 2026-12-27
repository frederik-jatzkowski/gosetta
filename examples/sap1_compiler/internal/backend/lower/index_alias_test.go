//go:build gosetta

package lower

import (
	"reflect"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	lowermodel "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/lower/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/machine"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/dominance"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability"
	reachabilitymodel "github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/analysis/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/ssa"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func AssembleWithIndex(ctx lowermodel.Context, _ reachability.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func AssembleWithModelIndex(ctx lowermodel.Context, _ reachabilitymodel.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func AssembleWithWrongIndex(ctx lowermodel.Context, _ dominance.Index, blocks lean.List[machine.Fragment]) lean.Result[machine.Program, build.Diagnostics] {
	return lowermodel.Assemble(ctx, blocks)
}

func TestGraphIndexAlias(t *testing.T) {
	alias := reflect.TypeFor[reachability.Index]()
	owner := strings.TrimSuffix(alias.PkgPath(), "/model")
	ctx := specgen.Context{
		StageLocation: specgen.StageLocation{Package: "lower", ImportPath: strings.TrimSuffix(reflect.TypeFor[lowermodel.Context]().PkgPath(), "/model")},
		Dependencies: map[string]specgen.StageLocation{
			"ssa":          {ImportPath: reflect.TypeFor[ssa.Program]().PkgPath()},
			"machine":      {ImportPath: reflect.TypeFor[machine.Program]().PkgPath()},
			"reachability": {ImportPath: owner},
		},
	}
	for _, tc := range []struct {
		name      string
		helper    any
		wantError bool
	}{
		{"alias", AssembleWithIndex, false},
		{"model", AssembleWithModelIndex, false},
		{"unrelated", AssembleWithWrongIndex, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := gosetta.IR().LoweringFactory[lowermodel.Context](ssa.Spec(), machine.Spec())
			program := f.For[ssa.Program]()
			spec := f.Pass(lowermodel.InitialContext,
				program.Call(tc.helper, program.IndexValue(reachability.Spec()), program.Child[lean.List[machine.Fragment]](ssa.Program.UseBlocks)),
				f.For[ssa.Block]().Compute(lowermodel.LowerBlock),
				f.For[ssa.Parameter]().Call(lowermodel.Unreachable),
				f.For[ssa.Edge]().Call(lowermodel.Unreachable),
				f.For[ssa.Halt]().Call(lowermodel.Unreachable),
				f.For[ssa.Jump]().Call(lowermodel.Unreachable),
				f.For[ssa.Branch]().Call(lowermodel.Unreachable),
				f.For[ssa.CompareBranch]().Call(lowermodel.Unreachable),
				f.For[ssa.Literal]().Call(lowermodel.Unreachable),
				f.For[ssa.StaticLiteral]().Call(lowermodel.Unreachable),
				f.For[ssa.Copy]().Call(lowermodel.Unreachable),
				f.For[ssa.Binary]().Call(lowermodel.Unreachable),
				f.For[ssa.Not]().Call(lowermodel.Unreachable),
				f.For[ssa.Output]().Call(lowermodel.Unreachable),
			)
			files, err := specgen.Render(spec, ctx)
			if tc.wantError {
				if err == nil || !strings.Contains(err.Error(), "expected") {
					t.Fatalf("expected mismatched index rejection, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(files[0].Source, alias.PkgPath()) {
				t.Fatalf("missing index defining package in generated output")
			}
		})
	}
}
