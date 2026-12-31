//go:build gosetta

package stateful

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/numbered/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/model"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

type SwappedStep struct{ State, Value uint64 }

func SwappedState(uint64) lean.Result[SwappedStep, build.Diagnostics] {
	return lean.Ok[SwappedStep, build.Diagnostics](SwappedStep{})
}

type PlainStep struct{ Attribute, State uint64 }

func NextState(state uint64) lean.Result[PlainStep, build.Diagnostics] {
	return lean.Ok[PlainStep, build.Diagnostics](PlainStep{state, state + 1})
}

func BareState(state uint64) PlainStep { return PlainStep{state, state + 1} }

func StateWithNode(state uint64, _ slotsmodel.Number) lean.Result[PlainStep, build.Diagnostics] {
	return NextState(state)
}

func FirstState(numberedmodel.Program) uint64        { return 1 }
func FirstOfNode(numberedmodel.ProgramNode) uint64   { return 1 }
func FirstList(numberedmodel.Program) lean.List[int] { return lean.List[int]{} }

func SharedRuleOnOneVariant() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(NextState))
}

func SharedRuleOnAllVariants() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.OnAll()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(NextState))
}

func VariantRule() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rules(f.For[numberedmodel.Number]().Compute(StateWithNode)))
}

// want "must return a named struct with the fields Attribute (uint64) and State (uint64)"
func StepFields() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(SwappedState))
}

// want "in a compiler result"
func InfallibleStep() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(BareState))
}

// want "must take only the state"
func SharedRuleWithNode() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(StateWithNode))
}

// want "must take the state and output variant Number"
func VariantRuleWithoutNode() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rules(f.For[numberedmodel.Number]().Compute(NextState)))
}

// want "exactly one rule"
func MissingRule() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rules())
}

// want "duplicate"
func DuplicateRule() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rules(f.For[numberedmodel.Number]().Compute(StateWithNode), f.For[numberedmodel.Number]().Compute(StateWithNode)))
}

// want "must take"
func FirstStateOfNode() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstOfNode, f.Rule(NextState))
}

// want "unsupported state type"
func StateType() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[lean.List[int]](tree.From(numberedtree.Spec(), "Slot", tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstList, f.Rule(NextState))
}

// want "OnAll cannot be combined with other attribute targets"
func MixedTargets() *gosetta.StatefulAttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().StatefulPassFactory[uint64](tree.From(numberedtree.Spec(), "Slot", tree.OnAll(), tree.On[numberedmodel.Number]()), numbered.Spec())
	return f.Pass(FirstState, f.Rule(NextState))
}

// want "exactly one rule"
func OrdinaryPassOnAllVariants() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().PassFactory(tree.From(numberedtree.Spec(), "Slot", tree.OnAll()), numbered.Spec())
	return f.Pass(f.Indices(), f.Rules(f.For[numberedmodel.Number]().Use(1)))
}
