package deadletmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	reachabilitymodel "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/reachability/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
)

//golean:export
func ReplaceDeadLet(live reachabilitymodel.Index, stmt optir.Stmt) lean.Option[optir.Stmt] {
	switch node := stmt.Case().(type) {
	case optir.Noop:
		return lean.None[optir.Stmt]()
	case optir.Let:
		if !live.Lookup(node.DefKey).UnwrapOr(true) {
			return lean.Some(optir.MakeNoop())
		}
		return lean.None[optir.Stmt]()
	}
	return lean.None[optir.Stmt]()
}
