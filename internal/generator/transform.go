package generator

import (
	"fmt"
	"slices"
	"strings"
)

// TransformSpec describes an endomorphic tree pass.
type TransformSpec struct {
	specSource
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
	sort   *Type
	helper any
	index  indexInput
	input  *Type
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
func (transformFactory) Rewrite(sort *Type, helper *Func) transformRule {
	return transformRule{sort: sort, helper: helper}
}

func (transformFactory) FromIndex(sort, index *Type, producer indexProducer, rewrite *Func) transformRule {
	return transformRule{sort: sort, helper: rewrite, index: indexFrom(producer), input: index}
}

func (transformFactory) Rules(rules ...transformRule) transformRules {
	return transformRules{entries: rules}
}

func (f transformFactory) Pass(driver transformDriver, rules transformRules) *TransformSpec {
	return &TransformSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, driver: driver, rules: rules}
}

func (p *TransformSpec) render(ctx stageContext) ([]SourceFile, error) {
	if p.driver.traversal != transformTopDown && p.driver.traversal != transformBottomUp {
		return nil, fmt.Errorf("transform requires a traversal strategy")
	}
	sorts := make([]*Type, 0, len(p.rules.entries))
	for _, rule := range p.rules.entries {
		sorts = append(sorts, rule.sort)
	}
	r, err := prepareTreePassFor(ctx, p.upstream, sorts, true)
	if err != nil {
		return nil, err
	}
	goRules := map[string]string{}
	arguments := transformArguments{}
	for _, rule := range p.rules.entries {
		name := rule.sort.Name()
		if _, exists := goRules[name]; exists {
			return nil, fmt.Errorf("duplicate transform rule for %s", name)
		}
		goRules[name], _, err = r.helper(rule.helper)
		if err != nil {
			return nil, err
		}
		if rule.input != nil {
			input, err := arguments.bind(r, rule)
			if err != nil {
				return nil, err
			}
			goRules[name] += "(" + input + ", "
		} else {
			goRules[name] += "("
		}
	}
	return p.renderGo(r, goRules, arguments), nil
}

