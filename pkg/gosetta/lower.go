//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

// LowerSpec describes translations from an upstream AST to an IR. Every variant
// that a rule reaches from the root needs a rule.
type LowerSpec struct {
	specSource
	context    reflect.Type
	initialize any
	upstream   treeSpec
	ir         *IRSpec
	rules      []*lowerRule
	abstract   bool
}

// Abstract models the entire lowering pass as a typed contract.
func (p *LowerSpec) Abstract() *LowerSpec {
	p.abstract = true
	return p
}

type lowerRule struct {
	node reflect.Type
	expr lowerArg
}

type lowerArg struct {
	kind         string
	value        any
	args         []lowerArg
	contexts     []any
	node, result reflect.Type
}

type lowerExpression interface{ expression() lowerArg }
type typedLowerExpression[S, R any] interface {
	lowerExpression
	types(S, R)
}
type lowerExpr[S, R any] struct{ arg lowerArg }
type lowerChild[S, R any] struct{ lowerExpr[S, R] }
type lowerUntyped struct{ arg lowerArg }

func (e lowerExpr[S, R]) expression() lowerArg { return e.arg }
func (lowerExpr[S, R]) types(S, R)             {}
func (e lowerUntyped) expression() lowerArg    { return e.arg }

type lowerFactory[C any] struct {
	upstream treeSpec
	ir       *IRSpec
}
type lowerVariantFactory[C, S any] struct{}

// LoweringFactory creates a factory for lowering an upstream tree to an IR schema.
func (IRFactories) LoweringFactory[C any](upstream treeSpec, ir *IRSpec) lowerFactory[C] {
	return lowerFactory[C]{upstream, ir}
}

func (f lowerFactory[C]) Pass[P any](initialize func(P) C, rules ...lowerExpression) *LowerSpec {
	spec := &LowerSpec{specSource: captureSpecSource().withCompiler(f.upstream), context: reflect.TypeFor[C](), initialize: initialize, upstream: f.upstream, ir: f.ir}
	for _, rule := range rules {
		arg := rule.expression()
		spec.rules = append(spec.rules, &lowerRule{node: arg.node, expr: arg})
	}
	return spec
}

func (lowerFactory[C]) For[S any]() lowerVariantFactory[C, S] {
	return lowerVariantFactory[C, S]{}
}

func (lowerVariantFactory[C, S]) Child[R, T any](selector func(S) T) lowerChild[S, R] {
	return lowerChild[S, R]{lowerExpr[S, R]{lowerArg{kind: "child", value: selector, node: reflect.TypeFor[S](), result: reflect.TypeFor[R]()}}}
}

func (lowerVariantFactory[C, S]) Splice[I, L any](selector func(S) L) lowerChild[S, lean.List[I]] {
	return lowerChild[S, lean.List[I]]{lowerExpr[S, lean.List[I]]{lowerArg{kind: "splice", value: selector, node: reflect.TypeFor[S](), result: reflect.TypeFor[lean.List[I]]()}}}
}

func (lowerVariantFactory[C, S]) WithContext[R, D any](child lowerChild[S, R], helper func(C, S) lean.Result[C, lean.List[D]]) lowerChild[S, R] {
	child.arg.contexts = append(slices.Clone(child.arg.contexts), helper)
	return child
}

func (lowerVariantFactory[C, S]) Field[V any](selector func(S) V) lowerExpr[S, V] {
	return lowerExpr[S, V]{lowerArg{kind: "field", value: selector, node: reflect.TypeFor[S](), result: reflect.TypeFor[V]()}}
}

func (lowerVariantFactory[C, S]) Emit[I, D any](helper func(C, S) lean.Result[I, lean.List[D]]) lowerExpr[S, lean.List[I]] {
	return lowerExpr[S, lean.List[I]]{lowerArg{kind: "emit", value: helper, node: reflect.TypeFor[S](), result: reflect.TypeFor[lean.List[I]]()}}
}

