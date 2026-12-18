package gosetta

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	transformruntime "github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

// TransformStep is the value and rewrite status from one tree traversal.
type TransformStep[T any] = transformruntime.Step[T]

// TransformSpec describes an endomorphic tree pass.
type TransformSpec struct {
	upstream treeSpec
	driver   transformDriver
	rules    transformRules
}

type transformFactory struct{ upstream treeSpec }
type transformTraversal uint8

const (
	transformTopDown transformTraversal = iota + 1
	transformBottomUp
)

type transformDriver struct{ traversal transformTraversal }
type transformRule struct {
	sort   reflect.Type
	helper any
}
type transformRules struct{ entries []transformRule }

// NewTransformPassFactory creates a factory for a pass over an existing tree.
func NewTransformPassFactory(upstream treeSpec) transformFactory {
	return transformFactory{upstream: upstream}
}

// TopDown tries the rule before traversing the original children.
func (transformFactory) TopDown() transformTraversal { return transformTopDown }

// BottomUp tries the rule after rebuilding the node with transformed children.
func (transformFactory) BottomUp() transformTraversal { return transformBottomUp }

func (transformFactory) Driver(traversal transformTraversal) transformDriver {
	return transformDriver{traversal: traversal}
}

// Rewrite registers a sort-level helper. Some replaces the subtree and counts
// as a rewrite. None declines the rewrite.
func (transformFactory) Rewrite[S any](helper func(S) lean.Option[S]) transformRule {
	return transformRule{sort: reflect.TypeFor[S](), helper: helper}
}

func (transformFactory) Rules(rules ...transformRule) transformRules {
	return transformRules{entries: rules}
}

func (f transformFactory) Pass(driver transformDriver, rules transformRules) *TransformSpec {
	return &TransformSpec{upstream: f.upstream, driver: driver, rules: rules}
}

func (p *TransformSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *TransformSpec) generate(ctx StageContext, model *leanPassModel) ([]SourceFile, error) {
	if p.driver.traversal != transformTopDown && p.driver.traversal != transformBottomUp {
		return nil, fmt.Errorf("transform requires a traversal strategy")
	}
	sorts := make([]reflect.Type, 0, len(p.rules.entries))
	for _, rule := range p.rules.entries {
		sorts = append(sorts, rule.sort)
	}
	r, err := prepareTreePassFor(ctx, p.upstream, sorts, model != nil, true)
	if err != nil {
		return nil, err
	}
	goRules, leanRules := map[string]string{}, map[string]string{}
	for _, rule := range p.rules.entries {
		name := rule.sort.Name()
		if _, exists := goRules[name]; exists {
			return nil, fmt.Errorf("duplicate transform rule for %s", name)
		}
		path, _, err := leanCallable(rule.helper)
		if err != nil {
			return nil, err
		}
		if path != ctx.ImportPath+"/model" {
			return nil, fmt.Errorf("transform helper for %s must be declared in %s/model", name, ctx.ImportPath)
		}
		goRules[name], _, err = r.helper(rule.helper)
		if err != nil {
			return nil, err
		}
		if model != nil {
			leanRules[name], err = model.helper(rule.helper)
			if err != nil {
				return nil, err
			}
		}
	}
	files := p.renderGo(r, goRules, model)
	if model != nil {
		leanFile, err := model.transform(r, leanRules, p.driver.traversal)
		if err != nil {
			return nil, err
		}
		files = append(files, leanFile)
	}
	return files, nil
}

