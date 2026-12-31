package generator

import (
	"fmt"
	"strings"
)

func (p *ValidationSpec) render(ctx stageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *ValidationSpec) generate(ctx stageContext, model *passModel) ([]SourceFile, error) {
	nodes := []*Type{}
	for _, check := range p.checks {
		fn, err := attrFunction(check.helper)
		if err != nil {
			return nil, err
		}
		if typ := fn.Type; typ.NumIn() == 0 || typ.NumOut() != 1 || !resultFrom(typ.Out(0), nil, ctx.Compiler.Diagnostics) {
			return nil, fmt.Errorf("validation helper %s must take a node and return a lean.Result with the compiler diagnostics", fn.qualifiedName())
		}
		nodes = append(nodes, fn.Type.In(0))
	}
	r, err := prepareTreePass(ctx, p.upstream, nodes)
	if err != nil {
		return nil, err
	}
	r.imports[diagnosticsImport] = "gosetta"
	failure := r.qualifier(diagnosticsImport) + "Diagnostics"
	checks := map[string][]helperCall{}
	arguments := indexArguments{}
	for i, check := range p.checks {
		call, err := arguments.call(r, check.helper, check.indexes)
		if err != nil {
			return nil, err
		}
		node := nodes[i].Name()
		checks[node] = append(checks[node], call)
	}
	params, args := arguments.goArgs(r)
	var out, helpers strings.Builder
	fmt.Fprintf(&out, "package %s\n", ctx.Package)
	out.WriteString(diagnosticHelper)
	stateType := "lean.Option[" + failure + "]"
	if p.collecting {
		// Some distinguishes a failed check with no diagnostics from success.
		// Prepending lets the walker collect in linear time and reverse once.
		fmt.Fprintf(&out, "func prependDiagnostic(value %s, reversed %s) %s { return lean.Cons(value, reversed) }\n",
			r.qualifier(diagnosticsImport)+"Diagnostic", failure, failure)
	}
	// A list step carries the indexes in its state, since it takes only the element.
	listType, listStart, listResult := stateType, func(failure string) string { return failure }, ""
	stateFields, stateValues, initial, stateArgs := arguments.stateFields(r)
	if stateFields != "" {
		listType, listResult = "listState", ".Failure"
		listStart = func(failure string) string { return "listState{Failure: " + failure + initial + "}" }
		fmt.Fprintf(&out, "type listState struct {\nFailure %s\n%s}\n", stateType, stateFields)
	}
	listNext := func(failure string) string {
		if stateFields == "" {
			return failure
		}
		return "listState{Failure: " + failure + stateValues + "}"
	}
	// The fail-fast step ignores the previous state unless it holds indexes.
	stateName := "_"
	if stateFields != "" {
		stateName = "state"
	}
	for _, s := range r.sorts {
		usesNode := false
		var cases strings.Builder
		for _, v := range s.variants {
			if s.enum {
				fmt.Fprintf(&cases, "case ast.%s:\n", v.name)
			}
			state := "state"
			for i, f := range v.fields {
				if f.sort == "" {
					continue
				}
				usesNode = true
				if p.collecting {
					next := fmt.Sprintf("child%d", i)
					if f.optional {
						fmt.Fprintf(&cases, "%s:=%s(node.%s,%s%s)\n", next, optionalWalker(f.sort), f.name, state, args)
					} else if f.list {
						step := "validate" + v.name + f.name + "Step"
						fmt.Fprintf(&helpers, "func %s(value ast.%s, state %s) %s { return %s }\n",
							step, f.sort, listType, listType, listNext("validate"+f.sort+"(value, state"+listResult+stateArgs+")"))
						fmt.Fprintf(&cases, "%s:=lean.FoldList(node.%s,%s,%s)%s\n", next, f.name, listStart(state), step, listResult)
					} else {
						fmt.Fprintf(&cases, "%s:=validate%s(node.%s,%s%s)\n", next, f.sort, f.name, state, args)
					}
					state = next
					continue
				}
				if f.optional {
					fmt.Fprintf(&cases, "child%d:=%s(node.%s%s)\n", i, optionalWalker(f.sort), f.name, args)
				} else if f.list {
					step := "validate" + v.name + f.name + "Step"
					fmt.Fprintf(&helpers, "func %[1]s(value ast.%[2]s, %[3]s %[4]s) lean.FoldControl[%[4]s] {\n failure:=validate%[2]s(value%[5]s)\n return lean.FoldControl[%[4]s]{State:%[6]s,Stop:failure.IsSome()}\n}\n", step, f.sort, stateName, listType, stateArgs, listNext("failure"))
					fmt.Fprintf(&cases, "child%d:=lean.FoldListUntil(node.%s,%s,%s).State%s\n", i, f.name, listStart("lean.None[gosetta.Diagnostics]()"), step, listResult)
				} else {
					fmt.Fprintf(&cases, "child%d:=validate%s(node.%s%s)\n", i, f.sort, f.name, args)
				}
				fmt.Fprintf(&cases, "if child%d.IsSome() {return child%d}\n", i, i)
			}
			for i, check := range checks[v.name] {
				usesNode = true
				if p.collecting {
					next := fmt.Sprintf("check%d", i)
					fmt.Fprintf(&cases, "%s:=collectFailure(%s,%s.Error())\n", next, state, check.render("node"))
					state = next
					continue
				}
				fmt.Fprintf(&cases, "check%d:=%s\nif !check%d.IsOk() {return check%d.Error()}\n", i, check.render("node"), i, i)
			}
			if p.collecting {
				fmt.Fprintf(&cases, "return %s\n", state)
			} else {
				fmt.Fprintf(&cases, "return lean.None[%s]()\n", failure)
			}
		}
		out.WriteString("\n")
		stateParam := ""
		if p.collecting {
			stateParam = ", state " + stateType
		}
		fmt.Fprintf(&out, "func validate%s(input ast.%s%s%s) %s {\n", s.name, s.name, stateParam, params, stateType)
		if s.enum {
			out.WriteString("switch ")
			if usesNode {
				out.WriteString("node:=")
			}
			fmt.Fprintf(&out, "input.Case().(type) {\n%s}\n", cases.String())
			unknown := fmt.Sprintf("lean.Some(failureDiagnostics(%q, %q, %q))", ctx.Package, "unknown_variant", "unknown AST variant")
			if p.collecting {
				unknown = "collectFailure(state, " + unknown + ")"
			}
			fmt.Fprintf(&out, "return %s\n", unknown)
		} else {
			if usesNode {
				out.WriteString("node:=input\n")
			}
			out.WriteString(cases.String())
		}
		out.WriteString("}\n")
	}
	for _, name := range optionalSorts(r.sorts) {
		stateParam, state, absent := "", "", "lean.None["+failure+"]()"
		if p.collecting {
			stateParam, state, absent = ", state "+stateType, ", state", "state"
		}
		fmt.Fprintf(&helpers, "func %s(input lean.Option[ast.%s]%s) %s {\nif input.IsSome() { return validate%s(input.UnwrapOr(%s)%s) }\nreturn %s\n}\n",
			optionalWalker(name), name, stateParam+params, stateType, name, r.inputZero(name), state+args, absent)
	}
	out.WriteString(helpers.String())
	if p.collecting {
		fmt.Fprintf(&out, `func collectFailure(state, failed %[1]s) %[1]s {
	if !failed.IsSome() { return state }
	return lean.Some(lean.FoldList(failed.UnwrapOr(%[2]s{}), state.UnwrapOr(%[2]s{}), prependDiagnostic))
}
`, stateType, failure)
	}
	fmt.Fprintln(&out, "\n//golean:export")
	if p.collecting {
		fmt.Fprintf(&out, `func Run(program ast.%[1]s%[3]s) lean.Result[ast.%[1]s,%[2]s] {
	failed:=validate%[1]s(program, lean.None[%[2]s]()%[4]s)
	if failed.IsSome() {
		return lean.Err[ast.%[1]s](lean.FoldList(failed.UnwrapOr(%[2]s{}), %[2]s{}, prependDiagnostic))
	}
	return lean.Ok[ast.%[1]s,%[2]s](program)
}
`, r.root, failure, params, args)
	} else {
		fmt.Fprintf(&out, "func Run(program ast.%s%s) lean.Result[ast.%s,%s] {\nfailed:=validate%s(program%s)\nif failed.IsSome() {return lean.Err[ast.%s](failed.UnwrapOr(failureDiagnostics(%q, %q, %q)))}\nreturn lean.Ok[ast.%s,%s](program)\n}\n", r.root, params, r.root, failure, r.root, args, r.root, ctx.Package, "missing_failure", "missing failure", r.root, failure)
	}
	body := measureRecursion(out.String())
	return r.file(body), nil
}
