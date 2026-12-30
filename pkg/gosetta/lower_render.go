//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"strings"
)

type lowerEmitter struct {
	*lowerAnalysis
	out     *strings.Builder
	helpers *strings.Builder
	node    *lowerNode
	result  lowerShape
	counter int
}

func (a *lowerAnalysis) zeroValue(shape lowerShape) string {
	if shape.item != "" {
		return shape.value + "{}"
	}
	if value, ok := strings.CutPrefix(shape.value, "lean.Option["); ok {
		return "lean.None[" + strings.TrimSuffix(value, "]") + "]()"
	}
	prefix := a.qualifier(a.target)
	for _, def := range a.spec.defs {
		if shape.value != prefix+def.name {
			continue
		}
		if def.enum {
			return shape.value + "{}"
		}
		fields := []string{}
		for _, field := range def.variants[0].fields {
			var zero string
			switch {
			case field.typ != nil:
				zero = a.zero(field.typ)
			case field.list:
				zero = listShape(prefix+field.sort.name).value + "{}"
			case field.optional:
				zero = a.zeroValue(optionShape(prefix + field.sort.name))
			default:
				zero = a.zeroValue(lowerShape{value: prefix + field.sort.name})
			}
			fields = append(fields, field.name+":"+zero)
		}
		return shape.value + "{" + strings.Join(fields, ",") + "}"
	}
	if typ := a.values[shape.value]; typ != nil {
		return a.zero(typ)
	}
	switch shape.value {
	case "string":
		return `""`
	case "bool":
		return "false"
	default:
		return shape.value + "(0)"
	}
}

func (e *lowerEmitter) local(expr string) string {
	name := fmt.Sprintf("step%d", e.counter)
	e.counter++
	fmt.Fprintf(e.out, "%s := %s\n", name, expr)
	return name
}
func (e *lowerEmitter) unwrap(expr string, shape lowerShape, zero string) string {
	result := e.local(expr)
	fmt.Fprintf(e.out, "if !%s.IsOk(){return lean.Err[%s](%s.Error().UnwrapOr(failureDiagnostics(%q, %q, %q)))}\n",
		result, e.result.value, result, e.ctx.Package, "missing_failure", "missing lowering failure")
	if zero == "" {
		zero = e.zeroValue(shape)
	}
	return e.local(result + ".Value().UnwrapOr(" + zero + ")")
}
func (e *lowerEmitter) inputArgs(context string) string {
	args := "," + context
	for _, name := range e.orderedInputs() {
		args += "," + name
	}
	return args
}
func (a *lowerAnalysis) orderedInputs() []string {
	names := make([]string, len(a.inputs))
	for _, name := range a.inputs {
		var i int
		fmt.Sscanf(name, "Input%d", &i)
		names[i] = name
	}
	return names
}
func (a *lowerAnalysis) passInputs() []passInput {
	var inputs []passInput
	for _, name := range a.orderedInputs() {
		for typ, input := range a.inputs {
			if input == name {
				inputs = append(inputs, passInput{name, a.leanType(typ), a.model.inputModule(a.attrRender, typ)})
			}
		}
	}
	return inputs
}
func (e *lowerEmitter) childContext(arg lowerArg) (string, error) {
	if len(arg.contexts) == 0 {
		return "context", nil
	}
	name, err := e.contextHelper(e.node, arg.contexts[0])
	if err != nil {
		return "", err
	}
	return e.unwrap(name+"(context,node)", lowerShape{}, "context"), nil
}

func (e *lowerEmitter) childCall(arg lowerArg, field attrField, seed string) (string, error) {
	context, err := e.childContext(arg)
	if err != nil {
		return "", err
	}
	return "lower" + field.sort + "(node." + field.name + seed + e.inputArgs(context) + ")", nil
}