func (lowerVariantFactory[C, S]) Sequence[I any](steps ...typedLowerExpression[S, lean.List[I]]) lowerExpr[S, lean.List[I]] {
	args := make([]lowerArg, 0, len(steps))
	for _, step := range steps {
		args = append(args, step.expression())
	}
	return lowerExpr[S, lean.List[I]]{lowerArg{kind: "sequence", args: args, node: reflect.TypeFor[S](), result: reflect.TypeFor[lean.List[I]]()}}
}

func (lowerVariantFactory[C, S]) Compute[R, D any](helper func(C, S) lean.Result[R, lean.List[D]]) lowerExpr[S, R] {
	return lowerExpr[S, R]{lowerArg{kind: "ruleHelper", value: helper, node: reflect.TypeFor[S](), result: reflect.TypeFor[R]()}}
}

func (f lowerVariantFactory[C, S]) Build(constructor any, args ...lowerExpression) lowerUntyped {
	return f.application("build", constructor, args)
}

func (f lowerVariantFactory[C, S]) Call(helper any, args ...lowerExpression) lowerUntyped {
	return f.application("call", helper, args)
}

func (lowerVariantFactory[C, S]) application(kind string, fn any, args []lowerExpression) lowerUntyped {
	values := make([]lowerArg, 0, len(args))
	for _, arg := range args {
		values = append(values, arg.expression())
	}
	return lowerUntyped{lowerArg{kind: kind, value: fn, args: values, node: reflect.TypeFor[S]()}}
}

func (lowerVariantFactory[C, S]) TableValue(table *DefSpec) lowerUntyped {
	return lowerUntyped{lowerArg{kind: "table", value: tableFrom(table), node: reflect.TypeFor[S]()}}
}

func (lowerVariantFactory[C, S]) IndexValue(index indexProducer) lowerUntyped {
	return lowerUntyped{lowerArg{kind: "index", value: indexFrom(index), node: reflect.TypeFor[S]()}}
}

type lowerShape struct{ value, item string }
type lowerNode struct {
	rule    *lowerRule
	variant attrVariant
	sort    string
}
type lowerAnalysis struct {
	abstract       bool
	context        reflect.Type
	initialize     string
	initializeLean string
	*attrRender
	spec      *IRSpec
	target    string
	failure   string
	shapes    map[string]lowerShape
	values    map[string]reflect.Type
	nodes     map[string]*lowerNode
	reached   []attrSort // sorts that rules lower, in schema order
	changed   bool
	listSteps map[lowerShape]string
}

