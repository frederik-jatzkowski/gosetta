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
	upstream treeSpec
	scopes   map[*Type]bool
	rules    map[*Type]declaration
	err      error
}

type declaration struct {
	accessor string
	anchor   *Type
	after    bool
}

type defFactory struct{ upstream treeSpec }
type declarationsBlock struct{ rules []definitionRule }
type scopesBlock struct{ rules []definitionScope }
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

func (f defFactory) Pass(declarations declarationsBlock, scopes ...scopesBlock) *DefSpec {
	spec := &DefSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, scopes: make(map[*Type]bool), rules: make(map[*Type]declaration)}
	if len(scopes) > 1 {
		spec.fail(fmt.Errorf("definitions accept at most one scopes block"))
	}
	if len(scopes) == 1 {
		for _, scope := range scopes[0].rules {
			if _, exists := spec.scopes[scope.node]; exists {
				spec.fail(fmt.Errorf("duplicate scope rule for %s", scope.node))
			}
			spec.scopes[scope.node] = scope.independent
		}
	}
	for _, rule := range declarations.rules {
		spec.fail(rule.err)
		if _, exists := spec.rules[rule.node]; exists {
			spec.fail(fmt.Errorf("duplicate declaration rule for %s", rule.node))
		}
		spec.rules[rule.node] = rule.value
	}
	return spec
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

func (p *DefSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	if p.err != nil {
		return nil, p.err
	}

	if len(p.scopes) == 0 || len(p.rules) == 0 {
		return nil, fmt.Errorf("definition pass requires a scope and declaration rule")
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
	spec := defwriter.Spec{Package: ctx.Package, AST: tree.ast, Root: tree.root}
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
		namespace := model.namespace()
		spec.Assume = "//golean:assume preservesInput : ∀ program, " + namespace + ".Allows program (" + namespace + ".Observe Run program)"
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
		spec.Assume = ""
		spec.Sorts, spec.Imports = nil, nil
		types, err := defwriter.Render(spec)
		if err != nil {
			return nil, err
		}
		files = append(files, SourceFile{Filename: "model/types_gen.go", Source: types}, model.definitions(tree))
	}
	return files, nil
}
