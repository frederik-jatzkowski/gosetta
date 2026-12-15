package gosetta

import (
	"fmt"
	"reflect"
	"strings"
)

type lowerEmitter struct {
	*lowerAnalysis
	out     *strings.Builder
	node    *lowerNode
	result  lowerShape
	counter int
}

func (a *lowerAnalysis) zeroValue(shape lowerShape) string {
	if shape.item != "" {
		return shape.value + "{}"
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
	fmt.Fprintf(e.out, "if !%s.IsOk(){return lean.Err[%s](%s.Error().UnwrapOr(%s{Stage:%q,Message:%q}))}\n",
		result, e.result.value, result, e.failure, e.ctx.Package, "missing lowering failure")
	if zero == "" {
		zero = e.zeroValue(shape)
	}
	return e.local(result + ".Value().UnwrapOr(" + zero + ")")
}
func (e *lowerEmitter) inputArgs() string {
	args := ",context"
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
func (e *lowerEmitter) expression(arg LowerArg) (string, error) {
	switch arg.kind {
	case "field", "child":
		field, _, err := e.selectField(e.node, arg.value)
		if err != nil {
			return "", err
		}
		accessed := "node." + field.name
		if arg.kind == "field" {
			return accessed, nil
		}
		shape := e.shapes[field.sort]
		args := e.inputArgs()
		if shape.item != "" {
			args = "," + shape.value + "{}" + args
		}
		value := e.unwrap("lower"+field.sort+"("+accessed+args+")", shape, "")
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

func (a *lowerAnalysis) listStep(shape lowerShape) string {
	for _, sort := range a.sorts {
		for _, variant := range sort.variants {
			if a.nodes[variant.name].seq == shape || a.shapes[sort.name] == shape {
				return "prepend" + variant.name
			}
		}
	}
	return "prependUnknown"
}
func (a *lowerAnalysis) reverse(shape lowerShape, value string) string {
	return "lean.FoldList(" + value + "," + shape.value + "{}," + a.listStep(shape) + ")"
}
func (a *lowerAnalysis) render() ([]SourceFile, error) {
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", a.ctx.Package)
	if a.emptyContext() {
		out.WriteString("\ntype EmptyContext struct{}\n")
	}
	emitted := map[lowerShape]bool{}
	for _, sort := range a.sorts {
		for _, variant := range sort.variants {
			for _, shape := range []lowerShape{a.nodes[variant.name].seq, a.shapes[sort.name]} {
				if shape.item == "" || emitted[shape] {
					continue
				}
				emitted[shape] = true
				fmt.Fprintf(&out, "func %s(value %s,acc %s) %s {return lean.Cons(value,acc)}\n", a.listStep(shape), shape.item, shape.value, shape.value)
			}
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
	for _, sort := range a.sorts {
		result := a.shapes[sort.name]
		acc := ""
		if result.item != "" {
			acc = ", seed " + result.value
		}
		recursive := false
		usesNode := false
		var cases strings.Builder
		for _, variant := range sort.variants {
			n := a.nodes[variant.name]
			for _, f := range variant.fields {
				recursive = recursive || f.sort == sort.name
			}
			fmt.Fprintf(&cases, "case ast.%s:\n", variant.name)
			e := lowerEmitter{lowerAnalysis: a, out: &cases, node: n, result: result}
			var value string
			if n.rule.isSequence {
				value = n.seq.value + "{}"
				if n.rule.wrapper == nil {
					value = "seed"
				}
				for _, step := range n.rule.sequence {
					if step.selector != nil {
						field, _, err := a.selectField(n, step.selector)
						if err != nil {
							return nil, err
						}
						usesNode = true
						value = e.unwrap("lower"+field.sort+"(node."+field.name+","+value+args+")", n.seq, "")
					} else {
						start := cases.Len()
						expr, err := e.expression(step.emit)
						if err != nil {
							return nil, err
						}
						usesNode = usesNode || strings.Contains(expr, "node.") || strings.Contains(cases.String()[start:], "node.") || strings.Contains(cases.String()[start:], ",node)")
						value = e.local("lean.Cons(" + expr + "," + value + ")")
					}
				}
				if n.rule.wrapper != nil {
					name, _, _, _, err := a.function(Construct(n.rule.wrapper))
					if err != nil {
						return nil, err
					}
					value = name + "(" + a.reverse(n.seq, value) + ")"
				}
			} else if result.item != "" && n.rule.expr.kind == "child" {
				field, _, err := a.selectField(n, n.rule.expr.value)
				if err != nil {
					return nil, err
				}
				usesNode = true
				fmt.Fprintf(&cases, "return lower%s(node.%s,seed%s)\n", field.sort, field.name, args)
				continue
			} else {
				start := cases.Len()
				var err error
				value, err = e.expression(n.rule.expr)
				if err != nil {
					return nil, err
				}
				usesNode = usesNode || strings.Contains(value, "node.") || strings.Contains(cases.String()[start:], "node.") || strings.Contains(cases.String()[start:], ",node)")
				if result.item != "" {
					value = "lean.FoldList(" + value + ",seed," + a.listStep(result) + ")"
				}
			}
			fmt.Fprintf(&cases, "return lean.Ok[%s,%s](%s)\n", result.value, a.failure, value)
		}
		if recursive {
			out.WriteString("//golean:termination:by sizeOf input\n")
		}
		binder := ""
		if usesNode {
			binder = "node:="
		}
		fmt.Fprintf(&out, "func lower%s(input ast.%s%s%s) lean.Result[%s,%s]{switch %sinput.Case().(type){\n%s}\nreturn lean.Err[%s](%s{Stage:%q,Message:%q})\n}\n",
			sort.name, sort.name, acc, ", context "+a.contextName()+params, result.value, a.failure, binder, cases.String(), result.value, a.failure, a.ctx.Package, "unknown AST variant")
	}
	result := a.shapes[a.root]
	if a.emptyContext() {
		args = strings.Replace(args, ",context", ",EmptyContext{}", 1)
	} else {
		params = ", context " + a.contextName() + params
	}
	fmt.Fprintf(&out, "//golean:export\nfunc Run(program ast.%s%s) lean.Result[%s,%s]{return lower%s(program%s)}\n", a.root, params, result.value, a.failure, a.root, args)
	files := a.file(out.String())
	files[0].Filename = "lower_gen.go"
	return files, nil
}
