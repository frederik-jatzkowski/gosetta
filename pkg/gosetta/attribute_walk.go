//go:build gosetta

package gosetta

import (
	"fmt"
	"maps"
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
		index, err = indexKey(typ)
		if err != nil {
			return index, err
		}
	}
	return index, nil
}

func indexKey(typ reflect.Type) (attrIndex, error) {
	index := attrIndex{key: typ}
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
	return index, nil
}

func (p *AttrSpec) indexInfo() (attrIndex, reflect.Type, string, error) {
	if p == nil {
		return attrIndex{}, nil, "", fmt.Errorf("invalid attribute index dependency")
	}
	index, err := attrIndexOf(p)
	return index, p.typ, "AttributeIndex", err
}

func (r *attrRender) renderAttr(p *AttrSpec, rules map[string]*attrRule) ([]SourceFile, error) {
	var out, declarations, walk, helpers, indexDeclarations strings.Builder
	modelRender := *r
	modelRender.imports = maps.Clone(r.imports)
	if r.model != nil {
		modelRender.ctx.Package += "model"
	}
	if err := modelRender.declarations(&declarations, p.attribute, p.typ, rules); err != nil {
		return nil, err
	}
	if r.model == nil {
		r.imports = modelRender.imports
	}
	for _, ref := range p.indices {
		if _, _, _, err := r.attributeIndexInput(ref); err != nil {
			return nil, err
		}
	}
	r.imports[diagnosticsImport] = "gosetta"
	failure := r.qualifier(diagnosticsImport) + "Diagnostics"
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
		fmt.Fprintf(&indexDeclarations, "\ntype AttributeIndex struct { Values lean.OrderedMap[%s,%s] }\ntype Output struct { Program %s; Index AttributeIndex }\n", index.scalar, attribute, r.root)
		fmt.Fprintf(&indexDeclarations, "//golean:export\nfunc (index AttributeIndex) Lookup(key %s) lean.Option[%s] {return index.Values.Find(key%s)}\n", r.typeName(index.key), attribute, index.id)
	}
	modelNames := map[string]bool{}
	if r.model == nil {
		out.WriteString(declarations.String())
		out.WriteString(indexDeclarations.String())
	} else {
		fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
		if index.key != nil {
			modelNames["AttributeIndex"], modelNames["Output"] = true, true
		}
		for _, sort := range r.sorts {
			if sort.enum {
				modelNames[sort.name] = true
			}
			for _, variant := range sort.variants {
				modelNames[variant.name] = true
				if sort.enum {
					name := "New" + sort.name + variant.name
					modelNames[name] = true
				}
			}
		}
	}
	for _, s := range r.sorts {
		fmt.Fprintf(&walk, "\ntype step%s struct { Node %s; State passState }\n", s.name, s.name)
		var cases strings.Builder
		usesNode := false
		for _, v := range s.variants {
			if s.enum {
				fmt.Fprintf(&cases, "case ast.%s:\n", v.name)
			}
			state := "entered"
			cases.WriteString("entered := current.advance()\n")
			var fields []string
			var rebuildLists strings.Builder
			for _, f := range v.fields {
				usesNode = true
				val := "node." + f.name
				if f.sort != "" {
					child := "child" + f.name
					switch {
					case f.optional:
						fmt.Fprintf(&cases, "%s := %s(%s,%s)\n", child, optionalWalker(f.sort), val, state)
						state = child + ".State"
						val = child + ".Node"
					case f.list:
						list := "lean.List[" + f.sort + "]"
						acc := "walk" + v.name + f.name + "List"
						fmt.Fprintf(&helpers, "type %s struct { Nodes %s; State passState }\n", acc, list)
						fmt.Fprintf(&helpers, "func %sStep(value ast.%s, acc %s) lean.FoldControl[%s] {\n", acc, f.sort, acc, acc)
						fmt.Fprintf(&helpers, "next := walk%s(value,acc.State)\nreturn lean.FoldControl[%s]{State:%s{Nodes:lean.Cons(next.Node,acc.Nodes),State:next.State},Stop:next.State.Failure.IsSome()}\n}\n", f.sort, acc, acc)
						fmt.Fprintf(&helpers, "func %sPrepend(value %s, acc %s) %s { return lean.Cons(value,acc) }\n", acc, f.sort, list, list)
						fmt.Fprintf(&cases, "%s := lean.FoldListUntil(%s,%s{Nodes:%s{},State:%s},%sStep).State\n", child, val, acc, list, state, acc)
						state = child + ".State"
						val = "rebuilt" + f.name
						fmt.Fprintf(&rebuildLists, "%s := lean.FoldList(%s.Nodes,%s{},%sPrepend)\n", val, child, list, acc)
					default:
						fmt.Fprintf(&cases, "%s := walk%s(%s,%s)\n", child, f.sort, val, state)
						state = child + ".State"
						val = child + ".Node"
					}
				}
				fields = append(fields, f.name+":"+val)
			}
			if state != "entered" || rules[v.name] != nil && len(v.fields) != 0 {
				fmt.Fprintf(&cases, "if %s.Failure.IsSome() { return step%s{Node:zero,State:%s} }\n", state, s.name, state)
			}
			cases.WriteString(rebuildLists.String())
			if rule := rules[v.name]; rule != nil {
				var expr string
				var step reflect.Type
				var optional, fallible bool
				var err error
				if p.state != nil {
					expr, step, err = r.stateExpression(p, v, rule, fields, state)
				} else {
					expr, optional, fallible, err = r.ruleExpression(p, v, rule, fields)
				}
				if err != nil {
					return nil, fmt.Errorf("%s: %w", v.name, err)
				}
				switch {
				case optional:
					code, message := "attribute.missing_declaration", `"missing declaration"`
					if rule.op == "reference" {
						field, _, _ := attrSelector(rule.node, rule.input)
						code, message = "attribute.unresolved_name", `"unresolved name \""+node.`+field+`+"\""`
					}
					fmt.Fprintf(&cases, "value := %s\nif !value.IsSome() {return step%s{Node:zero,State:%s.fail(%q,%s,%s)}}\nresolved := value.UnwrapOr(%s)\n", expr, s.name, state, code, message, v.spanOf(), r.zero(p.typ))
				case step != nil:
					fmt.Fprintf(&cases, "value := %s\nif !value.IsOk() {return step%s{Node:zero,State:%s.withFailure(value.Error())}}\nresult := value.Value().UnwrapOr(%s{Attribute:%s,State:%s.Threaded})\nresolved := result.Attribute\nthreaded := %s.withThreaded(result.State)\n", expr, s.name, state, r.typeName(step), r.zero(p.typ), state, state)
					state = "threaded"
				case fallible:
					fmt.Fprintf(&cases, "value := %s\nif !value.IsOk() {return step%s{Node:zero,State:%s.withFailure(value.Error())}}\nresolved := value.Value().UnwrapOr(%s)\n", expr, s.name, state, r.zero(p.typ))
				default:
					fmt.Fprintf(&cases, "resolved := %s\n", expr)
				}
				fields = append(fields, p.attribute+":resolved")
				if rule.indexed {
					name, _, _ := attrSelector(rule.node, rule.key)
					fmt.Fprintf(&cases, "key := node.%s%s\nif %s.Index.Values.Find(key).IsSome() {return step%s{Node:zero,State:%s.fail(%q,%q,%s)}}\nindexed := %s.withIndex(AttributeIndex{Values:%s.Index.Values.Insert(key,resolved)})\n", name, index.id, state, s.name, state, "attribute.duplicate_key", "duplicate attribute key", v.spanOf(), state, state)
					state = "indexed"
				}
			}
			node := v.name + "{" + strings.Join(fields, ",") + "}"
			if s.enum {
				node = "New" + s.name + v.name + "(" + node + ")"
			}
			fmt.Fprintf(&cases, "return step%s{Node:%s,State:%s.advance()}\n", s.name, node, state)
		}
		fmt.Fprintf(&walk, "func walk%s(input ast.%s,current passState) step%s {\nzero := %s\nif current.Failure.IsSome() {return step%s{Node:zero,State:current}}\n", s.name, s.name, s.name, r.treeZero(s.name, p, rules), s.name)
		if s.enum {
			walk.WriteString("switch ")
			if usesNode {
				walk.WriteString("node:=")
			}
			fmt.Fprintf(&walk, "input.Case().(type) {\n%s}\nreturn step%s{Node:zero,State:current.fail(%q,%q,lean.None[gosetta.SourceSpan]())}\n", cases.String(), s.name, "attribute", "unknown AST variant")
		} else {
			if usesNode {
				walk.WriteString("node:=input\n")
			}
			walk.WriteString(cases.String())
		}
		walk.WriteString("}\n")
	}
	for _, name := range optionalSorts(r.sorts) {
		fmt.Fprintf(&helpers, `type maybe%[1]s struct { Node lean.Option[%[1]s]; State passState }
func %[2]s(input lean.Option[ast.%[1]s],current passState) maybe%[1]s {
	if input.IsSome() {
		next := walk%[1]s(input.UnwrapOr(%[3]s),current)
		return maybe%[1]s{Node:lean.Some(next.Node),State:next.State}
	}
	return maybe%[1]s{Node:lean.None[%[1]s](),State:current}
}
`, name, optionalWalker(name), r.inputZero(name))
	}
	args, fields, init, reuse := r.stateInputs()
	var threaded string
	if p.state != nil {
		first, err := p.state.initial(r)
		if err != nil {
			return nil, err
		}
		threaded = r.typeName(p.state.typ)
		fields += "Threaded " + threaded + ";"
		init += "Threaded:" + first + ","
		reuse += "Threaded:s.Threaded,"
	}
	var inputs []passInput
	if r.model != nil {
		for _, arg := range strings.Split(strings.TrimPrefix(args, ","), ",") {
			if name, typ, ok := strings.Cut(arg, " "); ok {
				inputs = append(inputs, passInput{name, r.leanType(typ), r.model.inputModule(r, typ)})
			}
		}
	}
	out.WriteString(diagnosticHelper)
	fmt.Fprintf(&out, "\ntype passState struct { Clock uint64; Failure lean.Option[%s]; Index %s; %s }\n", failure, indexType, fields)
	fmt.Fprintf(&out, "func (s passState) advance() passState {return passState{Clock:s.Clock+1,Failure:s.Failure,Index:s.Index,%s}}\n", reuse)
	fmt.Fprintf(&out, "func (s passState) fail(code string, message string, span lean.Option[gosetta.SourceSpan]) passState {return s.withFailure(lean.Some(lean.Cons(gosetta.NewDiagnostic(%q, code, message, span), gosetta.Diagnostics{})))}\n", r.ctx.Package)
	fmt.Fprintf(&out, "func (s passState) withFailure(failure lean.Option[%s]) passState {return passState{Clock:s.Clock,Failure:failure,Index:s.Index,%s}}\n", failure, reuse)
	if index.key != nil {
		fmt.Fprintf(&out, "func (s passState) withIndex(index AttributeIndex) passState {return passState{Clock:s.Clock,Failure:s.Failure,Index:index,%s}}\n", reuse)
	}
	if p.state != nil {
		fmt.Fprintf(&out, "func (s passState) withThreaded(threaded %s) passState {return passState{Clock:s.Clock,Failure:s.Failure,Index:s.Index,%s}}\n", threaded, strings.Replace(reuse, "Threaded:s.Threaded", "Threaded:threaded", 1))
	}
	out.WriteString(helpers.String())
	out.WriteString(walk.String())
	result := "final.Node"
	if index.key != nil {
		result = "Output{Program:final.Node,Index:final.State.Index}"
	}
	if r.model == nil {
		fmt.Fprintln(&out, "\n//golean:export")
	} else if p.abstract {
		fmt.Fprintf(&out, "\n%s\n", r.model.abstractAssume("Run", inputs))
	} else {
		binders := []string{"program"}
		for _, input := range inputs {
			binders = append(binders, input.name)
		}
		fmt.Fprintln(&out, r.model.assume(strings.Join(binders, " ")))
	}
	fmt.Fprintf(&out, "func Run(program ast.%s%s) lean.Result[%s,%s] {\ninitial:=passState{Clock:0,Failure:lean.None[%s](),Index:%s,%s}\nfinal:=walk%s(program,initial)\nif final.State.Failure.IsSome() {return lean.Err[%s](final.State.Failure.UnwrapOr(failureDiagnostics(%q, %q, %q)))}\nreturn lean.Ok[%s,%s](%s)\n}\n", r.root, args, resultType, failure, failure, emptyIndex, init, r.root, resultType, r.ctx.Package, "missing_failure", "missing failure", resultType, failure, result)
	body := measureRecursion(out.String())
	if r.model != nil {
		body = qualifyModelNames(body, r.qualifier(r.model.importPath()), modelNames)
	}
	files := r.file(body)
	if r.model != nil {
		var model SourceFile
		if p.abstract {
			path := r.model.importPath()
			model = r.model.abstractPass(passContract{
				input: leanGoName(r.ast, r.root), inputModule: r.model.dependencyModule(r.ast),
				output: leanGoName(path, resultType), outputModule: r.model.moduleName(path, r.ctx.Package+"model"),
				inputs: inputs,
			})
		} else if model, err = r.model.attribute(r, p, rules, index, inputs); err != nil {
			return nil, err
		}
		types := modelRender.file(declarations.String())[0]
		types.Filename = "model/types_gen.go"
		files = append(files, types, model)
		if index.key != nil {
			indexRender := *r
			indexRender.ctx.Package += "model"
			indexFile := indexRender.file("package " + indexRender.ctx.Package + "\n" + indexDeclarations.String())[0]
			indexFile.Filename = "model/index_gen.go"
			files = append(files, indexFile)
		}
	}
	return files, nil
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

