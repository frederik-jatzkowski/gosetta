package gosetta

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

type attrIndex struct {
	key    reflect.Type
	scalar string
	id     string
}

func attrIndexOf(p *AttrSpec) (attrIndex, error) {
	var index attrIndex
	for _, rule := range p.rules {
		if !rule.indexed {
			continue
		}
		_, typ, err := attrSelector(rule.node, rule.key)
		if err != nil {
			return index, err
		}
		if index.key != nil && index.key != typ {
			return index, fmt.Errorf("index uses different key types")
		}
		index.key = typ
		switch typ.Kind() {
		case reflect.String, reflect.Uint32, reflect.Uint64, reflect.Int64:
			if typ.PkgPath() != "" {
				return index, fmt.Errorf("unsupported index key %s", typ)
			}
			index.scalar = typ.String()
		case reflect.Struct:
			field, ok := typ.FieldByName("ID")
			if !ok || field.Type != reflect.TypeFor[uint32]() || typ.NumField() != 1 {
				return index, fmt.Errorf("unsupported index key %s", typ)
			}
			index.scalar, index.id = "uint32", ".ID"
		default:
			return index, fmt.Errorf("unsupported index key %s", typ)
		}
	}
	return index, nil
}

func (r *attrRender) renderAttr(p *AttrSpec, rules map[string]*attrRule) ([]SourceFile, error) {
	var out, walk, helpers strings.Builder
	if err := r.declarations(&out, p, rules); err != nil {
		return nil, err
	}
	failure := r.qualifier(r.syntax) + "CompileError"
	attribute := r.typeName(p.typ)
	index, err := attrIndexOf(p)
	if err != nil {
		return nil, err
	}
	indexType := "bool"
	emptyIndex := "false"
	resultType := r.root
	if index.key != nil {
		indexType = "AttributeIndex"
		emptyIndex = "AttributeIndex{Values:lean.OrderedMap[" + index.scalar + "," + attribute + "]{}}"
		resultType = "Output"
		fmt.Fprintf(&out, "\ntype AttributeIndex struct { Values lean.OrderedMap[%s,%s] }\ntype Output struct { Program %s; Index AttributeIndex }\n", index.scalar, attribute, r.root)
		fmt.Fprintf(&out, "//golean:export\nfunc (index AttributeIndex) Lookup(key %s) lean.Option[%s] {return index.Values.Find(key%s)}\n", r.typeName(index.key), attribute, index.id)
	}
	for _, s := range r.sorts {
		fmt.Fprintf(&walk, "\ntype step%s struct { Node %s; State passState }\n", s.name, s.name)
		var cases strings.Builder
		recursive := false
		usesNode := false
		for _, v := range s.variants {
			fmt.Fprintf(&cases, "case ast.%s:\n", v.name)
			state := "entered"
			cases.WriteString("entered := current.advance()\n")
			var fields []string
			for _, f := range v.fields {
				usesNode = true
				val := "node." + f.name
				if f.sort != "" {
					recursive = recursive || f.sort == s.name
					child := "child" + f.name
					fmt.Fprintf(&cases, "%s := walk%s(%s,%s)\n", child, f.sort, val, state)
					state = child + ".State"
					val = child + ".Node"
				}
				fields = append(fields, f.name+":"+val)
			}
			if rule := rules[v.name]; rule != nil {
				if len(v.fields) != 0 {
					fmt.Fprintf(&cases, "if %s.Failure.IsSome() { return step%s{Node:zero,State:%s} }\n", state, s.name, state)
				}
				expr, optional, fallible, err := r.ruleExpression(&helpers, &cases, state, s.name, p, rules, v, rule)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", v.name, err)
				}
				switch {
				case optional:
					fmt.Fprintf(&cases, "value := %s\nif !value.IsSome() {return step%s{Node:zero,State:%s.fail(%q)}}\nresolved := value.UnwrapOr(%s)\n", expr, s.name, state, "missing "+rule.op, r.zero(p.typ))
				case fallible:
					fmt.Fprintf(&cases, "value := %s\nif !value.IsOk() {return step%s{Node:zero,State:%s.withFailure(value.Error())}}\nresolved := value.Value().UnwrapOr(%s)\n", expr, s.name, state, r.zero(p.typ))
				default:
					fmt.Fprintf(&cases, "resolved := %s\n", expr)
				}
				fields = append(fields, p.attribute+":resolved")
				if rule.indexed {
					name, _, _ := attrSelector(rule.node, rule.key)
					fmt.Fprintf(&cases, "key := node.%s%s\nif %s.Index.Values.Find(key).IsSome() {return step%s{Node:zero,State:%s.fail(%q)}}\nindexed := %s.withIndex(AttributeIndex{Values:%s.Index.Values.Insert(key,resolved)})\n", name, index.id, state, s.name, state, "duplicate attribute key", state, state)
					state = "indexed"
				}
			}
			fmt.Fprintf(&cases, "return step%s{Node:New%s%s(%s{%s}),State:%s.advance()}\n", s.name, s.name, v.name, v.name, strings.Join(fields, ","), state)
		}
		if recursive {
			fmt.Fprintln(&walk, "//golean:termination:by sizeOf input")
		}
		fmt.Fprintf(&walk, "func walk%s(input ast.%s,current passState) step%s {\nzero := %s{}\nif current.Failure.IsSome() {return step%s{Node:zero,State:current}}\nswitch ", s.name, s.name, s.name, s.name, s.name)
		if usesNode {
			walk.WriteString("node:=")
		}
		fmt.Fprintf(&walk, "input.Case().(type) {\n%s}\nreturn step%s{Node:zero,State:current.fail(%q)}\n}\n", cases.String(), s.name, "unknown AST variant")
	}
	args, fields, init, reuse := r.stateInputs()
	fmt.Fprintf(&out, "\ntype passState struct { Clock uint64; Failure lean.Option[%s]; Index %s; %s }\n", failure, indexType, fields)
	fmt.Fprintf(&out, "func (s passState) advance() passState {return passState{Clock:s.Clock+1,Failure:s.Failure,Index:s.Index,%s}}\n", reuse)
	fmt.Fprintf(&out, "func (s passState) fail(message string) passState {return s.withFailure(lean.Some(%s{Stage:%q,Message:message}))}\n", failure, r.ctx.Package)
	fmt.Fprintf(&out, "func (s passState) withFailure(failure lean.Option[%s]) passState {return passState{Clock:s.Clock,Failure:failure,Index:s.Index,%s}}\n", failure, reuse)
	if index.key != nil {
		fmt.Fprintf(&out, "func (s passState) withIndex(index AttributeIndex) passState {return passState{Clock:s.Clock,Failure:s.Failure,Index:index,%s}}\n", reuse)
	}
	out.WriteString(helpers.String())
	out.WriteString(walk.String())
	result := "final.Node"
	if index.key != nil {
		result = "Output{Program:final.Node,Index:final.State.Index}"
	}
	fmt.Fprintf(&out, "\n//golean:export\nfunc Run(program ast.%s%s) lean.Result[%s,%s] {\ninitial:=passState{Clock:0,Failure:lean.None[%s](),Index:%s,%s}\nfinal:=walk%s(program,initial)\nif final.State.Failure.IsSome() {return lean.Err[%s](final.State.Failure.UnwrapOr(%s{Stage:%q,Message:%q}))}\nreturn lean.Ok[%s,%s](%s)\n}\n", r.root, args, resultType, failure, failure, emptyIndex, init, r.root, resultType, failure, r.ctx.Package, "missing failure", resultType, failure, result)
	return r.file(out.String()), nil
}