func (p *LowerSpec) render(ctx stageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *LowerSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	if p.ir == nil {
		return nil, fmt.Errorf("lowering requires an IR schema")
	}
	if err := p.ir.validate(); err != nil {
		return nil, err
	}
	types := make([]reflect.Type, 0, len(p.rules))
	for _, rule := range p.rules {
		types = append(types, rule.node)
	}
	r, err := prepareTreePass(ctx, p.upstream, types)
	if err != nil {
		return nil, err
	}
	r.model = model
	a := lowerAnalysis{abstract: p.abstract, context: p.context, attrRender: r, spec: p.ir, shapes: map[string]lowerShape{}, values: map[string]reflect.Type{}, nodes: map[string]*lowerNode{}}
	r.imports[diagnosticsImport] = "gosetta"
	a.failure = r.qualifier(diagnosticsImport) + "Diagnostics"
	initial, signature, err := r.helper(p.initialize)
	if err != nil {
		return nil, fmt.Errorf("lowering initializer: %w", err)
	}
	if signature.In(0).PkgPath() != r.ast || signature.In(0).Name() != r.root {
		return nil, fmt.Errorf("lowering initializer takes %s, expected %s.%s", signature.In(0), r.ast, r.root)
	}
	a.initialize = initial
	if model != nil && !p.abstract {
		a.initializeLean, err = model.helper(p.initialize)
		if err != nil {
			return nil, fmt.Errorf("lowering initializer: %w", err)
		}
	}
	rules := map[string]*lowerRule{}
	for _, rule := range p.rules {
		if rules[rule.node.Name()] != nil {
			return nil, fmt.Errorf("duplicate lowering rule for %s", rule.node)
		}
		rules[rule.node.Name()] = rule
	}
	if err := a.reach(p.rules, rules); err != nil {
		return nil, err
	}
	// A root callable identifies the target from its return type.
	for _, sort := range r.sorts {
		if sort.name != r.root {
			continue
		}
		for _, variant := range sort.variants {
			if rule := rules[variant.name]; rule != nil {
				a.findRootResult(rule.expr)
			}
		}
	}
	// A forwarding root can leave target discovery to other rules.
	if a.target == "" {
		for _, rule := range p.rules {
			a.findTarget(rule.expr)
		}
	}
	if a.target == "" {
		for _, rule := range p.rules {
			a.findRootResult(rule.expr)
		}
	}
	if a.target == "" {
		for _, rule := range p.rules {
			a.findBuildResult(rule.expr)
		}
	}
	if a.target == "" {
		return nil, fmt.Errorf("lowering requires a direct IR stage dependency")
	}
	a.shapes[r.root] = lowerShape{value: r.qualifier(a.target) + p.ir.root.name}
	for {
		a.changed = false
		for _, sort := range a.reached {
			for _, variant := range sort.variants {
				if err := a.check(a.nodes[variant.name]); err != nil {
					return nil, fmt.Errorf("%s: %w", variant.name, err)
				}
			}
		}
		if !a.changed {
			break
		}
	}
	for _, sort := range a.reached {
		for _, variant := range sort.variants {
			if a.shapes[sort.name].value == "" {
				return nil, fmt.Errorf("%s: unresolved lowering result type", variant.name)
			}
		}
	}
	return a.render()
}

