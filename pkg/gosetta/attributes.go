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
	upstream  treeSpec
	attribute string
	typ       reflect.Type
	rules     []*attrRule
}

type attrRule struct {
	node    reflect.Type
	op      string
	input   any
	key     any
	indexed bool
	table   TableInput
	index   IndexInput
}

// TableInput names a definition table dependency.
type TableInput struct{ stage string }

type indexProducer interface {
	indexInfo() (attrIndex, reflect.Type, string, error)
}

// IndexInput names a fact index dependency.
type IndexInput struct {
	stage string
	spec  indexProducer
}

type attrFactory[A any] struct {
	upstream treeSpec
	field    string
}
type attrVariantFactory[A, S any] struct{}
type attributeRule interface{ attribute() attrRule }
type attributeValue[S any] struct{ rule attrRule }
type indexedAttribute[S any] struct{ rule attrRule }

// NewAttrPassFactory creates a factory for a pass that adds one attribute.
func NewAttrPassFactory[A any](upstream treeSpec, field string) attrFactory[A] {
	return attrFactory[A]{upstream, field}
}
func (f attrFactory[A]) Pass(rules ...attributeRule) *AttrSpec {
	spec := &AttrSpec{upstream: f.upstream, attribute: f.field, typ: reflect.TypeFor[A]()}
	for _, rule := range rules {
		value := rule.attribute()
		spec.rules = append(spec.rules, &value)
	}
	return spec
}
func (attrFactory[A]) For[S any]() attrVariantFactory[A, S] { return attrVariantFactory[A, S]{} }
func (attrFactory[A]) Index(spec indexProducer, stage string) IndexInput {
	return IndexInput{stage: stage, spec: spec}
}
func (r attrVariantFactory[A, S]) value(rule attrRule) attributeValue[S] {
	rule.node = reflect.TypeFor[S]()
	return attributeValue[S]{rule}
}
func (r attrVariantFactory[A, S]) Use(value A) attributeValue[S] {
	return r.value(attrRule{op: "value", input: value})
}
func (r attrVariantFactory[A, S]) Compute[O any](fn func(O) A) attributeValue[S] {
	return r.value(attrRule{op: "compute", input: fn})
}
func (r attrVariantFactory[A, S]) ComputeResult[O, E any](fn func(O) lean.Result[A, E]) attributeValue[S] {
	return r.value(attrRule{op: "compute", input: fn})
}
func (r attrVariantFactory[A, S]) FromChild[C any](selector func(S) C) attributeValue[S] {
	return r.value(attrRule{op: "child", input: selector})
}
func (r attrVariantFactory[A, S]) FromDeclaration(table TableInput) attributeValue[S] {
	return r.value(attrRule{op: "declaration", table: table})
}
func (r attrVariantFactory[A, S]) FromReference(table TableInput, selector func(S) string) attributeValue[S] {
	return r.value(attrRule{op: "reference", table: table, input: selector})
}
func (r attrVariantFactory[A, S]) FromIndex[K any](index IndexInput, selector func(S) K) attributeValue[S] {
	return r.value(attrRule{op: "index", index: index, input: selector})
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
	upstream treeSpec
	checks   []validationCheck
}
type validationCheck struct {
	node   reflect.Type
	helper any
}
type validationFactory[E any] struct{ upstream treeSpec }

// NewValidationPassFactory creates a factory for checks over an upstream tree.
func NewValidationPassFactory[E any](upstream treeSpec) validationFactory[E] {
	return validationFactory[E]{upstream}
}
func (f validationFactory[E]) Pass(checks ...validationCheck) *ValidationSpec {
	return &ValidationSpec{upstream: f.upstream, checks: checks}
}
func (validationFactory[E]) Check[S, V any](helper func(S) lean.Result[V, E]) validationCheck {
	return validationCheck{reflect.TypeFor[S](), helper}
}
