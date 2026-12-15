package gosetta

import (
	"fmt"
	"reflect"
	"runtime"
	"strings"
)

type astSpec interface{ syntaxSpec() *SyntaxSpec }

func (p *SyntaxSpec) syntaxSpec() *SyntaxSpec { return p }

// AttrSpec describes a tree-to-tree pass that attaches one attribute.
type AttrSpec struct {
	upstream  astSpec
	attribute string
	typ       reflect.Type
	rules     []*attrRule
	err       error
}

type attrRule struct {
	node    reflect.Type
	op      string
	input   any
	args    []any
	key     any
	indexed bool
	table   TableInput
	index   IndexInput
}

// TableInput names a definition table dependency.
type TableInput struct{ stage string }

// IndexInput names an attribute index dependency.
type IndexInput struct {
	stage string
	spec  *AttrSpec
}

// Table references the definition table produced by the named composer stage.
func (p *DefSpec) Table(stage string) TableInput { return TableInput{stage: stage} }

// Index references the index produced by the named composer stage.
func (p *AttrSpec) Index(stage string) IndexInput { return IndexInput{stage: stage, spec: p} }

// NewAttrPass derives the output tree from a syntax or attribute pass spec.
func NewAttrPass(upstream astSpec) *AttrSpec { return &AttrSpec{upstream: upstream} }
func (p *AttrSpec) syntaxSpec() *SyntaxSpec  { return p.upstream.syntaxSpec() }
func (p *AttrSpec) Attribute[T any](field string) *AttrSpec {
	p.attribute, p.typ = field, reflect.TypeFor[T]()
	return p
}

type AttrRule[T any] struct {
	pass *AttrSpec
	rule *attrRule
}

func (p *AttrSpec) On[T any]() AttrRule[T] {
	rule := &attrRule{node: reflect.TypeFor[T]()}
	p.rules = append(p.rules, rule)
	return AttrRule[T]{p, rule}
}
func (r AttrRule[T]) Use(value any) *AttrSpec {
	r.rule.op, r.rule.input = "value", value
	return r.pass
}
func (r AttrRule[T]) Compute(fn any, args ...any) *AttrSpec {
	r.rule.op, r.rule.input, r.rule.args = "compute", fn, args
	return r.pass
}
func (r AttrRule[T]) FromChild[C any](selector func(T) C) *AttrSpec {
	r.rule.op, r.rule.input = "child", selector
	return r.pass
}
func (r AttrRule[T]) FromDeclaration(table TableInput) *AttrSpec {
	r.rule.op, r.rule.table = "declaration", table
	return r.pass
}
func (r AttrRule[T]) FromReference(table TableInput, selector func(T) string) *AttrSpec {
	r.rule.op, r.rule.table, r.rule.input = "reference", table, selector
	return r.pass
}
func (r AttrRule[T]) FromIndex[K any](index IndexInput, selector func(T) K) *AttrSpec {
	r.rule.op, r.rule.index, r.rule.input = "index", index, selector
	return r.pass
}
func (p *AttrSpec) IndexBy(selector any) *AttrSpec {
	if len(p.rules) == 0 {
		p.err = fmt.Errorf("IndexBy requires a preceding attribute rule")
		return p
	}
	rule := p.rules[len(p.rules)-1]
	if rule.indexed {
		p.err = fmt.Errorf("duplicate IndexBy for %s", rule.node)
	}
	rule.key, rule.indexed = selector, true
	return p
}

type childInput struct{ selector any }

func ChildAttribute[T, C any](selector func(T) C) childInput { return childInput{selector} }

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
	upstream astSpec
	checks   []validationCheck
}
type validationCheck struct {
	node   reflect.Type
	helper any
}
type ValidationRule struct {
	pass *ValidationSpec
	node reflect.Type
}

func NewValidationPass(upstream astSpec) *ValidationSpec { return &ValidationSpec{upstream: upstream} }
func (p *ValidationSpec) On[T any]() ValidationRule      { return ValidationRule{p, reflect.TypeFor[T]()} }
func (r ValidationRule) Check(helper any) *ValidationSpec {
	r.pass.checks = append(r.pass.checks, validationCheck{r.node, helper})
	return r.pass
}

type referenceInput struct {
	table    TableInput
	selector any
}

// ReferenceKey resolves a name at the current occurrence for a compute helper.
func ReferenceKey[T any](table TableInput, selector func(T) string) referenceInput {
	return referenceInput{table: table, selector: selector}
}
