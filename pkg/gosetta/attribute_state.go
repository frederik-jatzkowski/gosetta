//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"strings"
)

// StatefulAttrSpec describes an attribute pass whose rules thread a state
// through the tree, children before their parent and left to right.
type StatefulAttrSpec struct{ AttrSpec }

// Abstract models the entire attribute pass as a typed contract.
func (p *StatefulAttrSpec) Abstract() *StatefulAttrSpec {
	p.abstract = true
	return p
}

// attributePass is implemented by ordinary and stateful attribute specs.
type attributePass interface{ attributePass() *AttrSpec }

func (p *AttrSpec) attributePass() *AttrSpec { return p }

// attrState holds the parts of a spec that only a stateful pass has.
type attrState struct {
	typ        reflect.Type
	initialize any
	shared     any // the helper of Rule
}

type statefulVariantFactory struct{ node reflect.Type }
type statefulRule struct{ rule attrRule }
type statefulRules struct {
	rules  []*attrRule
	shared any
}

// StatefulPassFactory creates rules that compute an attribute and the next state.
func (AttributeFactories) StatefulPassFactory[S, A any](output *AttrTreeSpec[A], upstream treeSpec) statefulFactory[S, A] {
	return statefulFactory[S, A]{upstream, output}
}

type statefulFactory[S, A any] struct {
	upstream treeSpec
	output   *AttrTreeSpec[A]
}

// Pass takes a function from the program to the first state.
func (f statefulFactory[S, A]) Pass[P any](initialize func(P) S, rules statefulRules) *StatefulAttrSpec {
	spec := &StatefulAttrSpec{AttrSpec{
		specSource: captureSpecSource().withCompiler(f.upstream), upstream: f.upstream, typ: reflect.TypeFor[A](), rules: rules.rules,
		state: &attrState{typ: reflect.TypeFor[S](), initialize: initialize, shared: rules.shared},
	}}
	if f.output != nil {
		spec.tree, spec.attribute = &f.output.attrTree, f.output.attribute
	}
	return spec
}

// Rules supplies one rule for each variant that has the attribute.
func (statefulFactory[S, A]) Rules(rules ...statefulRule) statefulRules {
	var block statefulRules
	for _, rule := range rules {
		block.rules = append(block.rules, &rule.rule)
	}
	return block
}

// Rule supplies one helper for all variants that have the attribute.
func (statefulFactory[S, A]) Rule(helper any) statefulRules {
	return statefulRules{shared: helper}
}

func (statefulFactory[S, A]) For[V any]() statefulVariantFactory {
	return statefulVariantFactory{reflect.TypeFor[V]()}
}

func (f statefulVariantFactory) Compute(helper any) statefulRule {
	return statefulRule{attrRule{node: f.node, op: "compute", input: helper}}
}

func (s *attrState) validate() error {
	switch s.typ.Kind() {
	case reflect.Struct:
		if s.typ.Name() != "" && !strings.Contains(s.typ.Name(), "[") && s.typ.PkgPath() != leanImport {
			return nil
		}
	default:
		if validateAttributeType(s.typ) == nil {
			return nil
		}
	}
	return fmt.Errorf("unsupported state type %s: use a scalar or named struct", s.typ)
}

// initial renders the call that computes the first state.
func (s *attrState) initial(r *attrRender) (string, error) {
	name, fn, err := r.helper(s.initialize)
	if err != nil {
		return "", fmt.Errorf("initial state: %w", err)
	}
	if fn.IsVariadic() || fn.NumIn() != 1 || fn.In(0).PkgPath() != r.ast || fn.In(0).Name() != r.root {
		return "", fmt.Errorf("initial state: helper %s must take %s.%s", name, r.ast, r.root)
	}
	return name + "(program)", nil
}

// stateExpression renders the call of a rule that returns the attribute and the
// next state, and the type of the record that holds them.
func (r *attrRender) stateExpression(p *AttrSpec, v attrVariant, rule *attrRule, fields []string, state string) (string, reflect.Type, error) {
	name, fn, err := r.helper(rule.input)
	if err != nil {
		return "", nil, err
	}
	pkg := r.ctx.ImportPath
	if r.model != nil {
		pkg = r.model.importPath()
	}
	args := state + ".Threaded"
	if rule.op == "compute" {
		if fn.IsVariadic() || fn.NumIn() != 2 || fn.In(0) != p.state.typ ||
			fn.In(1).PkgPath() != pkg || fn.In(1).Name() != v.name || fn.In(1).Kind() != reflect.Struct {
			return "", nil, fmt.Errorf("helper %s must take the state and output variant %s", name, v.name)
		}
		prepared := append(append([]string(nil), fields...), p.attribute+":"+r.zero(p.typ))
		args += "," + v.name + "{" + strings.Join(prepared, ",") + "}"
	} else if fn.IsVariadic() || fn.NumIn() != 1 || fn.In(0) != p.state.typ {
		return "", nil, fmt.Errorf("helper %s must take only the state", name)
	}
	step, err := p.state.step(r, name, fn, p.typ)
	return name + "(" + args + ")", step, err
}

// step checks the result of a rule, a record with the attribute and the next state.
func (s *attrState) step(r *attrRender, name string, fn reflect.Type, attribute reflect.Type) (reflect.Type, error) {
	if fn.NumOut() == 1 && resultFrom(fn.Out(0), nil, r.ctx.Compiler.Diagnostics) {
		typ := lowerResultPayload(fn.Out(0))
		if typ.Kind() == reflect.Struct && typ.Name() != "" && !strings.Contains(typ.Name(), "[") && typ.NumField() == 2 {
			value, hasValue := typ.FieldByName("Attribute")
			state, hasState := typ.FieldByName("State")
			if hasValue && hasState && !value.Anonymous && !state.Anonymous && value.Type == attribute && state.Type == s.typ {
				return typ, nil
			}
		}
	}
	return nil, fmt.Errorf("helper %s must return a named struct with the fields Attribute (%s) and State (%s) in a compiler result", name, attribute, s.typ)
}