func (p *TransformSpec) renderGo(r *attrRender, rules map[string]string, model *leanPassModel) []SourceFile {
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
	step := r.qualifier("github.com/frederik-jatzkowski/gosetta/pkg/transform") + "Step"
	for _, sort := range r.sorts {
		result := step + "[ast." + sort.name + "]"
		fmt.Fprintf(&out, "\nfunc walk%s(input ast.%s) %s {\n", sort.name, sort.name, result)
		rule := rules[sort.name]
		if p.driver.traversal == transformTopDown && rule != "" {
			renderTransformMatch(&out, rule, "input", result)
		}
		if p.driver.traversal == transformBottomUp && rule != "" {
			fmt.Fprintf(&out, "rebuilt := rebuild%s(input)\n", sort.name)
			renderTransformMatch(&out, rule, "rebuilt.Value", result)
			out.WriteString("return rebuilt\n}\n")
			fmt.Fprintf(&out, "\nfunc rebuild%s(input ast.%s) %s {\n", sort.name, sort.name, result)
		}
		if sort.enum {
			out.WriteString("switch node := input.Case().(type) {\n")
		} else {
			out.WriteString("node := input\n")
		}
		for _, variant := range sort.variants {
			if sort.enum {
				fmt.Fprintf(&out, "case ast.%s:\n", variant.name)
			}
			renderTransformVariant(&out, sort, variant, result)
		}
		if sort.enum {
			fmt.Fprintf(&out, "}\nreturn %s{Value: input}\n", result)
		}
		out.WriteString("}\n")
	}
	for _, sort := range transformListSorts(r.sorts) {
		typ := "lean.List[ast." + sort + "]"
		fmt.Fprintf(&out, `func walk%sList(input %s) %s[%s] {
 reversed := lean.FoldList(input, %s[%s]{}, func(node ast.%s, acc %s[%s]) %s[%s] {
  child := walk%s(node)
  return %s[%s]{Value: lean.Cons(child.Value, acc.Value), Changed: acc.Changed || child.Changed}
 })
 return %s[%s]{Value: lean.FoldList(reversed.Value, %s{}, lean.Cons[ast.%s]), Changed: reversed.Changed}
}
`, sort, typ, step, typ, step, typ, sort, step, typ, step, typ, sort, step, typ, step, typ, typ, sort)
	}
	root := "ast." + r.root
	fmt.Fprintf(&out, "\n// Run transforms one tree.\nfunc Run(program %s) %s[%s] { return walk%s(program) }\n", root, step, root, r.root)
	if model != nil {
		fmt.Fprintf(&out, "\n// Apply returns the transformed tree.\n//\n//golean:assume matchesModel : ∀ program, Apply program = (%s.Run program).1\nfunc Apply(program %s) %s { return Run(program).Value }\n", model.namespace(), root, root)
	}
	return r.file(out.String())
}

func renderTransformMatch(out *strings.Builder, rule, input, result string) {
	fmt.Fprintf(out, "replacement := %s(%s)\nif replacement.IsSome() { return %s{Value: replacement.UnwrapOr(%s), Changed: true} }\n", rule, input, result, input)
}

func renderTransformVariant(out *strings.Builder, sort attrSort, variant attrVariant, result string) {
	var changed []string
	for _, field := range variant.fields {
		if field.sort == "" {
			continue
		}
		walker := "walk" + field.sort
		if field.list {
			walker += "List"
		}
		child := "child" + field.name
		fmt.Fprintf(out, "%s := %s(node.%s)\nnode.%s = %s.Value\n", child, walker, field.name, field.name, child)
		changed = append(changed, child+".Changed")
	}
	value := "node"
	if sort.enum {
		value = "ast.New" + sort.name + variant.name + "(node)"
	}
	fmt.Fprintf(out, "return %s{Value: %s", result, value)
	if len(changed) != 0 {
		fmt.Fprintf(out, ", Changed: %s", strings.Join(changed, " || "))
	}
	out.WriteString("}\n")
}

func transformListSorts(sorts []attrSort) []string {
	var names []string
	seen := map[string]bool{}
	for _, sort := range sorts {
		for _, variant := range sort.variants {
			for _, field := range variant.fields {
				if field.list && !seen[field.sort] {
					seen[field.sort] = true
					names = append(names, field.sort)
				}
			}
		}
	}
	return names
}