// A list mapper accumulates in reverse order, just like sequence rules. A
// splice passes its existing seed directly into each list-producing child.
func (e *lowerEmitter) listChild(arg lowerArg, field attrField, seed string) (string, error) {
	context, err := e.childContext(arg)
	if err != nil {
		return "", err
	}
	child := e.shapes[field.sort]
	splice := seed != ""
	list := child
	childSeed := ",acc.Values"
	if !splice {
		list = listShape(child.value)
		seed = list.value + "{}"
		childSeed = ""
		if child.item != "" {
			childSeed = "," + child.value + "{}"
		}
	}
	name := fmt.Sprintf("lower%sList%d", e.node.variant.name, e.counter)
	e.counter++
	inputTypes := map[string]string{}
	for typ, input := range e.inputs {
		inputTypes[input] = typ
	}
	fields, init, keep, args := "", "", "", ""
	for _, input := range e.orderedInputs() {
		fields += input + " " + inputTypes[input] + ";"
		init += input + ":" + input + ","
		keep += input + ":acc." + input + ","
		args += ",acc." + input
	}
	fmt.Fprintf(e.helpers, "type %sState struct { Values %s; Context %s; Failure lean.Option[gosetta.Diagnostics]; %s }\n", name, list.value, e.contextName(), fields)
	fmt.Fprintf(e.helpers, "func %sStep(value ast.%s,acc %sState) lean.FoldControl[%sState] {\n", name, field.sort, name, name)
	fmt.Fprintf(e.helpers, "next:=lower%s(value%s,acc.Context%s)\n", field.sort, childSeed, args)
	fmt.Fprintf(e.helpers, "if !next.IsOk(){return lean.FoldControl[%sState]{State:%sState{Values:acc.Values,Context:acc.Context,Failure:next.Error(),%s},Stop:true}}\n", name, name, keep)
	if splice {
		e.helpers.WriteString("values:=next.Value().UnwrapOr(acc.Values)\n")
	} else {
		fmt.Fprintf(e.helpers, "item:=next.Value().UnwrapOr(%s)\n", e.zeroValue(child))
		item := "item"
		if child.item != "" {
			item = e.reverse(child, item)
		}
		fmt.Fprintf(e.helpers, "values:=lean.Cons(%s,acc.Values)\n", item)
	}
	fmt.Fprintf(e.helpers, "return lean.FoldControl[%sState]{State:%sState{Values:values,Context:acc.Context,Failure:lean.None[gosetta.Diagnostics](),%s},Stop:false}\n}\n", name, name, keep)
	result := e.local("lean.FoldListUntil(node." + field.name + "," + name + "State{Values:" + seed + ",Context:" + context + ",Failure:lean.None[gosetta.Diagnostics]()," + init + "}," + name + "Step).State")
	fmt.Fprintf(e.out, "if %s.Failure.IsSome(){return lean.Err[%s](%s.Failure.UnwrapOr(failureDiagnostics(%q, %q, %q)))}\n", result, e.result.value, result, e.ctx.Package, "missing_failure", "missing lowering failure")
	if splice {
		return result + ".Values", nil
	}
	fmt.Fprintf(e.helpers, "func %sPrepend(value %s,acc %s) %s { return lean.Cons(value,acc) }\n", name, child.value, list.value, list.value)
	return e.local("lean.FoldList(" + result + ".Values," + list.value + "{}," + name + "Prepend)"), nil
}

// optionalChild lowers a present child. A splice returns its seed for an absent
// child, any other child stays absent.
func (e *lowerEmitter) optionalChild(arg lowerArg, field attrField, seed string) (string, error) {
	context, err := e.childContext(arg)
	if err != nil {
		return "", err
	}
	child := e.shapes[field.sort]
	name := fmt.Sprintf("lower%sOptional%d", e.node.variant.name, e.counter)
	e.counter++
	inputTypes := map[string]string{}
	for typ, input := range e.inputs {
		inputTypes[input] = typ
	}
	params := ", context " + e.contextName()
	for _, input := range e.orderedInputs() {
		params += ", " + input + " " + inputTypes[input]
	}
	node := "input.UnwrapOr(" + e.inputZero(field.sort) + ")"
	if seed != "" {
		fmt.Fprintf(e.helpers, "func %s(input lean.Option[ast.%s], seed %s%s) lean.Result[%s,%s] {\n", name, field.sort, child.value, params, child.value, e.failure)
		fmt.Fprintf(e.helpers, "if input.IsSome() { return lower%s(%s,seed%s) }\nreturn lean.Ok[%s,%s](seed)\n}\n", field.sort, node, e.inputArgs("context"), child.value, e.failure)
		return e.unwrap(name+"(node."+field.name+","+seed+e.inputArgs(context)+")", child, ""), nil
	}
	result := optionShape(child.value)
	childSeed, value := "", "result.Value().UnwrapOr("+e.zeroValue(child)+")"
	if child.item != "" {
		childSeed, value = ","+child.value+"{}", e.reverse(child, value)
	}
	fmt.Fprintf(e.helpers, "func %s(input lean.Option[ast.%s]%s) lean.Result[%s,%s] {\nif input.IsSome() {\n", name, field.sort, params, result.value, e.failure)
	fmt.Fprintf(e.helpers, "result := lower%s(%s%s%s)\n", field.sort, node, childSeed, e.inputArgs("context"))
	fmt.Fprintf(e.helpers, "if !result.IsOk() { return lean.Err[%s](result.Error().UnwrapOr(failureDiagnostics(%q, %q, %q))) }\n", result.value, e.ctx.Package, "missing_failure", "missing lowering failure")
	fmt.Fprintf(e.helpers, "return lean.Ok[%s,%s](lean.Some(%s))\n}\n", result.value, e.failure, value)
	fmt.Fprintf(e.helpers, "return lean.Ok[%s,%s](lean.None[%s]())\n}\n", result.value, e.failure, child.value)
	return e.unwrap(name+"(node."+field.name+e.inputArgs(context)+")", result, ""), nil
}

