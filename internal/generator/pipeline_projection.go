package generator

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

func (p treeProjection) render(out *strings.Builder, r *attrRender) {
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
		fmt.Fprintf(out, `
func projectItem%[1]s(child %[2]s, items lean.List[%[3]s]) lean.List[%[3]s] { return lean.Cons(projectTree%[1]s(child), items) }
func projectPrepend%[1]s(child %[3]s, items lean.List[%[3]s]) lean.List[%[3]s] { return lean.Cons(child, items) }
func projectList%[1]s(input lean.List[%[2]s]) lean.List[%[3]s] {
	reversed := lean.FoldList(input, lean.List[%[3]s]{}, projectItem%[1]s)
	return lean.FoldList(reversed, lean.List[%[3]s]{}, projectPrepend%[1]s)
}
`, name, from+name, to+name)
	}
	for _, name := range optionalSorts(p.to.sorts) {
		fmt.Fprintf(out, `
func projectOptional%[1]s(input lean.Option[%[2]s]) lean.Option[%[3]s] {
	if input.IsSome() { return lean.Some(projectTree%[1]s(input.Get())) }
	return lean.None[%[3]s]()
}
`, name, from+name, to+name)
	}
}