// reach collects the sorts that are lowered from the root through Child and
// Splice, and pairs their variants with rules.
func (a *lowerAnalysis) reach(ordered []*lowerRule, rules map[string]*lowerRule) error {
	sorts := map[string]attrSort{}
	for _, sort := range a.sorts {
		sorts[sort.name] = sort
	}
	reached := map[string]bool{a.root: true}
	var visit func(sort, through string) error
	visit = func(sort, through string) error {
		for _, variant := range sorts[sort].variants {
			rule := rules[variant.name]
			if rule == nil {
				return fmt.Errorf("missing lowering rule for %s%s", variant.name, through)
			}
			node := &lowerNode{rule: rule, variant: variant, sort: sort}
			a.nodes[variant.name] = node
			fields, err := a.lowered(node, rule.expr)
			if err != nil {
				return fmt.Errorf("%s: %w", variant.name, err)
			}
			for _, field := range fields {
				if field.sort == "" || reached[field.sort] {
					continue
				}
				reached[field.sort] = true
				if err := visit(field.sort, ", reached through "+variant.name+"."+field.name); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := visit(a.root, ""); err != nil {
		return err
	}
	for _, rule := range ordered {
		if name := rule.node.Name(); a.nodes[name] == nil {
			return fmt.Errorf("unused lowering rule for %s: no Child or Splice reaches it", name)
		}
	}
	for _, sort := range a.sorts {
		if reached[sort.name] {
			a.reached = append(a.reached, sort)
		}
	}
	return nil
}

// lowered returns the fields that an expression lowers.
func (a *lowerAnalysis) lowered(n *lowerNode, arg lowerArg) ([]attrField, error) {
	if arg.node != n.rule.node {
		return nil, fmt.Errorf("expression for %s used in rule for %s", arg.node, n.rule.node)
	}
	if arg.kind == "child" || arg.kind == "splice" {
		field, _, err := a.selectField(n, arg.value)
		return []attrField{field}, err
	}
	var fields []attrField
	for _, child := range arg.args {
		nested, err := a.lowered(n, child)
		if err != nil {
			return nil, err
		}
		fields = append(fields, nested...)
	}
	return fields, nil
}

func (a *lowerAnalysis) findRootResult(arg lowerArg) {
	if a.target != "" || (arg.kind != "call" && arg.kind != "build" && arg.kind != "ruleHelper") {
		return
	}
	_, fn, err := attrFunction(arg.value)
	if err != nil || fn.NumOut() != 1 {
		return
	}
	out := fn.Out(0)
	if a.result(out, nil) {
		out = lowerResultPayload(out)
	}
	for _, dep := range a.ctx.Dependencies {
		if dep.ImportPath == out.PkgPath() && out.Name() == a.spec.root.name {
			a.target = dep.ImportPath
			return
		}
	}
}

func (a *lowerAnalysis) findTarget(arg lowerArg) {
	if arg.kind == "build" && a.target == "" {
		if name, _, err := attrFunction(arg.value); err == nil {
			for _, dep := range a.ctx.Dependencies {
				if strings.HasPrefix(name, dep.ImportPath+".Make") {
					a.target = dep.ImportPath
					break
				}
			}
		}
	}
	for _, child := range arg.args {
		a.findTarget(child)
	}
}

func (a *lowerAnalysis) findBuildResult(arg lowerArg) {
	if a.target != "" || arg.kind != "build" {
		return
	}
	_, fn, err := attrFunction(arg.value)
	if err != nil || fn.NumOut() != 1 {
		return
	}
	out := fn.Out(0)
	for _, def := range a.spec.defs {
		if def.name != out.Name() {
			continue
		}
		for _, dep := range a.ctx.Dependencies {
			if dep.ImportPath == out.PkgPath() {
				a.target = dep.ImportPath
				return
			}
		}
	}
}

func (a *lowerAnalysis) shape(typ reflect.Type) lowerShape {
	if item, ok := listElement(typ); ok {
		return listShape(a.shape(item).value)
	}
	if value, ok := optionElement(typ); ok && !a.isSpan(typ) {
		return optionShape(a.shape(value).value)
	}
	name := a.typeName(typ)
	a.values[name] = typ
	return lowerShape{value: name}
}
func listShape(item string) lowerShape {
	if item == "" {
		return lowerShape{}
	}
	return lowerShape{"lean.List[" + item + "]", item}
}
func optionShape(value string) lowerShape {
	if value == "" {
		return lowerShape{}
	}
	return lowerShape{value: "lean.Option[" + value + "]"}
}
func shapeFromName(name string) lowerShape {
	if item, ok := strings.CutPrefix(name, "lean.List["); ok {
		return listShape(strings.TrimSuffix(item, "]"))
	}
	return lowerShape{value: name}
}
func (a *lowerAnalysis) join(left, right lowerShape) (lowerShape, error) {
	if left.value != "" && right.value != "" && left.value != right.value {
		return left, fmt.Errorf("conflicting lowering result types %s and %s", left.value, right.value)
	}
	if left.value == "" && right.value != "" {
		a.changed = true
		return right, nil
	}
	return left, nil
}
func (a *lowerAnalysis) constrain(sort string, typ lowerShape) error {
	merged, err := a.join(a.shapes[sort], typ)
	a.shapes[sort] = merged
	return err
}
func (a *lowerAnalysis) selectField(n *lowerNode, selector any) (attrField, reflect.Type, error) {
	field, typ, err := attrSelector(n.rule.node, selector)
	if err != nil {
		return attrField{}, nil, err
	}
	for _, f := range n.variant.fields {
		if f.name == field {
			return f, typ, nil
		}
	}
	return attrField{}, nil, fmt.Errorf("unknown upstream field %s", field)
}
func (a *lowerAnalysis) function(arg lowerArg) (string, reflect.Type, lowerShape, bool, error) {
	name, typ, err := a.helper(arg.value)
	if err != nil {
		return "", nil, lowerShape{}, false, err
	}
	if typ.IsVariadic() || typ.NumOut() != 1 {
		return "", nil, lowerShape{}, false, fmt.Errorf("invalid lowering helper signature %s", name)
	}
	out := typ.Out(0)
	fallible := resultFrom(out, nil, a.ctx.Compiler.Diagnostics)
	if fallible {
		value, _ := out.MethodByName("Value")
		unwrap, _ := value.Type.Out(0).MethodByName("UnwrapOr")
		out = unwrap.Type.Out(0)
	} else if out.PkgPath() == leanImport && strings.HasPrefix(out.Name(), "Result[") {
		return "", nil, lowerShape{}, false, fmt.Errorf("helper %s uses an incompatible error type", name)
	}
	if arg.kind == "build" {
		for _, def := range a.spec.defs {
			if !fallible && out.PkgPath() == a.target && out.Name() == def.name {
				return name, typ, a.shape(out), false, nil
			}
		}
		return "", nil, lowerShape{}, false, fmt.Errorf("Build function %s must return one value from the selected IR schema", name)
	}
	return name, typ, a.shape(out), fallible, nil
}
func (a *lowerAnalysis) arg(n *lowerNode, arg lowerArg, expected lowerShape) (lowerShape, error) {
	var actual lowerShape
	if arg.result != nil {
		declared := a.shape(arg.result)
		if expected.value != "" && declared.value != expected.value {
			return actual, fmt.Errorf("expected %s, got %s", expected.value, declared.value)
		}
		expected = declared
	}

	if len(arg.contexts) > 1 {
		return actual, fmt.Errorf("child already has a context override")
	}
	if len(arg.contexts) == 1 {
		if _, err := a.contextHelper(n, arg.contexts[0]); err != nil {
			return actual, err
		}
	}
	switch arg.kind {
	case "field", "child", "splice":
		field, typ, err := a.selectField(n, arg.value)
		if err != nil {
			return actual, err
		}
		if arg.kind != "field" {
			if field.sort == "" {
				return actual, fmt.Errorf("%s is not a child", field.name)
			}
			childExpected := expected
			if arg.kind == "splice" && !field.list && !field.optional {
				return actual, fmt.Errorf("Splice requires a list or optional child, got %s", field.name)
			}
			if field.optional && arg.kind != "splice" {
				value, ok := strings.CutPrefix(expected.value, "lean.Option[")
				if expected.value != "" && !ok {
					return actual, fmt.Errorf("optional child %s requires an optional result", field.name)
				}
				childExpected = shapeFromName(strings.TrimSuffix(value, "]"))
			}
			if field.list && arg.kind != "splice" {
				if expected.value != "" && expected.item == "" {
					return actual, fmt.Errorf("list child %s requires a list result", field.name)
				}
				childExpected = shapeFromName(expected.item)
			}
			if err := a.constrain(field.sort, childExpected); err != nil {
				return actual, err
			}
			actual = a.shapes[field.sort]
			if field.list && arg.kind != "splice" {
				actual = listShape(actual.value)
			}
			if field.optional && arg.kind != "splice" {
				actual = optionShape(actual.value)
			}
		} else {
			actual = a.shape(typ)
		}
	case "sequence":
		for _, step := range arg.args {
			if _, err := a.arg(n, step, expected); err != nil {
				return actual, err
			}
		}
		actual = expected
	case "emit":
		_, _, result, fallible, err := a.function(arg)
		if err != nil {
			return actual, err
		}
		if !fallible {
			return actual, fmt.Errorf("Emit requires a fallible helper")
		}
		actual = listShape(result.value)
	case "build", "call", "ruleHelper":
		_, fn, result, fallible, err := a.function(arg)
		if err != nil {
			return actual, err
		}
		offset := 0
		switch arg.kind {
		case "ruleHelper":
			if fn.NumIn() != 2 || !a.matchesContext(fn.In(0)) || fn.In(1) != n.rule.node || !a.result(fn.Out(0), nil) {
				return actual, fmt.Errorf("helper must have signature func(%s, %s) lean.Result[output, %s]", a.contextName(), n.rule.node, a.failure)
			}
			offset = 2
		case "call":
			if !fallible {
				return actual, fmt.Errorf("Call requires a fallible helper")
			}
			if fn.NumIn() == 0 || !a.matchesContext(fn.In(0)) {
				return actual, fmt.Errorf("lowering Call requires context %s as its first parameter", a.contextName())
			}
			offset = 1
		}
		if fn.NumIn() != len(arg.args)+offset {
			return actual, fmt.Errorf("lowering helper needs %d arguments, got %d", fn.NumIn()-offset, len(arg.args))
		}
		for i, input := range arg.args {
			if _, err := a.arg(n, input, a.shape(fn.In(i+offset))); err != nil {
				return actual, err
			}
		}
		actual = result
	case "table", "index":
		_, typ, err := a.lowerInput(arg)
		if err != nil {
			return actual, err
		}
		actual.value = typ
	default:
		return actual, fmt.Errorf("incomplete lowering rule")
	}
	if actual.value != "" && expected.value != "" && actual.value != expected.value {
		return actual, fmt.Errorf("expected %s, got %s", expected.value, actual.value)
	}
	return actual, nil
}
func (a *lowerAnalysis) lowerInput(arg lowerArg) (string, string, error) {
	if arg.kind == "table" {
		stage := arg.value.(tableInput).stage
		dep, ok := dependencyLocation(a.ctx, stage)
		if !ok {
			return "", "", fmt.Errorf("missing direct dependency %q", stage)
		}
		path := dep.ImportPath
		if a.model != nil {
			path = a.model.owner(stage)
		}
		return a.bindDependency(path, "DefTable"), a.qualifier(path) + "DefTable", nil
	}
	handle := arg.value.(indexInput)
	if handle.spec == nil {
		return "", "", fmt.Errorf("invalid index dependency")
	}
	info, _, typ, err := handle.spec.indexInfo()
	if err != nil {
		return "", "", err
	}
	if info.key == nil {
		return "", "", fmt.Errorf("dependency has no fact index")
	}
	path, err := a.indexOwner(handle.stage, handle.spec)
	if err != nil {
		return "", "", err
	}
	return a.bindDependency(path, typ), a.qualifier(path) + typ, nil
}

func (a *lowerAnalysis) check(n *lowerNode) error {
	result, err := a.arg(n, n.rule.expr, a.shapes[n.sort])
	if err != nil {
		return err
	}
	return a.constrain(n.sort, result)
}

func (a *lowerAnalysis) contextName() string { return a.typeName(a.context) }

func (a *lowerAnalysis) matchesContext(typ reflect.Type) bool { return typ == a.context }

func (a *lowerAnalysis) contextHelper(n *lowerNode, helper any) (string, error) {
	name, fn, err := a.helper(helper)
	if err != nil {
		return "", err
	}
	if fn.IsVariadic() || fn.NumIn() != 2 || !a.matchesContext(fn.In(0)) ||
		fn.In(1) != n.rule.node || fn.NumOut() != 1 || !resultFrom(fn.Out(0), nil, a.ctx.Compiler.Diagnostics) ||
		!a.matchesContext(lowerResultPayload(fn.Out(0))) {
		return "", fmt.Errorf("context helper must have signature func(%s, %s) lean.Result[%s, %s]",
			a.contextName(), n.rule.node, a.contextName(), a.failure)
	}
	return name, nil
}

// Generate writes the artifacts owned by this spec.
func (p *LowerSpec) Generate() error { return generateOwned(p) }