func (e *lowerEmitter) expression(arg lowerArg) (string, error) {
	switch arg.kind {
	case "sequence", "emit", "splice":
		shape := e.shape(arg.result)
		value, err := e.accumulate(arg, shape, shape.value+"{}")
		if err != nil {
			return "", err
		}
		return e.reverse(shape, value), nil
	case "field", "child":
		field, _, err := e.selectField(e.node, arg.value)
		if err != nil {
			return "", err
		}
		accessed := "node." + field.name
		if arg.kind == "field" {
			return accessed, nil
		}
		if field.optional {
			return e.optionalChild(arg, field, "")
		}
		if field.list {
			return e.listChild(arg, field, "")
		}
		shape := e.shapes[field.sort]
		seed := ""
		if shape.item != "" {
			seed = "," + shape.value + "{}"
		}
		call, err := e.childCall(arg, field, seed)
		if err != nil {
			return "", err
		}
		value := e.unwrap(call, shape, "")
		if shape.item != "" {
			value = e.local(e.reverse(shape, value))
		}
		return value, nil
	case "table", "index":
		name, _, err := e.lowerInput(arg)
		return name, err
	default:
		name, fn, shape, fallible, err := e.function(arg)
		if err != nil {
			return "", err
		}
		inputs := []string{}
		switch arg.kind {
		case "call":
			inputs = append(inputs, "context")
		case "ruleHelper":
			inputs = append(inputs, "context", "node")
		}
		for _, input := range arg.args {
			expr, err := e.expression(input)
			if err != nil {
				return "", err
			}
			inputs = append(inputs, expr)
		}
		expr := name + "(" + strings.Join(inputs, ",") + ")"
		if fallible {
			zero := ""
			if payload := lowerResultPayload(fn.Out(0)); payload != nil && shape.item == "" && payload.PkgPath() != e.target {
				zero = e.zero(payload)
			}
			return e.unwrap(expr, shape, zero), nil
		}
		return e.local(expr), nil
	}
}
func lowerResultPayload(typ reflect.Type) reflect.Type {
	value, ok := typ.MethodByName("Value")
	if !ok {
		return nil
	}
	unwrap, ok := value.Type.Out(0).MethodByName("UnwrapOr")
	if !ok {
		return nil
	}
	return unwrap.Type.Out(0)
}

func (e *lowerEmitter) accumulate(arg lowerArg, shape lowerShape, seed string) (string, error) {
	switch arg.kind {
	case "sequence":
		for _, step := range arg.args {
			next, err := e.accumulate(step, shape, seed)
			if err != nil {
				return "", err
			}
			seed = next
		}
		return seed, nil
	case "emit":
		arg.kind = "ruleHelper"
		value, err := e.expression(arg)
		if err != nil {
			return "", err
		}
		return e.local("lean.Cons(" + value + "," + seed + ")"), nil
	case "child", "splice":
		field, _, err := e.selectField(e.node, arg.value)
		if err != nil {
			return "", err
		}
		if arg.kind == "splice" && field.optional {
			return e.optionalChild(arg, field, seed)
		}
		if arg.kind == "splice" {
			return e.listChild(arg, field, seed)
		}
		if !field.list {
			call, err := e.childCall(arg, field, ","+seed)
			if err != nil {
				return "", err
			}
			return e.unwrap(call, shape, ""), nil
		}
	}
	value, err := e.expression(arg)
	if err != nil {
		return "", err
	}
	return e.local("lean.FoldList(" + value + "," + seed + "," + e.listStep(shape) + ")"), nil
}

func (a *lowerAnalysis) listStep(shape lowerShape) string {
	return a.listSteps[shape]
}

