//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"strings"
)

func (p *ValidationSpec) render(ctx stageContext) ([]SourceFile, error) {
	return p.generate(ctx, nil)
}

func (p *ValidationSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	nodes := []reflect.Type{}
	for _, check := range p.checks {
		nodes = append(nodes, check.node)
	}
	r, err := prepareTreePass(ctx, p.upstream, nodes)
	if err != nil {
		return nil, err
	}
	r.imports[diagnosticsImport] = "gosetta"
	failure := r.qualifier(diagnosticsImport) + "Diagnostics"
	checks := map[string][]string{}
	leanChecks := map[string][]string{}
	for _, check := range p.checks {
		name, fn, err := r.helper(check.helper)
		if err != nil {
			return nil, err
		}
		if model != nil && !p.abstract {
			qualified, err := model.helper(check.helper)
			if err != nil {
				return nil, err
			}
			leanChecks[check.node.Name()] = append(leanChecks[check.node.Name()], qualified)
		}
		if fn.IsVariadic() || fn.NumIn() != 1 || fn.In(0) != check.node || fn.NumOut() != 1 || !resultFrom(fn.Out(0), nil, ctx.Compiler.Diagnostics) {
			return nil, fmt.Errorf("validation helper %s requires %s and a result with %s", name, check.node, failure)
		}
		checks[check.node.Name()] = append(checks[check.node.Name()], name)
	}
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
						fmt.Fprintf(&cases, "%s:=%s(node.%s,%s)\n", next, optionalWalker(f.sort), f.name, state)
					} else if f.list {
						step := "validate" + v.name + f.name + "Step"
						fmt.Fprintf(&helpers, "func %s(value ast.%s, state %s) %s { return validate%s(value, state) }\n",
							step, f.sort, stateType, stateType, f.sort)
						fmt.Fprintf(&cases, "%s:=lean.FoldList(node.%s,%s,%s)\n", next, f.name, state, step)
					} else {
						fmt.Fprintf(&cases, "%s:=validate%s(node.%s,%s)\n", next, f.sort, f.name, state)
					}
					state = next
					continue
				}
				if f.optional {
					fmt.Fprintf(&cases, "child%d:=%s(node.%s)\n", i, optionalWalker(f.sort), f.name)
				} else if f.list {
					step := "validate" + v.name + f.name + "Step"
					fmt.Fprintf(&helpers, "func %s(value ast.%s, _ lean.Option[gosetta.Diagnostics]) lean.FoldControl[lean.Option[gosetta.Diagnostics]] {\n failure:=validate%s(value)\n return lean.FoldControl[lean.Option[gosetta.Diagnostics]]{State:failure,Stop:failure.IsSome()}\n}\n", step, f.sort, f.sort)
					fmt.Fprintf(&cases, "child%d:=lean.FoldListUntil(node.%s,lean.None[gosetta.Diagnostics](),%s).State\n", i, f.name, step)
				} else {
					fmt.Fprintf(&cases, "child%d:=validate%s(node.%s)\n", i, f.sort, f.name)
				}
				fmt.Fprintf(&cases, "if child%d.IsSome() {return child%d}\n", i, i)
			}
			for i, fn := range checks[v.name] {
				usesNode = true
				if p.collecting {
					next := fmt.Sprintf("check%d", i)
					fmt.Fprintf(&cases, "%s:=collectFailure(%s,%s(node).Error())\n", next, state, fn)
					state = next
					continue
				}
				fmt.Fprintf(&cases, "check%d:=%s(node)\nif !check%d.IsOk() {return check%d.Error()}\n", i, fn, i, i)
			}
			if p.collecting {
				fmt.Fprintf(&cases, "return %s\n", state)
			} else {
				fmt.Fprintf(&cases, "return lean.None[%s]()\n", failure)
			}
		}
		out.WriteString("\n")
		params := ""
		if p.collecting {
			params = ", state " + stateType
		}
		fmt.Fprintf(&out, "func validate%s(input ast.%s%s) %s {\n", s.name, s.name, params, stateType)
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
		params, args, absent := "", "", "lean.None["+failure+"]()"
		if p.collecting {
			params, args, absent = ", state "+stateType, ", state", "state"
		}
		fmt.Fprintf(&helpers, "func %s(input lean.Option[ast.%s]%s) %s {\nif input.IsSome() { return validate%s(input.UnwrapOr(%s)%s) }\nreturn %s\n}\n",
			optionalWalker(name), name, params, stateType, name, r.inputZero(name), args, absent)
	}
	out.WriteString(helpers.String())
	if p.collecting {
		fmt.Fprintf(&out, `func collectFailure(state, failed %[1]s) %[1]s {
	if !failed.IsSome() { return state }
	return lean.Some(lean.FoldList(failed.UnwrapOr(%[2]s{}), state.UnwrapOr(%[2]s{}), prependDiagnostic))
}
`, stateType, failure)
	}
	if p.abstract && model != nil {
		fmt.Fprintf(&out, "\n%s\n", model.abstractAssume("Run", nil))
	} else if model != nil {
		fmt.Fprintln(&out, model.assume("program"))
	} else {
		fmt.Fprintln(&out, "\n//golean:export")
	}
	if p.collecting {
		fmt.Fprintf(&out, `func Run(program ast.%[1]s) lean.Result[ast.%[1]s,%[2]s] {
	failed:=validate%[1]s(program, lean.None[%[2]s]())
	if failed.IsSome() {
		return lean.Err[ast.%[1]s](lean.FoldList(failed.UnwrapOr(%[2]s{}), %[2]s{}, prependDiagnostic))
	}
	return lean.Ok[ast.%[1]s,%[2]s](program)
}
`, r.root, failure)
	} else {
		fmt.Fprintf(&out, "func Run(program ast.%s) lean.Result[ast.%s,%s] {\nfailed:=validate%s(program)\nif failed.IsSome() {return lean.Err[ast.%s](failed.UnwrapOr(failureDiagnostics(%q, %q, %q)))}\nreturn lean.Ok[ast.%s,%s](program)\n}\n", r.root, r.root, failure, r.root, r.root, ctx.Package, "missing_failure", "missing failure", r.root, failure)
	}
	body := measureRecursion(out.String())
	files := r.file(body)
	if p.abstract && model != nil {
		tree := leanGoName(r.ast, r.root)
		files = append(files, model.abstractPass(passContract{
			input: tree, output: tree, inputModule: model.dependencyModule(r.ast), preservesInput: true,
		}))
	} else if model != nil {
		leanFile, err := model.validation(r, leanChecks, p.collecting)
		if err != nil {
			return nil, err
		}
		files = append(files, leanFile)
	}
	return files, nil
}

// Generate writes the artifacts owned by this spec.
func (p *ValidationSpec) Generate() error { return generateOwned(p) }
