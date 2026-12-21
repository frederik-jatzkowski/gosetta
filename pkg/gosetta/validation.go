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
	r, err := prepareTreePass(ctx, p.upstream, nodes, model != nil)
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
		if model != nil {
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
	for _, s := range r.sorts {
		recursive := false
		usesNode := false
		var cases strings.Builder
		for _, v := range s.variants {
			if s.enum {
				fmt.Fprintf(&cases, "case ast.%s:\n", v.name)
			}
			for i, f := range v.fields {
				if f.sort == "" {
					continue
				}
				recursive = recursive || f.sort == s.name
				usesNode = true
				if f.list {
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
				fmt.Fprintf(&cases, "check%d:=%s(node)\nif !check%d.IsOk() {return check%d.Error()}\n", i, fn, i, i)
			}
			fmt.Fprintf(&cases, "return lean.None[%s]()\n", failure)
		}
		if recursive {
			out.WriteString("\n//golean:termination:by sizeOf input\n")
		}
		fmt.Fprintf(&out, "func validate%s(input ast.%s) lean.Option[%s] {\n", s.name, s.name, failure)
		if s.enum {
			out.WriteString("switch ")
			if usesNode {
				out.WriteString("node:=")
			}
			fmt.Fprintf(&out, "input.Case().(type) {\n%s}\nreturn lean.Some(failureDiagnostics(%q, %q, %q))\n", cases.String(), ctx.Package, "unknown_variant", "unknown AST variant")
		} else {
			if usesNode {
				out.WriteString("node:=input\n")
			}
			out.WriteString(cases.String())
		}
		out.WriteString("}\n")
	}
	out.WriteString(helpers.String())
	if model != nil {
		fmt.Fprintln(&out, model.assume("program"))
	} else {
		fmt.Fprintln(&out, "\n//golean:export")
	}
	fmt.Fprintf(&out, "func Run(program ast.%s) lean.Result[ast.%s,%s] {\nfailed:=validate%s(program)\nif failed.IsSome() {return lean.Err[ast.%s](failed.UnwrapOr(failureDiagnostics(%q, %q, %q)))}\nreturn lean.Ok[ast.%s,%s](program)\n}\n", r.root, r.root, failure, r.root, r.root, ctx.Package, "missing_failure", "missing failure", r.root, failure)
	body := out.String()
	files := r.file(body)
	if model != nil {
		leanFile, err := model.validation(r, leanChecks)
		if err != nil {
			return nil, err
		}
		files = append(files, leanFile)
	}
	return files, nil
}

// Generate writes the artifacts owned by this spec.
func (p *ValidationSpec) Generate() error { return generateOwned(p) }