func (a *lowerAnalysis) reverse(shape lowerShape, value string) string {
	return "lean.FoldList(" + value + "," + shape.value + "{}," + a.listStep(shape) + ")"
}
func (a *lowerAnalysis) render() ([]SourceFile, error) {
	var out, helpers strings.Builder
	fmt.Fprintf(&out, "package %s\n", a.ctx.Package)
	out.WriteString(diagnosticHelper)
	a.listSteps = make(map[lowerShape]string)
	emitListStep := func(shape lowerShape) {
		if shape.item == "" || a.listSteps[shape] != "" {
			return
		}
		a.listSteps[shape] = fmt.Sprintf("prependLowered%d", len(a.listSteps))
		fmt.Fprintf(&out, "func %s(value %s,acc %s) %s {return lean.Cons(value,acc)}\n", a.listStep(shape), shape.item, shape.value, shape.value)
	}
	var emitExpressions func(lowerArg)
	emitExpressions = func(arg lowerArg) {
		if arg.result != nil {
			emitListStep(a.shape(arg.result))
		}
		for _, child := range arg.args {
			emitExpressions(child)
		}
	}
	for _, sort := range a.reached {
		emitListStep(a.shapes[sort.name])
		for _, variant := range sort.variants {
			emitExpressions(a.nodes[variant.name].rule.expr)
		}
	}
	inputTypes := map[string]string{}
	for typ, name := range a.inputs {
		inputTypes[name] = typ
	}
	params, args := "", ",context"
	for _, name := range a.orderedInputs() {
		params += "," + name + " " + inputTypes[name]
		args += "," + name
	}
	for _, sort := range a.reached {
		result := a.shapes[sort.name]
		acc := ""
		if result.item != "" {
			acc = ", seed " + result.value
		}
		usesNode := false
		var cases strings.Builder
		for _, variant := range sort.variants {
			n := a.nodes[variant.name]
			if sort.enum {
				fmt.Fprintf(&cases, "case ast.%s:\n", variant.name)
			}
			e := lowerEmitter{lowerAnalysis: a, out: &cases, helpers: &helpers, node: n, result: result}
			var value string
			if result.item != "" && n.rule.expr.kind == "child" {
				field, _, err := a.selectField(n, n.rule.expr.value)
				if err != nil {
					return nil, err
				}
				if !field.list {
					usesNode = true
					call, err := e.childCall(n.rule.expr, field, ",seed")
					if err != nil {
						return nil, err
					}
					fmt.Fprintf(&cases, "return %s\n", call)
					continue
				}
			}
			start := cases.Len()
			var err error
			if result.item != "" {
				value, err = e.accumulate(n.rule.expr, result, "seed")
			} else {
				value, err = e.expression(n.rule.expr)
			}
			if err != nil {
				return nil, err
			}
			body := cases.String()[start:]
			usesNode = usesNode || strings.Contains(value, "node.") || strings.Contains(body, "node.") || strings.Contains(body, ",node)")

			fmt.Fprintf(&cases, "return lean.Ok[%s,%s](%s)\n", result.value, a.failure, value)
		}
		fmt.Fprintf(&out, "func lower%s(input ast.%s%s, context %s%s) lean.Result[%s,%s]{\n",
			sort.name, sort.name, acc, a.contextName(), params, result.value, a.failure)
		if sort.enum {
			binder := ""
			if usesNode {
				binder = "node:="
			}
			fmt.Fprintf(&out, "switch %sinput.Case().(type){\n%s}\nreturn lean.Err[%s](failureDiagnostics(%q, %q, %q))\n",
				binder, cases.String(), result.value, a.ctx.Package, "unknown_variant", "unknown AST variant")
		} else {
			if usesNode {
				out.WriteString("node:=input\n")
			}
			out.WriteString(cases.String())
		}
		out.WriteString("}\n")
	}
	out.WriteString(helpers.String())
	result := a.shapes[a.root]
	if a.abstract && a.model != nil {
		fmt.Fprintf(&out, "\n%s\n", a.model.abstractAssume("Run", a.passInputs()))
	} else if a.model != nil {
		binders := append([]string{"program"}, a.orderedInputs()...)
		fmt.Fprintln(&out, a.model.assume(strings.Join(binders, " ")))
	} else {
		fmt.Fprintln(&out, "//golean:export")
	}
	fmt.Fprintf(&out, "func Run(program ast.%s%s) lean.Result[%s,%s]{context := %s(program); return lower%s(program%s)}\n", a.root, params, result.value, a.failure, a.initialize, a.root, args)
	body := measureRecursion(out.String())
	files := a.file(body)
	if a.abstract && a.model != nil {
		files = append(files, a.model.abstractPass(passContract{
			input: leanGoName(a.ast, a.root), inputModule: a.model.dependencyModule(a.ast),
			output: leanGoName(a.target, a.spec.root.name), outputModule: a.model.dependencyModule(a.target),
			inputs: a.passInputs(),
		}))
	} else if a.model != nil {
		model, err := a.model.lower(a)
		if err != nil {
			return nil, err
		}
		files = append(files, model)
	}
	return files, nil
}
