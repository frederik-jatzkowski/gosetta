//go:build gosetta

package gosetta

// AttrTreeSpec describes the output node types of an attribute pass.
type AttrTreeSpec[A any] struct{}

func (*AttrTreeSpec[A]) treeSpec()        {}
func (*AttrTreeSpec[A]) compilerBinding() {}

type attrTarget struct{}
type attrTreeFactory[A any] struct{}

// TreeFactory creates a factory for an attribute tree.
func (AttributeFactories) TreeFactory[A any]() attrTreeFactory[A] { panic(notRun) }

func (attrTreeFactory[A]) On[S any]() attrTarget { panic(notRun) }

// OnAll gives the attribute to every variant of the input tree.
func (attrTreeFactory[A]) OnAll() attrTarget { panic(notRun) }

func (attrTreeFactory[A]) From(input treeSpec, field string, targets ...attrTarget) *AttrTreeSpec[A] {
	panic(notRun)
}

// AttrSpec describes a tree-to-tree pass that attaches one attribute.
type AttrSpec struct{}

func (*AttrSpec) treeSpec()        {}
func (*AttrSpec) indexProducer()   {}
func (*AttrSpec) pipelineStep()    {}
func (*AttrSpec) compilerBinding() {}

// Abstract models the entire attribute pass as a typed contract.
func (p *AttrSpec) Abstract() *AttrSpec { panic(notRun) }

type attrFactory[A any] struct{}
type attrVariantFactory[A, S any] struct{}
type attributeRule interface{ attributeRule() }
type attributeValue[S any] struct{}
type indexedAttribute[S any] struct{}
type indexRef struct{}
type attrIndices struct{}
type attrRuleBlock struct{}

func (attributeValue[S]) attributeRule()   {}
func (indexedAttribute[S]) attributeRule() {}

// PassFactory creates rules for an attribute tree and its executable upstream.
func (AttributeFactories) PassFactory[A any](output *AttrTreeSpec[A], upstream treeSpec) attrFactory[A] {
	panic(notRun)
}

func (attrFactory[A]) IndexFrom(producer indexProducer) indexRef { panic(notRun) }

func (attrFactory[A]) Indices(inputs ...indexRef) attrIndices { panic(notRun) }

func (attrFactory[A]) Rules(rules ...attributeRule) attrRuleBlock { panic(notRun) }

func (attrFactory[A]) Pass(inputs attrIndices, rules attrRuleBlock) *AttrSpec { panic(notRun) }

func (attrFactory[A]) For[S any]() attrVariantFactory[A, S] { panic(notRun) }

func (attrVariantFactory[A, S]) Use(value A) attributeValue[S] { panic(notRun) }

func (attrVariantFactory[A, S]) Compute(fn any, inputs ...indexRef) attributeValue[S] { panic(notRun) }

func (attrVariantFactory[A, S]) FromDeclaration(table *DefSpec) attributeValue[S] { panic(notRun) }

func (attrVariantFactory[A, S]) FromReference(table *DefSpec, selector func(S) string) attributeValue[S] {
	panic(notRun)
}

func (attributeValue[S]) IndexBy[K any](selector func(S) K) indexedAttribute[S] { panic(notRun) }

// StatefulAttrSpec describes an attribute pass whose rules thread a state
// through the tree, children before their parent and left to right.
type StatefulAttrSpec struct{ AttrSpec }

// Abstract models the entire attribute pass as a typed contract.
func (p *StatefulAttrSpec) Abstract() *StatefulAttrSpec { panic(notRun) }

type statefulFactory[S, A any] struct{}
type statefulVariantFactory struct{}
type statefulRule struct{}
type statefulRules struct{}

// StatefulPassFactory creates rules that compute an attribute and the next state.
func (AttributeFactories) StatefulPassFactory[S, A any](output *AttrTreeSpec[A], upstream treeSpec) statefulFactory[S, A] {
	panic(notRun)
}

// Pass takes a function from the program to the first state.
func (statefulFactory[S, A]) Pass[P any](initialize func(P) S, rules statefulRules) *StatefulAttrSpec {
	panic(notRun)
}

// Rules supplies one rule for each variant that has the attribute.
func (statefulFactory[S, A]) Rules(rules ...statefulRule) statefulRules { panic(notRun) }

// Rule supplies one helper for all variants that have the attribute.
func (statefulFactory[S, A]) Rule(helper any) statefulRules { panic(notRun) }

func (statefulFactory[S, A]) For[V any]() statefulVariantFactory { panic(notRun) }

func (statefulVariantFactory) Compute(helper any) statefulRule { panic(notRun) }
