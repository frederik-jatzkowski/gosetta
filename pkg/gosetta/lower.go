package gosetta

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// LowerSpec describes exhaustive translations from an upstream AST to an IR.
type LowerSpec struct {
	context  reflect.Type
	upstream treeSpec
	ir       *IRSpec
	rules    []*lowerRule
}
type lowerRule struct {
	node       reflect.Type
	expr       LowerArg
	sequence   []LowerArg
	isSequence bool
	item       reflect.Type
	wrapper    any
}
type LowerRule struct {
	pass *LowerSpec
	rule *lowerRule
}
type LowerSequence struct{ parent LowerRule }
type LowerSequenceEnd struct{ parent LowerRule }
type LowerRuleEnd struct {
	pass *LowerSpec
	rule lowerRule
}

// LowerArg describes a typed literal operation in a lowering rule.
type LowerArg struct {
	kind     string
	value    any
	args     []LowerArg
	contexts []any
}

func Field(selector any) LowerArg        { return LowerArg{kind: "field", value: selector} }
func loweredChild(selector any) LowerArg { return LowerArg{kind: "child", value: selector} }
func Construct(constructor any, args ...LowerArg) LowerArg {
	return LowerArg{kind: "constructor", value: constructor, args: args}
}
func Call(helper any, args ...LowerArg) LowerArg {
	return LowerArg{kind: "call", value: helper, args: args}
}
func TableValue(table TableInput) LowerArg { return LowerArg{kind: "table", value: table} }
func IndexValue(index IndexInput) LowerArg { return LowerArg{kind: "index", value: index} }

// Child appends a lowered child to a constructor's arguments.
func (arg LowerArg) Child(selector any) LowerArg {
	return arg.Arg(loweredChild(selector))
}

// Arg appends an argument to a constructor.
func (arg LowerArg) Arg(input LowerArg) LowerArg {
	if arg.kind != "constructor" && arg.kind != "build" {
		return LowerArg{kind: "invalidConstructorArg"}
	}
	arg.args = append(slices.Clone(arg.args), input)
	return arg
}

// WithContext derives context for this child or the last child of a constructor.
func (arg LowerArg) WithContext(helper any) LowerArg {
	if arg.kind == "constructor" || arg.kind == "build" {
		arg.args = withChildContext(arg.args, helper)
		return arg
	}
	arg.contexts = append(slices.Clone(arg.contexts), helper)
	return arg
}

func withChildContext(args []LowerArg, helper any) []LowerArg {
	if len(args) == 0 {
		return []LowerArg{{kind: "invalidContext"}}
	}
	args = slices.Clone(args)
	last := &args[len(args)-1]
	last.contexts = append(slices.Clone(last.contexts), helper)
	return args
}

func NewLowerPass[C any](upstream treeSpec, ir *IRSpec) *LowerSpec {
	return &LowerSpec{context: reflect.TypeFor[C](), upstream: upstream, ir: ir}
}
func (p *LowerSpec) Rule[T any]() LowerRule {
	rule := &lowerRule{node: reflect.TypeFor[T]()}
	return LowerRule{p, rule}
}

type LowerBuild struct{ rule LowerRule }
type LowerBuildSequenceStart struct{ sequence LowerSequenceStart }
type LowerBuildSequence struct{ sequence LowerSequence }
type LowerBuildEnd struct{ rule LowerRuleEnd }

