//go:build gosetta

package gosetta

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// treeProjection removes attributes added between two versions of one schema.
type treeProjection struct {
	from, to pipelineTree
}

func (p treeProjection) renderGo(out *strings.Builder, r *attrRender) {
	from, to := r.qualifier(p.from.pkg), r.qualifier(p.to.pkg)
	listSorts := make(map[string]bool)
	for _, sort := range p.to.sorts {
		fmt.Fprintf(out, "func projectTree%s(input %s%s) %s%s {\n", sort.name, from, sort.name, to, sort.name)
		if sort.enum {
			selector := "input.Case().(type)"
			if slices.ContainsFunc(sort.variants, func(variant attrVariant) bool { return len(variant.fields) > 0 }) {
				selector = "node := " + selector
			}
			fmt.Fprintf(out, "switch %s {\n", selector)
		} else if len(sort.variants[0].fields) > 0 {
			fmt.Fprintln(out, "node := input")
		}
		for _, variant := range sort.variants {
			if sort.enum {
				fmt.Fprintf(out, "case %s%s:\n", from, variant.name)
			}
			var fields []string
			for _, field := range variant.fields {
				value := "node." + field.name
				switch {
				case field.list:
					listSorts[field.sort] = true
					value = "projectList" + field.sort + "(" + value + ")"
				case field.optional:
					value = "projectOptional" + field.sort + "(" + value + ")"
				case field.sort != "":
					value = "projectTree" + field.sort + "(" + value + ")"
				}
				fields = append(fields, field.name+": "+value)
			}
			value := to + variant.name + "{" + strings.Join(fields, ", ") + "}"
			if sort.enum {
				value = to + "New" + sort.name + variant.name + "(" + value + ")"
			}
			fmt.Fprintln(out, "return "+value)
		}
		if sort.enum {
			fmt.Fprintf(out, "}\nreturn %s%s{}\n", to, sort.name)
		}
		fmt.Fprintln(out, "}")
	}
	for _, name := range slices.Sorted(maps.Keys(listSorts)) {
		input, output := from+name, to+name
		list := "lean.List[" + output + "]"
		fmt.Fprintf(out, "func projectList%s(input lean.List[%s]) %s {\n", name, input, list)
		fmt.Fprintf(out, "reversed := lean.FoldList(input, %s{}, func(child %s, acc %s) %s {\n", list, input, list, list)
		fmt.Fprintf(out, "return lean.Cons(projectTree%s(child), acc)\n})\n", name)
		fmt.Fprintf(out, "return lean.FoldList(reversed, %s{}, func(child %s, acc %s) %s {\n", list, output, list, list)
		fmt.Fprintln(out, "return lean.Cons(child, acc)\n})\n}")
	}
	for _, name := range optionalSorts(p.to.sorts) {
		fmt.Fprintf(out, "func projectOptional%s(input lean.Option[%s]) lean.Option[%s] {\n", name, from+name, to+name)
		fmt.Fprintf(out, "if !input.IsSome() { return lean.None[%s]() }\nreturn lean.Some(projectTree%s(input.UnwrapOr(%s{})))\n}\n", to+name, name, from+name)
	}
}

func (p treeProjection) renderLean(out *strings.Builder) {
	fmt.Fprintln(out, "mutual")
	listSorts := make(map[string]bool)
	for i, sort := range p.to.sorts {
		fmt.Fprintf(out, "private def projectTree%s : %s → %s\n", sort.name,
			leanGoName(p.from.pkg, sort.name), leanGoName(p.to.pkg, sort.name))
		for j, variant := range sort.variants {
			var pattern, fields []string
			// Attribute generation appends fields without reordering earlier ones.
			for k := range p.from.sorts[i].variants[j].fields {
				name := "_"
				if k < len(variant.fields) {
					name = fmt.Sprintf("field%d", k)
					field := variant.fields[k]
					value := name
					switch {
					case field.list:
						listSorts[field.sort] = true
						value = "(projectList" + field.sort + " " + value + ")"
					case field.optional:
						value = "(" + leanOptionalWalker("projectTree", field.sort) + " " + value + ")"
					case field.sort != "":
						value = "(projectTree" + field.sort + " " + value + ")"
					}
					fields = append(fields, value)
				}
				pattern = append(pattern, name)
			}
			match, result := "(.mk"+leanArgs(pattern)+")", "(.mk"+leanArgs(fields)+")"
			if sort.enum {
				constructor := "." + leanIdent(variant.name) + " "
				match, result = constructor+match, constructor+result
			}
			fmt.Fprintf(out, "  | %s => %s\n", match, result)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(listSorts)) {
		fmt.Fprintf(out, "private def projectList%s : List %s → List %s\n", name,
			leanGoName(p.from.pkg, name), leanGoName(p.to.pkg, name))
		fmt.Fprintf(out, "  | [] => []\n  | head :: tail => projectTree%s head :: projectList%s tail\n", name, name)
	}
	for _, name := range optionalSorts(p.to.sorts) {
		fmt.Fprintf(out, "private def %s : Option %s → Option %s\n  | none => none\n  | some value => some (projectTree%s value)\n",
			leanOptionalWalker("projectTree", name), leanGoName(p.from.pkg, name), leanGoName(p.to.pkg, name), name)
	}
	fmt.Fprintln(out, "end")
}