func (r *attrRender) stateInputs() (args, fields, init, reuse string) {
	names := make([]string, 0, len(r.inputs))
	for name := range r.inputs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, typ := range names {
		name := r.inputs[typ]
		args += "," + name + " " + typ
		fields += name + " " + typ + ";"
		init += name + ":" + name + ","
		reuse += name + ":s." + name + ","
	}
	return
}

func (r *attrRender) ruleExpression(helpers, prelude *strings.Builder, state, sortName string, p *AttrSpec, rules map[string]*attrRule, v attrVariant, rule *attrRule) (expr string, optional, fallible bool, err error) {
	switch rule.op {
	case "value":
		value := reflect.ValueOf(rule.input)
		if !value.IsValid() || value.Type() != p.typ {
			return "", false, false, fmt.Errorf("value must have type %s", p.typ)
		}
		switch value.Kind() {
		case reflect.String:
			expr = fmt.Sprintf("%q", value.String())
		case reflect.Bool:
			expr = fmt.Sprint(value.Bool())
		case reflect.Int, reflect.Int64, reflect.Int32, reflect.Int16, reflect.Int8:
			expr = fmt.Sprint(value.Int())
		case reflect.Uint, reflect.Uint64, reflect.Uint32, reflect.Uint16, reflect.Uint8:
			expr = fmt.Sprint(value.Uint())
		default:
			return "", false, false, fmt.Errorf("unsupported constant %s", p.typ)
		}
		return r.typeName(p.typ) + "(" + expr + ")", false, false, nil
	case "child":
		expr, err = r.child(helpers, p, rules, v, rule.node, rule.input, 0)
	case "compute":
		var name string
		var fn reflect.Type
		name, fn, err = r.helper(rule.input)
		if err != nil {
			break
		}
		if fn.IsVariadic() || fn.NumIn() != len(rule.args) || fn.NumOut() != 1 {
			return "", false, false, fmt.Errorf("invalid signature for %s", name)
		}
		if fn.Out(0) != p.typ {
			if !r.result(fn.Out(0), p.typ) {
				return "", false, false, fmt.Errorf("invalid return type for %s", name)
			}
			fallible = true
		}
		args := make([]string, 0, len(rule.args))
		for i, arg := range rule.args {
			if ref, ok := arg.(referenceInput); ok {
				field, typ, err := attrSelector(rule.node, ref.selector)
				if err != nil {
					return "", false, false, err
				}
				dep := r.ctx.Dependencies[ref.table.stage]
				key := fn.In(i)
				if typ != reflect.TypeFor[string]() || key.PkgPath() != dep.ImportPath || key.Name() != "Key" {
					return "", false, false, fmt.Errorf("reference helper input %d requires the selected table key", i)
				}
				input, err := r.dependency(ref.table.stage, "DefTable")
				if err != nil {
					return "", false, false, err
				}
				lookup := fmt.Sprintf("reference%d", i)
				fmt.Fprintf(prelude, "%s:=entered.%s.ResolveAt(node.%s,entered.Clock)\nif !%s.IsSome() {return step%s{Node:zero,State:%s.fail(%q)}}\n", lookup, input, field, lookup, sortName, state, "missing reference")
				args = append(args, lookup+".UnwrapOr("+r.zero(key)+")")
			} else if child, ok := arg.(childInput); ok {
				if fn.In(i) != p.typ {
					return "", false, false, fmt.Errorf("child helper input must have type %s", p.typ)
				}
				read, err := r.child(helpers, p, rules, v, rule.node, child.selector, i)
				if err != nil {
					return "", false, false, err
				}
				args = append(args, read)
			} else {
				field, typ, err := attrSelector(rule.node, arg)
				if err != nil {
					return "", false, false, err
				}
				if fn.In(i) != typ {
					return "", false, false, fmt.Errorf("helper input %d requires %s", i, fn.In(i))
				}
				args = append(args, "node."+field)
			}
		}
		expr = name + "(" + strings.Join(args, ",") + ")"
	case "declaration", "reference":
		dep := r.ctx.Dependencies[rule.table.stage]
		if p.typ.PkgPath() != dep.ImportPath || p.typ.Name() != "Key" {
			return "", false, false, fmt.Errorf("attribute type must be the binding table key type")
		}
		var input string
		input, err = r.dependency(rule.table.stage, "DefTable")
		if err != nil {
			break
		}
		optional = true
		expr = "entered." + input + ".DeclarationAt(entered.Clock)"
		if rule.op == "reference" {
			field, typ, selectErr := attrSelector(rule.node, rule.input)
			if selectErr != nil {
				return "", false, false, selectErr
			}
			if typ != reflect.TypeFor[string]() {
				return "", false, false, fmt.Errorf("reference selector must return string")
			}
			expr = "entered." + input + ".ResolveAt(node." + field + ",entered.Clock)"
		}
	case "index":
		if rule.index.spec == nil || rule.index.spec.typ != p.typ {
			return "", false, false, fmt.Errorf("index payload must have type %s", p.typ)
		}
		idx, err := attrIndexOf(rule.index.spec)
		if err != nil {
			return "", false, false, err
		}
		field, typ, err := attrSelector(rule.node, rule.input)
		if err != nil {
			return "", false, false, err
		}
		if idx.key != typ {
			return "", false, false, fmt.Errorf("index key selector has incompatible type %s", typ)
		}
		input, err := r.dependency(rule.index.stage, "AttributeIndex")
		if err != nil {
			return "", false, false, err
		}
		return "entered." + input + ".Lookup(node." + field + ")", true, false, nil
	}
	return expr, optional, fallible, err
}
