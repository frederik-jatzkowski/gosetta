package mapping

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
)

// Box is a generic type that isn't from go-lean.
type Box[T any] struct{ Value T }

// Summary contains every kind of type that a helper can return.
type Summary struct {
	Count   int
	Ratio   float64
	Last    lean.Option[core.Expr]
	Items   lean.List[lean.Option[core.Expr]]
	Names   lean.OrderedMap[string, core.Expr]
	Boxed   Box[core.Expr]
	private []int
}

// Fragment cannot be the result of a helper, because it contains a slice.
type Fragment struct{ Items []core.Expr }

func result[T any]() lean.Result[T, build.Diagnostics] {
	var value T

	return lean.Ok[T, build.Diagnostics](value)
}

func Summarize(int64, surface.Literal) lean.Result[Summary, build.Diagnostics] {
	return result[Summary]()
}

func FindLast(int64) lean.Result[lean.Option[core.Expr], build.Diagnostics] {
	return result[lean.Option[core.Expr]]()
}

func FromSummary(_ int64, summary Summary, last lean.Option[core.Expr]) lean.Result[core.Expr, build.Diagnostics] {
	return lean.Ok[core.Expr, build.Diagnostics](last.UnwrapOr(core.MakeValue(int64(len(summary.private)))))
}

func ReturnSlice(int64) lean.Result[[]core.Expr, build.Diagnostics] { return result[[]core.Expr]() }

func UseSlice(int64, []core.Expr) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}

func ReturnSliceField(int64) lean.Result[Fragment, build.Diagnostics] { return result[Fragment]() }

func UseSliceField(int64, Fragment) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}

func ReturnNestedSlice(int64) lean.Result[lean.List[[]core.Expr], build.Diagnostics] {
	return result[lean.List[[]core.Expr]]()
}

func UseNestedSlice(int64, lean.List[[]core.Expr]) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}

func ReturnArray(int64) lean.Result[[2]int, build.Diagnostics] { return result[[2]int]() }

func UseArray(int64, [2]int) lean.Result[core.Expr, build.Diagnostics] { return result[core.Expr]() }

func ReturnMap(int64) lean.Result[map[string]int, build.Diagnostics] { return result[map[string]int]() }

func UseMap(int64, map[string]int) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}

func ReturnPointer(int64) lean.Result[*core.Expr, build.Diagnostics] { return result[*core.Expr]() }

func UsePointer(int64, *core.Expr) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}

func ReturnFunction(int64) lean.Result[func(), build.Diagnostics] { return result[func()]() }

func UseFunction(int64, func()) lean.Result[core.Expr, build.Diagnostics] { return result[core.Expr]() }

func ReturnInterface(int64) lean.Result[error, build.Diagnostics] { return result[error]() }

func UseInterface(int64, error) lean.Result[core.Expr, build.Diagnostics] { return result[core.Expr]() }

func ReturnAnonymous(int64) lean.Result[struct{ Item core.Expr }, build.Diagnostics] {
	return result[struct{ Item core.Expr }]()
}

func UseAnonymous(int64, struct{ Item core.Expr }) lean.Result[core.Expr, build.Diagnostics] {
	return result[core.Expr]()
}
