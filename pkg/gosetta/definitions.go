package gosetta

import (
	"fmt"
	"reflect"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/defwriter"
)

type DefSpec struct {
	syntax *SyntaxSpec
	scopes map[reflect.Type]bool
	rules  map[reflect.Type]declaration
	err    error
}

type declaration struct {
	accessor string
	anchor   reflect.Type
	after    bool
}

// NewDefPass derives a definition traversal from an upstream grammar.
func NewDefPass(syntax *SyntaxSpec) *DefSpec {
	return &DefSpec{syntax: syntax, scopes: make(map[reflect.Type]bool), rules: make(map[reflect.Type]declaration)}
}

func (p *DefSpec) fail(err error) {
	if p.err == nil {
		p.err = err
	}
}

// IndependentScope starts a scope without a parent binding frame.
func (p *DefSpec) IndependentScope[T any]() *DefSpec { return p.scope(reflect.TypeFor[T](), true) }

// ShadowingScope starts a scope whose parent remains visible.
func (p *DefSpec) ShadowingScope[T any]() *DefSpec { return p.scope(reflect.TypeFor[T](), false) }

func (p *DefSpec) scope(typ reflect.Type, independent bool) *DefSpec {
	if _, exists := p.scopes[typ]; exists {
		p.fail(fmt.Errorf("duplicate scope rule for %s", typ))
	}
	p.scopes[typ] = independent
	return p
}

// DeclarationRule awaits a visibility boundary for one declaration variant.
type DeclarationRule struct {
	pass     *DefSpec
	node     reflect.Type
	accessor string
	err      error
}

// Declare selects a generated string accessor on the declaration payload.
func (p *DefSpec) Declare[T any](name func(T) string) DeclarationRule {
	node := reflect.TypeFor[T]()
	rule := DeclarationRule{pass: p, node: node}
	pointer := reflect.ValueOf(name).Pointer()
	for i := 0; i < node.NumMethod(); i++ {
		method := node.Method(i)
		if pointer != 0 && method.Func.Pointer() == pointer {
			rule.accessor = method.Name
			return rule
		}
	}
	rule.err = fmt.Errorf("declaration for %s requires a generated string field accessor", node)
	return rule
}

// VisibleAfter activates the binding on exit from the nearest matching anchor.
func (r DeclarationRule) VisibleAfter[T any]() DeclarationEnd {
	return DeclarationEnd{r, reflect.TypeFor[T](), true}
}

// VisibleIn activates the binding on entry to the nearest matching anchor.
func (r DeclarationRule) VisibleIn[T any]() DeclarationEnd {
	return DeclarationEnd{r, reflect.TypeFor[T](), false}
}

type DeclarationEnd struct {
	rule   DeclarationRule
	anchor reflect.Type
	after  bool
}

func (end DeclarationEnd) EndDeclare() *DefSpec {
	r := end.rule
	if r.err != nil {
		r.pass.fail(r.err)
	}

	if _, exists := r.pass.rules[r.node]; exists {
		r.pass.fail(fmt.Errorf("duplicate declaration rule for %s", r.node))
	}
	r.pass.rules[r.node] = declaration{accessor: r.accessor, anchor: end.anchor, after: end.after}
	return r.pass
}

// Generate renders the immutable definition table and traversal.
func (p *DefSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	if p.err != nil {
		return nil, p.err
	}
	if p.syntax == nil {
		return nil, fmt.Errorf("definition pass requires an upstream syntax spec")
	}
	g, err := p.syntax.compileGrammar()
	if err != nil {
		return nil, err
	}
	if len(p.scopes) == 0 || len(p.rules) == 0 {
		return nil, fmt.Errorf("definition pass requires a scope and declaration rule")
	}
	var ast string
	for typ := range p.scopes {
		if ast != "" && ast != typ.PkgPath() {
			return nil, fmt.Errorf("scope rules must use variants from one AST package")
		}
		ast = typ.PkgPath()
	}
	astFound := false
	for _, dep := range ctx.Dependencies {
		if dep.ImportPath == ast {
			astFound = true
		}
	}
	if !astFound || ast == "" {
		return nil, fmt.Errorf("definition pass requires the upstream AST stage as a direct dependency")
	}
	spec := defwriter.Spec{Package: ctx.Package, AST: ast, Root: g.Start}
	variants := map[string]bool{}
	for _, rule := range g.Statements {
		variants[rule.Variant] = true
	}
	check := func(typ reflect.Type) error {
		if typ.PkgPath() != ast || !variants[typ.Name()] {
			return fmt.Errorf("%s is not an upstream AST variant", typ)
		}
		return nil
	}
	for typ := range p.scopes {
		if err := check(typ); err != nil {
			return nil, err
		}
	}
	for typ, rule := range p.rules {
		if err := check(typ); err != nil {
			return nil, err
		}
		if err := check(rule.anchor); err != nil {
			return nil, err
		}
	}
	for _, sort := range g.Sorts {
		out := defwriter.Sort{Name: sort.Name}
		for _, rule := range g.Statements {
			if rule.Left != sort.Name {
				continue
			}
			v := defwriter.Variant{Name: rule.Variant}
			for _, f := range rule.Fields {
				if f.TokenField == "" {
					v.Children = append(v.Children, defwriter.Child{Field: f.Name, Sort: rule.Right[f.Position]})
				}
			}
			for typ, independent := range p.scopes {
				if typ.Name() == v.Name {
					v.Scope = true
					v.Independent = independent
				}
			}
			for typ, decl := range p.rules {
				if typ.Name() != v.Name {
					continue
				}
				v.Accessor, v.Anchor, v.After = decl.accessor, decl.anchor.Name(), decl.after
				valid := false
				for _, f := range rule.Fields {
					if "Use"+f.Name == v.Accessor && f.ValueType == "string" {
						valid = true
					}
				}
				if !valid {
					return nil, fmt.Errorf("declaration for %s requires a generated string field accessor", typ)
				}
			}
			out.Variants = append(out.Variants, v)
		}
		spec.Sorts = append(spec.Sorts, out)
	}
	body, err := defwriter.Render(spec)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "symbols_gen.go", Source: body}}, nil
}
