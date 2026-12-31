//go:build gosetta

package gosetta

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// LowerSpec describes translations from an upstream AST to an IR. Every variant
// that a rule reaches from the root needs a rule.
type LowerSpec struct{}

func (*LowerSpec) pipelineStep()    {}
func (*LowerSpec) compilerBinding() {}

// Abstract models the entire lowering pass as a typed contract.
func (p *LowerSpec) Abstract() *LowerSpec { panic(notRun) }

type lowerExpression interface{ lowerExpression() }
type typedLowerExpression[S, R any] interface {
	lowerExpression
	types(S, R)
}
type lowerExpr[S, R any] struct{}
type lowerChild[S, R any] struct{ lowerExpr[S, R] }
type lowerUntyped struct{}

func (lowerExpr[S, R]) lowerExpression() {}
func (lowerExpr[S, R]) types(S, R)       {}
func (lowerUntyped) lowerExpression()    {}

type lowerFactory[C any] struct{}
type lowerVariantFactory[C, S any] struct{}

// LoweringFactory creates a factory for lowering an upstream tree to an IR schema.
func (IRFactories) LoweringFactory[C any](upstream treeSpec, ir *IRSpec) lowerFactory[C] {
	panic(notRun)
}

func (lowerFactory[C]) Pass[P any](initialize func(P) C, rules ...lowerExpression) *LowerSpec {
	panic(notRun)
}

func (lowerFactory[C]) For[S any]() lowerVariantFactory[C, S] { panic(notRun) }

func (lowerVariantFactory[C, S]) Child[R, T any](selector func(S) T) lowerChild[S, R] { panic(notRun) }

func (lowerVariantFactory[C, S]) Splice[I, L any](selector func(S) L) lowerChild[S, lean.List[I]] {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) WithContext[R, D any](child lowerChild[S, R], helper func(C, S) lean.Result[C, lean.List[D]]) lowerChild[S, R] {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) Field[V any](selector func(S) V) lowerExpr[S, V] { panic(notRun) }

func (lowerVariantFactory[C, S]) Emit[I, D any](helper func(C, S) lean.Result[I, lean.List[D]]) lowerExpr[S, lean.List[I]] {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) Sequence[I any](steps ...typedLowerExpression[S, lean.List[I]]) lowerExpr[S, lean.List[I]] {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) Compute[R, D any](helper func(C, S) lean.Result[R, lean.List[D]]) lowerExpr[S, R] {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) Build(constructor any, args ...lowerExpression) lowerUntyped {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) Call(helper any, args ...lowerExpression) lowerUntyped {
	panic(notRun)
}

func (lowerVariantFactory[C, S]) TableValue(table *DefSpec) lowerUntyped { panic(notRun) }

func (lowerVariantFactory[C, S]) IndexValue(index indexProducer) lowerUntyped { panic(notRun) }
