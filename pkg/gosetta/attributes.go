//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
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
	typ       reflect.Type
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
	node    reflect.Type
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
	indexInfo() (attrIndex, reflect.Type, string, error)
	producerKey() string
}

// indexInput names a fact index dependency.
type indexInput struct {
	stage string
	spec  indexProducer
}

type attrFactory[A any] struct {
	upstream treeSpec
	output   *AttrTreeSpec[A]
}
type attrVariantFactory[A, S any] struct{}
type attributeRule interface{ attribute() attrRule }
type attributeValue[S any] struct{ rule attrRule }
type indexedAttribute[S any] struct{ rule attrRule }
type indexRef struct{ producer indexProducer }
type attrIndices []indexRef
type attrRuleBlock []attributeRule

// PassFactory creates rules for an attribute tree and its executable upstream.
func (AttributeFactories) PassFactory[A any](output *AttrTreeSpec[A], upstream treeSpec) attrFactory[A] {
	return attrFactory[A]{upstream, output}
}
func (attrFactory[A]) IndexFrom(producer indexProducer) indexRef  { return indexRef{producer} }
func (attrFactory[A]) Indices(inputs ...indexRef) attrIndices     { return inputs }
func (attrFactory[A]) Rules(rules ...attributeRule) attrRuleBlock { return rules }
func (f attrFactory[A]) Pass(inputs attrIndices, rules attrRuleBlock) *AttrSpec {
	spec := &AttrSpec{specSource: captureSpecSource().withCompiler(f.upstream), upstream: f.upstream, indices: inputs, typ: reflect.TypeFor[A]()}
	if f.output != nil {
		spec.tree, spec.attribute = &f.output.attrTree, f.output.attribute
	}
	for _, rule := range rules {
		value := rule.attribute()
		spec.rules = append(spec.rules, &value)
	}
	return spec
}
func (attrFactory[A]) For[S any]() attrVariantFactory[A, S] {
	return attrVariantFactory[A, S]{}
}
func (r attrVariantFactory[A, S]) value(rule attrRule) attributeValue[S] {
	rule.node = reflect.TypeFor[S]()
	return attributeValue[S]{rule}
}
func (r attrVariantFactory[A, S]) Use(value A) attributeValue[S] {
	return r.value(attrRule{op: "value", input: value})
}
func (r attrVariantFactory[A, S]) Compute(fn any, inputs ...indexRef) attributeValue[S] {
	return r.value(attrRule{op: "compute", input: fn, indices: inputs})
}
func (r attrVariantFactory[A, S]) FromDeclaration(table *DefSpec) attributeValue[S] {
	return r.value(attrRule{op: "declaration", table: tableFrom(table)})
}
func (r attrVariantFactory[A, S]) FromReference(table *DefSpec, selector func(S) string) attributeValue[S] {
	return r.value(attrRule{op: "reference", table: tableFrom(table), input: selector})
}
func (r attributeValue[S]) IndexBy[K any](selector func(S) K) indexedAttribute[S] {
	r.rule.indexed, r.rule.key = true, selector
	return indexedAttribute[S]{r.rule}
}
func (r attributeValue[S]) attribute() attrRule   { return r.rule }
func (r indexedAttribute[S]) attribute() attrRule { return r.rule }

func attrSelector(node reflect.Type, selector any) (string, reflect.Type, error) {
	v := reflect.ValueOf(selector)
	if v.IsValid() && v.Kind() == reflect.Func && !v.IsNil() {
		for i := 0; i < node.NumMethod(); i++ {
			method := node.Method(i)
			if method.Func.Pointer() == v.Pointer() && strings.HasPrefix(method.Name, "Use") && method.Type.NumIn() == 1 && method.Type.NumOut() == 1 {
				field := strings.TrimPrefix(method.Name, "Use")
				if info, ok := node.FieldByName(field); ok && info.Type == method.Type.Out(0) {
					return field, info.Type, nil
				}
			}
		}
	}
	return "", nil, fmt.Errorf("%s requires a generated field accessor", node)
}

func attrFunction(fn any) (string, reflect.Type, error) {
	v := reflect.ValueOf(fn)
	if v.IsValid() && v.Kind() == reflect.Func && !v.IsNil() {
		name := runtime.FuncForPC(v.Pointer()).Name()
		if i := strings.LastIndex(name, "."); i >= 0 && !strings.Contains(name[i+1:], "-") && !strings.HasPrefix(name[i+1:], "func") {
			return name, v.Type(), nil
		}
	}
	return "", nil, fmt.Errorf("expected a named helper function")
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
	node   reflect.Type
	helper any
}
type validationFactory struct{ upstream treeSpec }

// ValidationFactory creates a factory for checks over an upstream tree.
func (PassFactories) ValidationFactory(upstream treeSpec) validationFactory {
	return validationFactory{upstream}
}
func (f validationFactory) Pass(checks ...validationCheck) *ValidationSpec {
	return &ValidationSpec{specSource: captureSpecSource().withCompiler(f.upstream), upstream: f.upstream, checks: checks}
}

// CollectingPass runs every check and returns failures in traversal order.
func (f validationFactory) CollectingPass(checks ...validationCheck) *ValidationSpec {
	return &ValidationSpec{specSource: captureSpecSource().withCompiler(f.upstream), upstream: f.upstream, checks: checks, collecting: true}
}

func (validationFactory) Check[S, V, D any](helper func(S) lean.Result[V, lean.List[D]]) validationCheck {
	return validationCheck{reflect.TypeFor[S](), helper}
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
