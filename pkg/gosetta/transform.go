//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	transformruntime "github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

// TransformStep is the value and rewrite status from one tree traversal.
type TransformStep[T any] = transformruntime.Step[T]

// TransformSpec describes an endomorphic tree pass.
type TransformSpec struct {
	specSource
	upstream treeSpec
	driver   transformDriver
	rules    transformRules
	abstract bool
}

// Abstract models the entire transform as a typed contract.
func (p *TransformSpec) Abstract() *TransformSpec {
	p.abstract = true
	return p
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
	index  indexInput
	input  reflect.Type
}
type transformRules struct{ entries []transformRule }

// TransformFactory creates a factory for a pass over an existing tree.
func (PassFactories) TransformFactory(upstream treeSpec) transformFactory {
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

func (transformFactory) FromIndex[S, I any](producer indexProducer, rewrite func(I, S) lean.Option[S]) transformRule {
	return transformRule{sort: reflect.TypeFor[S](), helper: rewrite, index: indexFrom(producer), input: reflect.TypeFor[I]()}
}

func (transformFactory) Rules(rules ...transformRule) transformRules {
	return transformRules{entries: rules}
}

func (f transformFactory) Pass(driver transformDriver, rules transformRules) *TransformSpec {
	return &TransformSpec{specSource: captureSpecSource().withCompiler(f.upstream), upstream: f.upstream, driver: driver, rules: rules}
}

func (p *TransformSpec) render(ctx stageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *TransformSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	if p.driver.traversal != transformTopDown && p.driver.traversal != transformBottomUp {
		return nil, fmt.Errorf("transform requires a traversal strategy")
	}
	sorts := make([]reflect.Type, 0, len(p.rules.entries))
	for _, rule := range p.rules.entries {
		sorts = append(sorts, rule.sort)
	}
	r, err := prepareTreePassFor(ctx, p.upstream, sorts, true)
	if err != nil {
		return nil, err
	}
	r.model = model
	goRules, leanRules := map[string]string{}, map[string]string{}
	arguments := transformArguments{}
	for _, rule := range p.rules.entries {
		name := rule.sort.Name()
		if _, exists := goRules[name]; exists {
			return nil, fmt.Errorf("duplicate transform rule for %s", name)
		}
		path, _, err := leanCallable(rule.helper)
		if err != nil {
			return nil, err
		}
		if !p.abstract && path != ctx.ImportPath+"/model" {
			return nil, fmt.Errorf("transform helper for %s must be declared in %s/model", name, ctx.ImportPath)
		}
		goRules[name], _, err = r.helper(rule.helper)
		if err != nil {
			return nil, err
		}
		if model != nil && !p.abstract {
			leanRules[name], err = model.helper(rule.helper)
			if err != nil {
				return nil, err
			}
		}
		if rule.input != nil {
			input, err := arguments.bind(r, rule)
			if err != nil {
				return nil, err
			}
			goRules[name] += "(" + input + ", "
			leanRules[name] += " " + input
		} else {
			goRules[name] += "("
		}
	}
	files := p.renderGo(r, goRules, model, arguments)
	if model != nil && p.abstract {
		tree := leanGoName(r.ast, r.root)
		files = append(files, model.abstractPass(passContract{
			input: tree, output: tree, inputModule: model.dependencyModule(r.ast),
			inputs: arguments.passInputs(model), infallible: true,
		}))
	} else if model != nil {
		leanFile, err := model.transform(r, leanRules, p.driver.traversal, arguments)
		if err != nil {
			return nil, err
		}
		files = append(files, leanFile)
	}
	return files, nil
}

type transformArguments struct {
	names  []string
	types  []reflect.Type
	stages []string
}

func (a *transformArguments) bind(r *attrRender, rule transformRule) (string, error) {
	if rule.index.spec == nil {
		return "", fmt.Errorf("invalid transform index dependency %q", rule.index.stage)
	}
	info, _, name, err := rule.index.spec.indexInfo()
	if err != nil {
		return "", err
	}
	path, err := r.indexOwner(rule.index.stage, rule.index.spec)
	if err != nil {
		return "", err
	}
	if info.key == nil || rule.input.Name() != name || rule.input.PkgPath() != path {
		return "", fmt.Errorf("transform index %q has incompatible type %s", rule.index.stage, rule.input)
	}
	for i, stage := range a.stages {
		if stage == rule.index.stage {
			if a.types[i] != rule.input {
				return "", fmt.Errorf("conflicting transform index types for %q", stage)
			}
			return a.names[i], nil
		}
	}
	arg := fmt.Sprintf("index%d", len(a.names))
	a.names = append(a.names, arg)
	a.types = append(a.types, rule.input)
	a.stages = append(a.stages, rule.index.stage)
	return arg, nil
}

func (a transformArguments) passInputs(model *leanPassModel) []passInput {
	inputs := make([]passInput, len(a.names))
	for i, name := range a.names {
		typ := a.types[i]
		inputs[i] = passInput{name, leanGoName(typ.PkgPath(), typ.Name()), model.dependencyModule(typ.PkgPath())}
	}
	return inputs
}

func (a transformArguments) goArgs(r *attrRender) (params, args string) {
	for i, name := range a.names {
		params += ", " + name + " " + r.typeName(a.types[i])
		args += ", " + name
	}
	return params, args
}

func (p *TransformSpec) renderGo(r *attrRender, rules map[string]string, model *leanPassModel, arguments transformArguments) []SourceFile {
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
	step := r.qualifier("github.com/frederik-jatzkowski/gosetta/pkg/transform") + "Step"
	params, args := arguments.goArgs(r)
	for _, sort := range r.sorts {
		if rules[sort.name] != "" && sort.hasSpan() {
			renderInheritSpan(&out, r, sort)
		}
		result := step + "[ast." + sort.name + "]"
		fmt.Fprintf(&out, "\nfunc walk%s(input ast.%s%s) %s {\n", sort.name, sort.name, params, result)
		rule := rules[sort.name]
		if p.driver.traversal == transformTopDown && rule != "" {
			renderTransformMatch(&out, sort, rule, "input", result)
		}
		if p.driver.traversal == transformBottomUp && rule != "" {
			fmt.Fprintf(&out, "rebuilt := rebuild%s(input%s)\n", sort.name, args)
			renderTransformMatch(&out, sort, rule, "rebuilt.Value", result)
			out.WriteString("return rebuilt\n}\n")
			fmt.Fprintf(&out, "\nfunc rebuild%s(input ast.%s%s) %s {\n", sort.name, sort.name, params, result)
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
			renderTransformVariant(&out, sort, variant, result, args)
		}
		if sort.enum {
			fmt.Fprintf(&out, "}\nreturn %s{Value: input}\n", result)
		}
		out.WriteString("}\n")
	}
	for _, sort := range listSorts(r.sorts) {
		typ := "lean.List[ast." + sort + "]"
		fmt.Fprintf(&out, `func walk%sList(input %s%s) %s[%s] {
 reversed := lean.FoldList(input, %s[%s]{}, func(node ast.%s, acc %s[%s]) %s[%s] {
  child := walk%s(node%s)
  return %s[%s]{Value: lean.Cons(child.Value, acc.Value), Changed: acc.Changed || child.Changed}
 })
 return %s[%s]{Value: lean.FoldList(reversed.Value, %s{}, lean.Cons[ast.%s]), Changed: reversed.Changed}
}
`, sort, typ, params, step, typ, step, typ, sort, step, typ, step, typ, sort, args, step, typ, step, typ, typ, sort)
	}
	for _, sort := range optionalSorts(r.sorts) {
		typ := "lean.Option[ast." + sort + "]"
		fmt.Fprintf(&out, `func %[1]s(input %[2]s%[3]s) %[4]s[%[2]s] {
 if !input.IsSome() { return %[4]s[%[2]s]{Value: input} }
 child := walk%[5]s(input.UnwrapOr(ast.%[5]s{})%[6]s)
 return %[4]s[%[2]s]{Value: lean.Some(child.Value), Changed: child.Changed}
}
`, optionalWalker(sort), typ, params, step, sort, args)
	}
	root := "ast." + r.root
	fmt.Fprintf(&out, "\n// Run transforms one tree.\nfunc Run(program %s%s) %s[%s] { return walk%s(program%s) }\n", root, params, step, root, r.root, args)
	if model != nil {
		leanArgs := leanArgs(arguments.names)
		assume := fmt.Sprintf("//golean:assume matchesModel : ∀ program%s, Apply program%s = (%s.Run program%s).1", leanArgs, leanArgs, model.namespace(), leanArgs)
		if p.abstract {
			assume = model.abstractAssume("Apply", arguments.passInputs(model))
		}
		fmt.Fprintf(&out, "\n// Apply returns the transformed tree.\n//\n%s\nfunc Apply(program %s%s) %s { return Run(program%s).Value }\n", assume, root, params, root, args)
	}
	return r.file(out.String())
}

func renderTransformMatch(out *strings.Builder, sort attrSort, rule, input, result string) {
	value := "replacement.UnwrapOr(" + input + ")"
	if sort.hasSpan() {
		value = "inheritSpan" + sort.name + "(" + value + ", " + input + ")"
	}
	fmt.Fprintf(out, "replacement := %s%s)\nif replacement.IsSome() { return %s{Value: %s, Changed: true} }\n", rule, input, result, value)
}

func (s attrSort) hasSpan() bool {
	return slices.ContainsFunc(s.variants, attrVariant.hasSpan)
}

// renderInheritSpan gives a replacement without a span the span of the node it replaces.
func renderInheritSpan(out *strings.Builder, r *attrRender, sort attrSort) {
	span := r.spanType()
	name := "ast." + sort.name
	if !sort.enum {
		fmt.Fprintf(out, "\nfunc inheritSpan%s(replacement, original %s) %s {\nif !replacement.Span.IsSome() { replacement.Span = original.Span }\nreturn replacement\n}\n", sort.name, name, name)
		return
	}
	var spans, cases strings.Builder
	for _, variant := range sort.variants {
		if !variant.hasSpan() {
			continue
		}
		fmt.Fprintf(&spans, "case ast.%s:\nreturn node.Span\n", variant.name)
		fmt.Fprintf(&cases, "case ast.%s:\nif !node.Span.IsSome() {\nnode.Span = spanOf%s(original)\nreturn ast.New%s%s(node)\n}\n", variant.name, sort.name, sort.name, variant.name)
	}
	fmt.Fprintf(out, "\nfunc spanOf%s(input %s) %s {\nswitch node := input.Case().(type) {\n%s}\nreturn lean.None[gosetta.SourceSpan]()\n}\n", sort.name, name, span, spans.String())
	fmt.Fprintf(out, "\nfunc inheritSpan%s(replacement, original %s) %s {\nswitch node := replacement.Case().(type) {\n%s}\nreturn replacement\n}\n", sort.name, name, name, cases.String())
}

func renderTransformVariant(out *strings.Builder, sort attrSort, variant attrVariant, result, args string) {
	var changed []string
	for _, field := range variant.fields {
		if field.sort == "" {
			continue
		}
		walker := "walk" + field.sort
		if field.list {
			walker += "List"
		}
		if field.optional {
			walker = optionalWalker(field.sort)
		}
		child := "child" + field.name
		fmt.Fprintf(out, "%s := %s(node.%s%s)\nnode.%s = %s.Value\n", child, walker, field.name, args, field.name, child)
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

// Generate writes the artifacts owned by this spec.
func (p *TransformSpec) Generate() error { return generateOwned(p) }
