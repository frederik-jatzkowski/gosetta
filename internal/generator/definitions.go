package generator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/defwriter"
)

type DefSpec struct {
	specSource
	upstream   treeSpec
	namespaces []string
	scopes     map[*Type][]namespaceScope
	rules      map[*Type]declaration
	err        error
}

type namespaceScope struct {
	namespace   string
	independent bool
}

type declaration struct {
	namespace string
	accessor  string
	anchor    *Type
	after     bool
}

type defFactory struct{ upstream treeSpec }
type declarationsBlock struct{ rules []definitionRule }
type scopesBlock struct{ rules []definitionScope }
type namespaceBlock struct {
	name         string
	declarations []definitionRule
	scopes       []definitionScope
}
type definitionScope struct {
	node        *Type
	independent bool
}
type visibilityBoundary struct {
	anchor *Type
	after  bool
}
type definitionRule struct {
	node  *Type
	value declaration
	err   error
}

// DefinitionFactory creates a factory for collecting definitions from a tree.
func (PassFactories) DefinitionFactory(upstream treeSpec) defFactory { return defFactory{upstream} }

// Namespace groups declarations and the scopes that their names belong to.
func (defFactory) Namespace(name string, declarations declarationsBlock, scopes scopesBlock) namespaceBlock {
	return namespaceBlock{name, declarations.rules, scopes.rules}
}

func (f defFactory) Pass(namespaces ...namespaceBlock) *DefSpec {
	spec := &DefSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, scopes: make(map[*Type][]namespaceScope), rules: make(map[*Type]declaration)}
	if len(namespaces) == 0 {
		spec.fail(fmt.Errorf("definition pass requires a namespace"))
	}
	for _, namespace := range namespaces {
		spec.add(namespace)
	}
	return spec
}

func (p *DefSpec) add(namespace namespaceBlock) {
	if namespace.name == "" {
		p.fail(fmt.Errorf("a namespace requires a name"))
	}
	if slices.Contains(p.namespaces, namespace.name) {
		p.fail(fmt.Errorf("duplicate namespace %q", namespace.name))
	}
	if len(namespace.scopes) == 0 || len(namespace.declarations) == 0 {
		p.fail(fmt.Errorf("namespace %q requires a scope and declaration rule", namespace.name))
	}
	p.namespaces = append(p.namespaces, namespace.name)
	for _, scope := range namespace.scopes {
		for _, other := range p.scopes[scope.node] {
			if other.namespace == namespace.name {
				p.fail(fmt.Errorf("duplicate scope rule for %s in namespace %q", scope.node, namespace.name))
			}
		}
		p.scopes[scope.node] = append(p.scopes[scope.node], namespaceScope{namespace.name, scope.independent})
	}
	for _, rule := range namespace.declarations {
		p.fail(rule.err)
		if _, exists := p.rules[rule.node]; exists {
			p.fail(fmt.Errorf("duplicate declaration rule for %s", rule.node))
		}
		rule.value.namespace = namespace.name
		p.rules[rule.node] = rule.value
	}
}

func (p *DefSpec) fail(err error) {
	if p.err == nil {
		p.err = err
	}
}
func (defFactory) Declarations(rules ...definitionRule) declarationsBlock {
	return declarationsBlock{rules}
}
func (defFactory) Scopes(rules ...definitionScope) scopesBlock { return scopesBlock{rules} }
func (defFactory) IndependentScope(node *Type) definitionScope {
	return definitionScope{node, true}
}
func (defFactory) ShadowingScope(node *Type) definitionScope {
	return definitionScope{node, false}
}
func (defFactory) Declare(node *Type, name *Func, visibility visibilityBoundary) definitionRule {
	if name == nil || name.Receiver != node {
		return definitionRule{node: node, err: fmt.Errorf("declaration for %s requires a generated string field accessor", node)}
	}
	return definitionRule{node: node, value: declaration{accessor: name.Name, anchor: visibility.anchor, after: visibility.after}}
}
func (defFactory) VisibleAfter(node *Type) visibilityBoundary {
	return visibilityBoundary{node, true}
}
func (defFactory) VisibleIn(node *Type) visibilityBoundary {
	return visibilityBoundary{anchor: node}
}

func (p *DefSpec) render(ctx stageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *DefSpec) generate(ctx stageContext, model *passModel) ([]SourceFile, error) {
	if p.err != nil {
		return nil, p.err
	}

	nodes := make([]*Type, 0, len(p.scopes)+len(p.rules))
	for typ := range p.scopes {
		nodes = append(nodes, typ)
	}
	for typ := range p.rules {
		nodes = append(nodes, typ)
	}
	tree, err := prepareTreePass(ctx, p.upstream, nodes)
	if err != nil {
		return nil, err
	}
	spec := defwriter.Spec{Package: ctx.Package, AST: tree.ast, Root: tree.root, Namespaces: p.namespaces}
	variants := map[string]bool{}
	for _, sort := range tree.sorts {
		for _, variant := range sort.variants {
			variants[variant.name] = true
		}
	}
	check := func(typ *Type) error {
		if typ.PkgPath() != tree.ast || !variants[typ.Name()] {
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
	zeros := ""
	for _, sort := range tree.sorts {
		out := defwriter.Sort{Name: sort.name, Enum: sort.enum}
		for _, rule := range sort.variants {
			v := defwriter.Variant{Name: rule.name, HasSpan: rule.hasSpan()}
			for _, f := range rule.fields {
				if f.sort != "" {
					child := defwriter.Child{Field: f.name, Sort: f.sort, List: f.list, Optional: f.optional}
					if f.optional {
						child.Zero = tree.inputZero(f.sort)
						zeros += child.Zero
					}
					v.Children = append(v.Children, child)
				}
			}
			for typ, scopes := range p.scopes {
				if typ.Name() != v.Name {
					continue
				}
				for _, scope := range scopes {
					v.Scopes = append(v.Scopes, defwriter.Scope{Namespace: scope.namespace, Independent: scope.independent})
				}
			}
			for typ, decl := range p.rules {
				if typ.Name() != v.Name {
					continue
				}
				v.Namespace, v.Accessor, v.Anchor, v.After = decl.namespace, decl.accessor, decl.anchor.Name(), decl.after
				valid := false
				for _, f := range rule.fields {
					if "Use"+f.name == v.Accessor && f.typ == "string" {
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
	for _, path := range slices.Sorted(maps.Keys(tree.imports)) {
		if alias := tree.imports[path]; strings.HasPrefix(alias, "dep") && strings.Contains(zeros, alias+".") {
			spec.Imports = append(spec.Imports, defwriter.Import{Alias: alias, Path: path})
		}
	}
	if model != nil {
		spec.ModelImport = model.importPath()
	}
	body, err := defwriter.Render(spec)
	if err != nil {
		return nil, err
	}
	files := []SourceFile{{Filename: "pass_gen.go", Source: measureRecursion(body)}}
	if model != nil {
		spec.Package += "model"
		spec.ModelOnly = true
		spec.ModelImport = ""
		spec.Sorts, spec.Imports = nil, nil
		types, err := defwriter.Render(spec)
		if err != nil {
			return nil, err
		}
		files = append(files, SourceFile{Filename: "model/types_gen.go", Source: types})
	}
	return files, nil
}