type transformArguments struct {
	names  []string
	types  []*Type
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

func (a transformArguments) goArgs(r *attrRender) (params, args string) {
	for i, name := range a.names {
		params += ", " + name + " " + r.typeName(a.types[i])
		args += ", " + name
	}
	return params, args
}

func (p *TransformSpec) renderGo(r *attrRender, rules map[string]string, arguments transformArguments) []SourceFile {
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
	params, args := arguments.goArgs(r)
	stepType := func(sort string) string {
		if sort == r.root {
			return "Step"
		}
		return "step" + sort
	}
	for _, sort := range r.sorts {
		if rules[sort.name] != "" && sort.hasSpan() {
			renderInheritSpan(&out, r, sort)
		}
		step := stepType(sort.name)
		renderStep(&out, step, "ast."+sort.name)
		rule := rules[sort.name]
		done := func(value, changed string) string {
			result := fmt.Sprintf("%s{Value: %s, Changed: %s}", step, value, changed)
			if rule != "" && p.driver.traversal == transformBottomUp {
				return "rewrite" + sort.name + "(" + result + args + ")"
			}
			return result
		}
		if rule != "" && p.driver.traversal == transformBottomUp {
			fmt.Fprintf(&out, "\nfunc rewrite%s(rebuilt %s%s) %s {\n", sort.name, step, params, step)
			renderTransformMatch(&out, sort, rule, "rebuilt.Value", step)
			out.WriteString("return rebuilt\n}\n")
		}
		fmt.Fprintf(&out, "\nfunc walk%s(input ast.%s%s) %s {\n", sort.name, sort.name, params, step)
		if rule != "" && p.driver.traversal == transformTopDown {
			renderTransformMatch(&out, sort, rule, "input", step)
		}
		usesNode := slices.ContainsFunc(sort.variants, func(v attrVariant) bool {
			return slices.ContainsFunc(v.fields, func(f attrField) bool { return f.sort != "" })
		})
		switch {
		case sort.enum && usesNode:
			out.WriteString("switch node := input.Case().(type) {\n")
		case sort.enum:
			out.WriteString("switch input.Case().(type) {\n")
		case usesNode:
			out.WriteString("node := input\n")
		}
		for _, variant := range sort.variants {
			if sort.enum {
				fmt.Fprintf(&out, "case ast.%s:\n", variant.name)
			}
			renderTransformVariant(&out, sort, variant, done, args)
		}
		if sort.enum {
			fmt.Fprintf(&out, "}\nreturn %s{Value: input, Changed: false}\n", step)
		}
		out.WriteString("}\n")
	}
	// The names of the helpers start with their kind, so that they differ for any
	// two sorts. The state of a list step also carries the indexes for the walker.
	var stateFields, stateArgs, stateValues, initial string
	for i, name := range arguments.names {
		field := strings.ToUpper(name[:1]) + name[1:]
		stateFields += field + " " + r.typeName(arguments.types[i]) + "\n"
		stateArgs += ", state." + field
		stateValues += ", " + field + ": state." + field
		initial += ", " + field + ": " + name
	}
	for _, sort := range listSorts(r.sorts) {
		fmt.Fprintf(&out, `
type items%[1]s struct {
	Value   lean.List[ast.%[1]s]
	Changed bool
	%[2]s}
func item%[1]s(node ast.%[1]s, state items%[1]s) items%[1]s {
	child := walk%[1]s(node%[3]s)
	return items%[1]s{Value: lean.Cons(child.Value, state.Value), Changed: state.Changed || child.Changed%[4]s}
}
func prepend%[1]s(node ast.%[1]s, nodes lean.List[ast.%[1]s]) lean.List[ast.%[1]s] {
	return lean.Cons(node, nodes)
}
func list%[1]s(input lean.List[ast.%[1]s]%[5]s) items%[1]s {
	state := lean.FoldList(input, items%[1]s{Value: lean.List[ast.%[1]s]{}, Changed: false%[6]s}, item%[1]s)
	return items%[1]s{Value: lean.FoldList(state.Value, lean.List[ast.%[1]s]{}, prepend%[1]s), Changed: state.Changed%[4]s}
}
`, sort, stateFields, stateArgs, stateValues, params, initial)
	}
	for _, sort := range optionalSorts(r.sorts) {
		fmt.Fprintf(&out, `
type maybe%[1]s struct {
	Value   lean.Option[ast.%[1]s]
	Changed bool
}
func %[2]s(input lean.Option[ast.%[1]s]%[3]s) maybe%[1]s {
	if input.IsSome() {
		child := walk%[1]s(input.UnwrapOr(%[4]s)%[5]s)
		return maybe%[1]s{Value: lean.Some(child.Value), Changed: child.Changed}
	}
	return maybe%[1]s{Value: input, Changed: false}
}
`, sort, optionalWalker(sort), params, r.inputZero(sort), args)
	}
	fmt.Fprintf(&out, "\n// Run transforms one tree.\n//\n//golean:export\nfunc Run(program ast.%s%s) Step { return walk%s(program%s) }\n", r.root, params, r.root, args)
	return r.file(measureRecursion(out.String()))
}

// renderStep writes the result type of a traversal. The exported one belongs to
// the whole tree.
func renderStep(out *strings.Builder, name, tree string) {
	out.WriteString("\n")
	if name == "Step" {
		out.WriteString("// Step is a tree and whether any rule rewrote it.\n")
	}
	fmt.Fprintf(out, "type %s struct {\nValue %s\nChanged bool\n}\n", name, tree)
}

func renderTransformMatch(out *strings.Builder, sort attrSort, rule, input, step string) {
	value := "replacement.UnwrapOr(" + input + ")"
	if sort.hasSpan() {
		value = "inheritSpan" + sort.name + "(" + value + ", " + input + ")"
	}
	fmt.Fprintf(out, "replacement := %s%s)\nif replacement.IsSome() { return %s{Value: %s, Changed: true} }\n", rule, input, step, value)
}

func (s attrSort) hasSpan() bool {
	return slices.ContainsFunc(s.variants, attrVariant.hasSpan)
}

// renderInheritSpan gives a replacement without a span the span of the node it replaces.
func renderInheritSpan(out *strings.Builder, r *attrRender, sort attrSort) {
	span := r.spanType()
	name := "ast." + sort.name
	if !sort.enum {
		fmt.Fprintf(out, "\nfunc inheritSpan%s(replacement, original %s) %s {\nif replacement.Span.IsSome() { return replacement }\nreturn %s\n}\n", sort.name, name, name, sort.variants[0].literal(name, func(f attrField) string {
			if f.span {
				return "original.Span"
			}
			return "replacement." + f.name
		}))
		return
	}
	var spans, cases strings.Builder
	for _, variant := range sort.variants {
		if !variant.hasSpan() {
			fmt.Fprintf(&spans, "case ast.%s:\nreturn %s{}\n", variant.name, span)
			fmt.Fprintf(&cases, "case ast.%s:\nreturn replacement\n", variant.name)
			continue
		}
		fmt.Fprintf(&spans, "case ast.%s:\nreturn node.Span\n", variant.name)
		fmt.Fprintf(&cases, "case ast.%s:\nif !node.Span.IsSome() { return ast.New%s%s(%s) }\n", variant.name, sort.name, variant.name, variant.literal("ast."+variant.name, func(f attrField) string {
			if f.span {
				return "spanOf" + sort.name + "(original)"
			}
			return "node." + f.name
		}))
	}
	fmt.Fprintf(out, "\nfunc spanOf%s(input %s) %s {\nswitch node := input.Case().(type) {\n%s}\nreturn lean.None[gosetta.SourceSpan]()\n}\n", sort.name, name, span, spans.String())
	fmt.Fprintf(out, "\nfunc inheritSpan%s(replacement, original %s) %s {\nswitch node := replacement.Case().(type) {\n%s}\nreturn replacement\n}\n", sort.name, name, name, cases.String())
}

// literal builds a value of the variant from one expression per field.
func (v attrVariant) literal(typ string, value func(attrField) string) string {
	fields := make([]string, len(v.fields))
	for i, field := range v.fields {
		fields[i] = field.name + ": " + value(field)
	}
	return typ + "{" + strings.Join(fields, ", ") + "}"
}

func renderTransformVariant(out *strings.Builder, sort attrSort, variant attrVariant, done func(value, changed string) string, args string) {
	var changed []string
	for _, field := range variant.fields {
		if field.sort == "" {
			continue
		}
		walker := "walk" + field.sort
		if field.list {
			walker = "list" + field.sort
		}
		if field.optional {
			walker = optionalWalker(field.sort)
		}
		fmt.Fprintf(out, "child%s := %s(node.%s%s)\n", field.name, walker, field.name, args)
		changed = append(changed, "child"+field.name+".Changed")
	}
	if len(changed) == 0 {
		fmt.Fprintf(out, "return %s\n", done("input", "false"))
		return
	}
	typ := "ast." + sort.name
	if sort.enum {
		typ = "ast." + variant.name
	}
	value := variant.literal(typ, func(field attrField) string {
		if field.sort != "" {
			return "child" + field.name + ".Value"
		}
		return "node." + field.name
	})
	if sort.enum {
		value = "ast.New" + sort.name + variant.name + "(" + value + ")"
	}
	fmt.Fprintf(out, "return %s\n", done(value, strings.Join(changed, " || ")))
}
