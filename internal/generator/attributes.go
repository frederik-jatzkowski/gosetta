package generator

import (
	"fmt"
	"strings"
)

type treeSpec interface {
	treeSchema(*attrRender) (string, []attrSort, error)
}

// AttrSpec describes a tree-to-tree pass that attaches one attribute.
type AttrSpec struct {
	specSource
	tree      *attrTree
	indices   attrIndices
	upstream  treeSpec
	attribute string
	typ       *Type
	rules     []*attrRule
	abstract  bool
	state     *attrState // nil unless the rules thread a state
}

// Abstract models the entire attribute pass as a typed contract.
func (p *AttrSpec) Abstract() *AttrSpec {
	p.abstract = true
	return p
}

type attrRule struct {
	node    *Type
	op      string
	input   any
	key     any
	indexed bool
	table   tableInput
	indices []indexRef
}

// tableInput names a definition table dependency.
type tableInput struct {
	stage string
	spec  *DefSpec
}

type indexProducer interface {
	indexInfo() (attrIndex, *Type, string, error)
	producerKey() string
}

// indexInput names a fact index dependency.
type indexInput struct {
	stage string
	spec  indexProducer
}

type attrFactory struct {
	typ      *Type
	upstream treeSpec
	output   *AttrTreeSpec
}
type attrVariantFactory struct{ node *Type }
type attributeRule interface{ attribute() attrRule }
type attributeValue struct{ rule attrRule }
type indexedAttribute struct{ rule attrRule }
type indexRef struct{ producer indexProducer }
type attrIndices []indexRef
type attrRuleBlock []attributeRule

// PassFactory creates rules for an attribute tree and its executable upstream.
func (AttributeFactories) PassFactory(typ *Type, output *AttrTreeSpec, upstream treeSpec) attrFactory {
	return attrFactory{typ, upstream, output}
}
func (attrFactory) IndexFrom(producer indexProducer) indexRef  { return indexRef{producer} }
func (attrFactory) Indices(inputs ...indexRef) attrIndices     { return inputs }
func (attrFactory) Rules(rules ...attributeRule) attrRuleBlock { return rules }
func (f attrFactory) Pass(inputs attrIndices, rules attrRuleBlock) *AttrSpec {
	spec := &AttrSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, indices: inputs, typ: f.typ}
	if f.output != nil {
		spec.tree, spec.attribute = &f.output.attrTree, f.output.attribute
	}
	for _, rule := range rules {
		value := rule.attribute()
		spec.rules = append(spec.rules, &value)
	}
	return spec
}
func (attrFactory) For(node *Type) attrVariantFactory {
	return attrVariantFactory{node}
}
func (r attrVariantFactory) value(rule attrRule) attributeValue {
	rule.node = r.node
	return attributeValue{rule}
}
func (r attrVariantFactory) Use(value Constant) attributeValue {
	return r.value(attrRule{op: "value", input: value})
}
func (r attrVariantFactory) Compute(fn *Func, inputs ...indexRef) attributeValue {
	return r.value(attrRule{op: "compute", input: fn, indices: inputs})
}
func (r attrVariantFactory) FromDeclaration(table *DefSpec) attributeValue {
	return r.value(attrRule{op: "declaration", table: tableFrom(table)})
}
func (r attrVariantFactory) FromReference(table *DefSpec, selector *Func) attributeValue {
	return r.value(attrRule{op: "reference", table: tableFrom(table), input: selector})
}
func (r attributeValue) IndexBy(_ *Type, selector *Func) indexedAttribute {
	r.rule.indexed, r.rule.key = true, selector
	return indexedAttribute{r.rule}
}
func (r attributeValue) attribute() attrRule   { return r.rule }
func (r indexedAttribute) attribute() attrRule { return r.rule }

// attrSelector returns the field that a generated accessor reads.
func attrSelector(node *Type, selector any) (string, *Type, error) {
	if fn, ok := selector.(*Func); ok && fn != nil && fn.Receiver == node && fn.Type.NumIn() == 1 && fn.Type.NumOut() == 1 {
		if name, ok := strings.CutPrefix(fn.Name, "Use"); ok {
			if field, ok := node.FieldByName(name); ok && field.Type == fn.Type.Out(0) {
				return name, field.Type, nil
			}
		}
	}
	return "", nil, fmt.Errorf("%s requires a generated field accessor", node)
}

func attrFunction(fn any) (*Func, error) {
	if fn, ok := fn.(*Func); ok && fn != nil {
		return fn, nil
	}
	return nil, fmt.Errorf("expected a named helper function")
}

// ValidationSpec describes checks that run on an existing AST.
type ValidationSpec struct {
	specSource
	upstream   treeSpec
	checks     []validationCheck
	collecting bool
	abstract   bool
}

// Abstract models the entire validation pass as a contract that preserves successful input.
func (p *ValidationSpec) Abstract() *ValidationSpec {
	p.abstract = true
	return p
}

type validationCheck struct {
	node   *Type
	helper any
}
type validationFactory struct{ upstream treeSpec }

// ValidationFactory creates a factory for checks over an upstream tree.
func (PassFactories) ValidationFactory(upstream treeSpec) validationFactory {
	return validationFactory{upstream}
}
func (f validationFactory) Pass(checks ...validationCheck) *ValidationSpec {
	return &ValidationSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, checks: checks}
}

// CollectingPass runs every check and returns failures in traversal order.
func (f validationFactory) CollectingPass(checks ...validationCheck) *ValidationSpec {
	return &ValidationSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, checks: checks, collecting: true}
}

func (validationFactory) Check(node, _, _ *Type, helper *Func) validationCheck {
	return validationCheck{node, helper}
}

func tableFrom(spec *DefSpec) tableInput {
	if spec == nil {
		return tableInput{}
	}
	return tableInput{stage: spec.producerKey(), spec: spec}
}

func indexFrom(spec indexProducer) indexInput {
	if spec == nil {
		return indexInput{}
	}
	return indexInput{stage: spec.producerKey(), spec: spec}
}