func (r *attrRender) ruleExpression(p *AttrSpec, v attrVariant, rule *attrRule, fields []string) (expr string, optional, fallible bool, err error) {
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
	case "compute":
		name, fn, err := r.helper(rule.input)
		if err != nil {
			return "", false, false, err
		}
		pkg := r.ctx.ImportPath
		if r.model != nil {
			pkg = r.model.importPath()
		}
		if fn.IsVariadic() || fn.NumIn() != 1+len(rule.indices) || fn.NumOut() != 1 ||
			fn.In(0).PkgPath() != pkg || fn.In(0).Name() != v.name || fn.In(0).Kind() != reflect.Struct ||
			fn.Out(0).PkgPath() != leanImport || !strings.HasPrefix(fn.Out(0).Name(), "Result[") ||
			!r.result(fn.Out(0), p.typ) {
			return "", false, false, fmt.Errorf("helper %s must take output variant %s followed by its selected indices and return the compiler result", name, v.name)
		}
		prepared := strings.Join(append(append([]string(nil), fields...), p.attribute+":"+r.zero(p.typ)), ",")
		args := []string{v.name + "{" + prepared + "}"}
		for i, ref := range rule.indices {
			input, pkg, typ, err := r.attributeIndexInput(ref)
			if err != nil {
				return "", false, false, err
			}
			param := fn.In(i + 1)
			if param.PkgPath() != pkg || param.Name() != typ {
				return "", false, false, fmt.Errorf("helper %s index argument %d must be %s.%s", name, i+1, pkg, typ)
			}
			args = append(args, "entered."+input)
		}
		expr = name + "(" + strings.Join(args, ",") + ")"
		fallible = true
	case "declaration", "reference":
		dep, _ := dependencyLocation(r.ctx, rule.table.stage)
		owner := dep.ImportPath
		if r.model != nil {
			owner = r.model.owner(rule.table.stage)
		}
		if p.typ.PkgPath() != owner || p.typ.Name() != "Key" {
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

	}
	return expr, optional, fallible, err
}

func (r *attrRender) treeZero(name string, p *AttrSpec, rules map[string]*attrRule) string {
	for _, sort := range r.sorts {
		if sort.name != name || sort.enum {
			continue
		}
		record := sort.variants[0]
		fields := make([]string, 0, len(record.fields)+1)
		for _, field := range record.fields {
			value := ""
			switch {
			case field.list:
				value = field.typ + "{}"
			case field.optional:
				value = "lean.None[" + field.sort + "]()"
			case field.sort != "":
				value = r.treeZero(field.sort, p, rules)
			default:
				value = r.zero(field.value)
			}
			fields = append(fields, field.name+":"+value)
		}
		if rules[record.name] != nil {
			fields = append(fields, p.attribute+":"+r.zero(p.typ))
		}
		return name + "{" + strings.Join(fields, ",") + "}"
	}
	return name + "{}"
}
