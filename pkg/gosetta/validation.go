package gosetta

import (
	"fmt"
	"reflect"
	"strings"
)

func (p *ValidationSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	nodes := []reflect.Type{}
	for _, check := range p.checks {
		nodes = append(nodes, check.node)
	}
	r, err := prepareAttr(ctx, p.upstream, nodes)
	if err != nil {
		return nil, err
	}
	failure := r.qualifier(r.syntax) + "CompileError"
	checks := map[string][]string{}
	for _, check := range p.checks {
		name, fn, err := r.helper(check.helper)
		if err != nil {
			return nil, err
		}
		if fn.IsVariadic() || fn.NumIn() != 1 || fn.In(0) != check.node || fn.NumOut() != 1 || !r.result(fn.Out(0), nil) {
			return nil, fmt.Errorf("validation helper %s requires %s and a result with %s", name, check.node, failure)
		}
		checks[check.node.Name()] = append(checks[check.node.Name()], name)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", ctx.Package)
	for _, s := range r.sorts {
		recursive := false
		usesNode := false
		var cases strings.Builder
		for _, v := range s.variants {
			fmt.Fprintf(&cases, "case ast.%s:\n", v.name)
			for i, f := range v.fields {
				if f.sort == "" {
					continue
				}
				recursive = recursive || f.sort == s.name
				usesNode = true
				fmt.Fprintf(&cases, "child%d:=validate%s(node.%s)\nif child%d.IsSome() {return child%d}\n", i, f.sort, f.name, i, i)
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
		fmt.Fprintf(&out, "func validate%s(input ast.%s) lean.Option[%s] {switch ", s.name, s.name, failure)
		if usesNode {
			out.WriteString("node:=")
		}
		fmt.Fprintf(&out, "input.Case().(type) {\n%s}\nreturn lean.Some(%s{Stage:%q,Message:%q})\n}\n", cases.String(), failure, ctx.Package, "unknown AST variant")
	}
	fmt.Fprintf(&out, "\n//golean:export\nfunc Run(program ast.%s) lean.Result[ast.%s,%s] {\nfailed:=validate%s(program)\nif failed.IsSome() {return lean.Err[ast.%s](failed.UnwrapOr(%s{Stage:%q,Message:%q}))}\nreturn lean.Ok[ast.%s,%s](program)\n}\n", r.root, r.root, failure, r.root, r.root, failure, ctx.Package, "missing failure", r.root, failure)
	return r.file(out.String()), nil
}