func (r LowerRule) Build(fn any, args ...LowerArg) LowerBuild {
	rule := *r.rule
	rule.expr = LowerArg{kind: "build", value: fn, args: args}
	return LowerBuild{LowerRule{r.pass, &rule}}
}
func (b LowerBuild) Child(selector any) LowerBuild {
	return b.Arg(loweredChild(selector))
}
func (b LowerBuild) Arg(input LowerArg) LowerBuild {
	rule := *b.rule.rule
	rule.expr = rule.expr.Arg(input)
	return LowerBuild{LowerRule{b.rule.pass, &rule}}
}
func (b LowerBuild) WithContext(helper any) LowerBuild {
	rule := *b.rule.rule
	rule.expr = rule.expr.WithContext(helper)
	return LowerBuild{LowerRule{b.rule.pass, &rule}}
}
func (b LowerBuild) EndBuild() LowerRuleEnd { return b.rule.Return(b.rule.rule.expr) }
func (b LowerBuild) Sequence() LowerBuildSequenceStart {
	rule := *b.rule.rule
	rule.wrapper = rule.expr.value
	if len(rule.expr.args) == 0 {
		rule.expr = LowerArg{}
	}
	return LowerBuildSequenceStart{(LowerRule{b.rule.pass, &rule}).Sequence()}
}
func (s LowerBuildSequenceStart) Item[T any]() LowerBuildSequence {
	return LowerBuildSequence{s.sequence.Item[T]()}
}
func (s LowerBuildSequenceStart) Child(selector any) LowerBuildSequence {
	return LowerBuildSequence{s.sequence.Child(selector)}
}
func (s LowerBuildSequenceStart) Emit(fn any) LowerBuildSequence {
	return LowerBuildSequence{s.sequence.Emit(fn)}
}
func (s LowerBuildSequenceStart) EndSequence() LowerBuildEnd {
	return LowerBuildSequence{s.sequence.sequence}.EndSequence()
}
func (s LowerBuildSequence) Child(selector any) LowerBuildSequence {
	return LowerBuildSequence{s.sequence.Child(selector)}
}
func (s LowerBuildSequence) WithContext(helper any) LowerBuildSequence {
	return LowerBuildSequence{s.sequence.WithContext(helper)}
}
func (s LowerBuildSequence) Emit(fn any) LowerBuildSequence {
	return LowerBuildSequence{s.sequence.Emit(fn)}
}
func (s LowerBuildSequence) EndSequence() LowerBuildEnd {
	r := s.sequence.EndSequence().parent
	return LowerBuildEnd{LowerRuleEnd{r.pass, *r.rule}}
}
func (b LowerBuildEnd) EndBuild() LowerRuleEnd { return b.rule }
func (r LowerRule) Child(selector any) LowerRuleEnd {
	return r.Return(loweredChild(selector))
}
func (r LowerRuleEnd) WithContext(helper any) LowerRuleEnd {
	r.rule.expr = r.rule.expr.WithContext(helper)
	return r
}
func (r LowerRule) Compute(helper any) LowerRuleEnd {
	return r.Return(LowerArg{kind: "ruleHelper", value: helper})
}
func (r LowerRule) Return(arg LowerArg) LowerRuleEnd {
	rule := *r.rule
	rule.expr = arg
	return LowerRuleEnd{r.pass, rule}
}

type LowerSequenceStart struct{ sequence LowerSequence }

func (r LowerRule) Sequence() LowerSequenceStart {
	rule := *r.rule
	rule.isSequence = true
	return LowerSequenceStart{LowerSequence{LowerRule{r.pass, &rule}}}
}
func (s LowerSequenceStart) Item[T any]() LowerSequence {
	s.sequence.parent.rule.item = reflect.TypeFor[T]()
	return s.sequence
}
func (s LowerSequenceStart) Child(selector any) LowerSequence { return s.sequence.Child(selector) }
func (s LowerSequenceStart) Emit(fn any) LowerSequence {
	return s.sequence.Emit(fn)
}
func (s LowerSequenceStart) EndSequence() LowerSequenceEnd { return s.sequence.EndSequence() }
func (s LowerSequence) Child(selector any) LowerSequence {
	s.parent.rule.sequence = append(s.parent.rule.sequence, loweredChild(selector))
	return s
}
func (s LowerSequence) WithContext(helper any) LowerSequence {
	s.parent.rule.sequence = withChildContext(s.parent.rule.sequence, helper)
	return s
}
func (s LowerSequence) Emit(fn any) LowerSequence {
	s.parent.rule.sequence = append(s.parent.rule.sequence, LowerArg{kind: "ruleHelper", value: fn})
	return s
}
func (s LowerSequence) EndSequence() LowerSequenceEnd {
	rule := *s.parent.rule
	rule.sequence = slices.Clone(rule.sequence)
	return LowerSequenceEnd{LowerRule{s.parent.pass, &rule}}
}
func (s LowerSequenceEnd) EndRule() *LowerSpec {
	return (LowerRuleEnd{s.parent.pass, *s.parent.rule}).EndRule()
}
func (r LowerRuleEnd) EndRule() *LowerSpec {
	r.pass.rules = append(r.pass.rules, &r.rule)
	return r.pass
}

type lowerShape struct{ value, item string }
type lowerNode struct {
	rule    *lowerRule
	variant attrVariant
	sort    string
	seq     lowerShape
}
type lowerAnalysis struct {
	context reflect.Type
	*attrRender
	spec    *IRSpec
	target  string
	failure string
	shapes  map[string]lowerShape
	values  map[string]reflect.Type
	nodes   map[string]*lowerNode
	changed bool
}

