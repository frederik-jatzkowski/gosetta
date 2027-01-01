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
	upstream  treeSpec
	attribute string
	typ       *Type
	rules     []*attrRule
	state     *attrState // nil unless the rules thread a state
}

type attrRule struct {
	node    *Type
	op      string
	input   any
	key     any
	indexed bool
	table   tableInput
	// namespace is the one of the table that a reference looks up.
	namespace string
	indexes   []indexProducer
}

// tableInput names a definition table dependency.
type tableInput struct {
	stage string
	spec  *DefSpec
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
type attrRuleBlock []attributeRule

// PassFactory creates rules for an attribute tree and its executable upstream.
func (AttributeFactories) PassFactory(typ *Type, output *AttrTreeSpec, upstream treeSpec) attrFactory {
	return attrFactory{typ, upstream, output}
}
func (attrFactory) Rules(rules ...attributeRule) attrRuleBlock { return rules }
func (f attrFactory) Pass(rules attrRuleBlock) *AttrSpec {
	spec := &AttrSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, typ: f.typ}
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

// Compute takes a helper for the node, then the producers of the indexes that
// the helper reads after the node.
func (r attrVariantFactory) Compute(fn *Func, indexes ...indexProducer) attributeValue {
	return r.value(attrRule{op: "compute", input: fn, indexes: indexes})
}
func (r attrVariantFactory) FromDeclaration(table *DefSpec) attributeValue {
	return r.value(attrRule{op: "declaration", table: tableFrom(table)})
}
func (r attrVariantFactory) FromReference(table *DefSpec, namespace string, selector *Func) attributeValue {
	return r.value(attrRule{op: "reference", table: tableFrom(table), namespace: namespace, input: selector})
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
}

type validationCheck struct {
	helper  *Func
	indexes []indexProducer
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

// Check registers a helper, which takes the node and then the index of each producer.
func (validationFactory) Check(helper *Func, indexes ...indexProducer) validationCheck {
	return validationCheck{helper, indexes}
}

func tableFrom(spec *DefSpec) tableInput {
	if spec == nil {
		return tableInput{}
	}
	return tableInput{stage: spec.producerKey(), spec: spec}
}
