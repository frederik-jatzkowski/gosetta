//go:build gosetta

package gosetta

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	transformruntime "github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

// ValidationSpec describes checks that run on an existing AST.
type ValidationSpec struct{}

func (*ValidationSpec) pipelineStep()    {}
func (*ValidationSpec) compilerBinding() {}

// Abstract models the entire validation pass as a contract that preserves successful input.
func (p *ValidationSpec) Abstract() *ValidationSpec { panic(notRun) }

type validationCheck struct{}
type validationFactory struct{}

// ValidationFactory creates a factory for checks over an upstream tree.
func (PassFactories) ValidationFactory(upstream treeSpec) validationFactory { panic(notRun) }

func (validationFactory) Pass(checks ...validationCheck) *ValidationSpec { panic(notRun) }

// CollectingPass runs every check and returns failures in traversal order.
func (validationFactory) CollectingPass(checks ...validationCheck) *ValidationSpec { panic(notRun) }

func (validationFactory) Check[S, V, D any](helper func(S) lean.Result[V, lean.List[D]]) validationCheck {
	panic(notRun)
}

// DefSpec describes a pass that collects definitions and their scopes.
type DefSpec struct{}

func (*DefSpec) pipelineStep()    {}
func (*DefSpec) compilerBinding() {}

type defFactory struct{}
type declarationsBlock struct{}
type scopesBlock struct{}
type definitionScope struct{}
type visibilityBoundary struct{}
type definitionRule struct{}

// DefinitionFactory creates a factory for collecting definitions from a tree.
func (PassFactories) DefinitionFactory(upstream treeSpec) defFactory { panic(notRun) }

func (defFactory) Pass(declarations declarationsBlock, scopes ...scopesBlock) *DefSpec {
	panic(notRun)
}

func (defFactory) Declarations(rules ...definitionRule) declarationsBlock { panic(notRun) }

func (defFactory) Scopes(rules ...definitionScope) scopesBlock { panic(notRun) }

func (defFactory) IndependentScope[T any]() definitionScope { panic(notRun) }

func (defFactory) ShadowingScope[T any]() definitionScope { panic(notRun) }

func (defFactory) Declare[T any](name func(T) string, visibility visibilityBoundary) definitionRule {
	panic(notRun)
}

func (defFactory) VisibleAfter[T any]() visibilityBoundary { panic(notRun) }

func (defFactory) VisibleIn[T any]() visibilityBoundary { panic(notRun) }

// TransformStep is the value and rewrite status from one tree traversal.
type TransformStep[T any] = transformruntime.Step[T]

// TransformSpec describes an endomorphic tree pass.
type TransformSpec struct{}

func (*TransformSpec) pipelineStep()    {}
func (*TransformSpec) compilerBinding() {}

// Abstract models the entire transform as a typed contract.
func (p *TransformSpec) Abstract() *TransformSpec { panic(notRun) }

type transformFactory struct{}
type transformTraversal struct{}
type transformDriver struct{}
type transformRule struct{}
type transformRules struct{}

// TransformFactory creates a factory for a pass over an existing tree.
func (PassFactories) TransformFactory(upstream treeSpec) transformFactory { panic(notRun) }

// TopDown tries the rule before traversing the original children.
func (transformFactory) TopDown() transformTraversal { panic(notRun) }

// BottomUp tries the rule after rebuilding the node with transformed children.
func (transformFactory) BottomUp() transformTraversal { panic(notRun) }

func (transformFactory) Driver(traversal transformTraversal) transformDriver { panic(notRun) }

// Rewrite registers a sort-level helper. Some replaces the subtree and counts
// as a rewrite. None declines the rewrite.
func (transformFactory) Rewrite[S any](helper func(S) lean.Option[S]) transformRule { panic(notRun) }

func (transformFactory) FromIndex[S, I any](producer indexProducer, rewrite func(I, S) lean.Option[S]) transformRule {
	panic(notRun)
}

func (transformFactory) Rules(rules ...transformRule) transformRules { panic(notRun) }

func (transformFactory) Pass(driver transformDriver, rules transformRules) *TransformSpec {
	panic(notRun)
}