func (p *LowerSpec) Generate(ctx StageContext) ([]SourceFile, error) {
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
	r, err := prepareAttr(ctx, p.upstream, types)
	if err != nil {
		return nil, err
	}
	a := lowerAnalysis{context: p.context, attrRender: r, spec: p.ir, shapes: map[string]lowerShape{}, values: map[string]reflect.Type{}, nodes: map[string]*lowerNode{}}
	a.failure = "CompileError"
	rules := map[string]*lowerRule{}
	for _, rule := range p.rules {
		if rules[rule.node.Name()] != nil {
			return nil, fmt.Errorf("duplicate lowering rule for %s", rule.node)
		}
		rules[rule.node.Name()] = rule
	}
	// A root callable identifies the target from its return type.
	for _, sort := range r.sorts {
		if sort.name != r.root {
			continue
		}
		for _, variant := range sort.variants {
			if rule := rules[variant.name]; rule != nil {
				a.findRootResult(rule.expr)
				if rule.wrapper != nil {
					a.findRootResult(LowerArg{kind: "build", value: rule.wrapper})
				}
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
			if rule.wrapper != nil {
				a.findBuildResult(LowerArg{kind: "build", value: rule.wrapper})
			}
		}
	}
	if a.target == "" {
		return nil, fmt.Errorf("lowering requires a direct IR stage dependency")
	}
	a.shapes[r.root] = lowerShape{value: r.qualifier(a.target) + p.ir.root.name}
	for _, sort := range r.sorts {
		for _, variant := range sort.variants {
			rule := rules[variant.name]
			if rule == nil {
				return nil, fmt.Errorf("missing lowering rule for %s", variant.name)
			}
			a.nodes[variant.name] = &lowerNode{rule: rule, variant: variant, sort: sort.name}
		}
	}
	for {
		a.changed = false
		for _, sort := range r.sorts {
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
	for _, sort := range r.sorts {
		for _, variant := range sort.variants {
			n := a.nodes[variant.name]
			if n.rule.isSequence && n.seq.item == "" {
				return nil, fmt.Errorf("%s: unresolved sequence item type; use Sequence().Item[T]()", variant.name)
			}
			if a.shapes[sort.name].value == "" {
				return nil, fmt.Errorf("%s: unresolved lowering result type", variant.name)
			}
		}
	}
	return a.render()
}

func (a *lowerAnalysis) findRootResult(arg LowerArg) {
	if a.target != "" || (arg.kind != "call" && arg.kind != "build" && arg.kind != "constructor" && arg.kind != "ruleHelper") {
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

func (a *lowerAnalysis) findTarget(arg LowerArg) {
	if arg.kind == "constructor" && a.target == "" {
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

func (a *lowerAnalysis) findBuildResult(arg LowerArg) {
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
	if typ.PkgPath() == leanImport && strings.HasPrefix(typ.Name(), "List[") {
		return listShape(a.shape(typ.Field(0).Type.Elem().Field(0).Type).value)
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
func (a *lowerAnalysis) function(arg LowerArg) (string, reflect.Type, lowerShape, bool, error) {
	name, typ, err := a.helper(arg.value)
	if err != nil {
		return "", nil, lowerShape{}, false, err
	}
	if typ.IsVariadic() || typ.NumOut() != 1 {
		return "", nil, lowerShape{}, false, fmt.Errorf("invalid lowering helper signature %s", name)
	}
	out := typ.Out(0)
	fallible := a.result(out, nil)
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
	if arg.kind == "constructor" {
		valid := false
		for _, def := range a.spec.defs {
			for _, payload := range def.variants {
				if name == a.qualifier(a.target)+"Make"+payload.name && out.PkgPath() == a.target && out.Name() == def.name && typ.NumIn() == len(payload.fields) {
					valid = true
					for i, field := range payload.fields {
						expected := a.qualifier(a.target) + field.sort.name
						if field.typ != nil {
							expected = a.shape(field.typ).value
						} else if field.list {
							expected = listShape(expected).value
						}
						valid = valid && a.shape(typ.In(i)).value == expected
					}
				}
			}
		}
		if !valid || fallible {
			return "", nil, lowerShape{}, false, fmt.Errorf("%s is not a constructor of the selected IR schema", name)
		}
	}
	return name, typ, a.shape(out), fallible, nil
}
func (a *lowerAnalysis) arg(n *lowerNode, arg LowerArg, expected lowerShape) (lowerShape, error) {
	var actual lowerShape
	if arg.kind == "invalidContext" || len(arg.contexts) > 0 && arg.kind != "child" {
		return actual, fmt.Errorf("WithContext requires a child")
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
	case "field", "child":
		field, typ, err := a.selectField(n, arg.value)
		if err != nil {
			return actual, err
		}
		if arg.kind == "child" {
			if field.sort == "" {
				return actual, fmt.Errorf("%s is not a child", field.name)
			}
			childExpected := expected
			if field.list {
				if expected.value != "" && expected.item == "" {
					return actual, fmt.Errorf("list child %s requires a list result", field.name)
				}
				childExpected = shapeFromName(expected.item)
			}
			if err := a.constrain(field.sort, childExpected); err != nil {
				return actual, err
			}
			actual = a.shapes[field.sort]
			if field.list {
				actual = listShape(actual.value)
			}
		} else {
			actual = a.shape(typ)
		}
	case "build", "constructor", "call", "ruleHelper":
		_, fn, result, _, err := a.function(arg)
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
	case "invalidConstructorArg":
		return actual, fmt.Errorf("fluent arguments require a constructor")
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
func (a *lowerAnalysis) lowerInput(arg LowerArg) (string, string, error) {
	var stage, typ string
	if arg.kind == "table" {
		stage = arg.value.(TableInput).stage
		typ = "DefTable"
	} else {
		handle := arg.value.(IndexInput)
		if handle.spec == nil {
			return "", "", fmt.Errorf("invalid index dependency")
		}
		info, err := attrIndexOf(handle.spec)
		if err != nil {
			return "", "", err
		}
		if info.key == nil {
			return "", "", fmt.Errorf("dependency has no attribute index")
		}
		stage = handle.stage
		typ = "AttributeIndex"
	}
	input, err := a.dependency(stage, typ)
	if err != nil {
		return "", "", err
	}
	return input, a.qualifier(a.ctx.Dependencies[stage].ImportPath) + typ, nil
}
func (a *lowerAnalysis) check(n *lowerNode) error {
	rule := n.rule
	expected := a.shapes[n.sort]
	if !rule.isSequence {
		result, err := a.arg(n, rule.expr, expected)
		if err != nil {
			return err
		}
		return a.constrain(n.sort, result)
	}
	if rule.expr.kind != "" || len(rule.expr.args) != 0 {
		return fmt.Errorf("sequence can only be followed by Build with no additional arguments")
	}
	seq := expected
	if rule.wrapper != nil {
		_, fn, result, _, err := a.function(LowerArg{kind: "build", value: rule.wrapper})
		if err != nil {
			return err
		}
		if fn.NumIn() != 1 {
			return fmt.Errorf("sequence wrapper must take one list argument")
		}
		seq = a.shape(fn.In(0))
		if seq.item == "" {
			return fmt.Errorf("sequence wrapper must take a list")
		}
		if err := a.constrain(n.sort, result); err != nil {
			return err
		}
	}
	if seq.value != "" && seq.item == "" {
		return fmt.Errorf("sequence needs a list result, got %s", seq.value)
	}
	if rule.item != nil {
		var err error
		seq, err = a.join(seq, listShape(a.typeName(rule.item)))
		if err != nil {
			return err
		}
	}
	for _, step := range rule.sequence {
		if step.kind == "child" {
			field, _, err := a.selectField(n, step.value)
			if err != nil {
				return err
			}
			want := seq
			if field.list {
				want = listShape(seq.value)
			}
			child, err := a.arg(n, step, want)
			if err != nil {
				return err
			}
			if field.list {
				child = shapeFromName(child.item)
			}
			if child.value != "" && child.item == "" {
				return fmt.Errorf("sequence child must return a list")
			}
			seq, err = a.join(seq, child)
			if err != nil {
				return err
			}
		} else {
			result, err := a.arg(n, step, lowerShape{value: seq.item})
			if err != nil {
				return err
			}
			if seq.value == "" {
				seq = listShape(result.value)
			}
		}
	}
	// Only changes to persistent constraints should trigger another pass.
	if n.seq.value == "" && seq.value != "" {
		n.seq = seq
		a.changed = true
	} else if n.seq.value != seq.value && seq.value != "" {
		return fmt.Errorf("conflicting sequence types %s and %s", n.seq.value, seq.value)
	}
	if rule.wrapper == nil {
		return a.constrain(n.sort, seq)
	}
	return nil
}

func (a *lowerAnalysis) emptyContext() bool {
	return a.context == reflect.TypeFor[struct{}]()
}

func (a *lowerAnalysis) contextName() string {
	if a.emptyContext() {
		return "EmptyContext"
	}
	return a.typeName(a.context)
}

func (a *lowerAnalysis) matchesContext(typ reflect.Type) bool {
	if a.emptyContext() {
		return typ.PkgPath() == a.ctx.ImportPath && typ.Name() == "EmptyContext" &&
			typ.Kind() == reflect.Struct && typ.NumField() == 0
	}
	return typ == a.context
}

func (a *lowerAnalysis) contextHelper(n *lowerNode, helper any) (string, error) {
	name, fn, err := a.helper(helper)
	if err != nil {
		return "", err
	}
	if fn.IsVariadic() || fn.NumIn() != 2 || !a.matchesContext(fn.In(0)) ||
		fn.In(1) != n.rule.node || fn.NumOut() != 1 || !a.result(fn.Out(0), nil) ||
		!a.matchesContext(lowerResultPayload(fn.Out(0))) {
		return "", fmt.Errorf("context helper must have signature func(%s, %s) lean.Result[%s, %s]",
			a.contextName(), n.rule.node, a.contextName(), a.failure)
	}
	return name, nil
}
