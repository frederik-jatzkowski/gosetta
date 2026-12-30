//go:build gosetta

package gosetta

import "strings"

// optionalWalker names the generated function that visits an optional child.
func optionalWalker(sort string) string { return "optional" + sort }

// leanOptionalWalker names its counterpart in a Lean model.
func leanOptionalWalker(prefix, sort string) string {
	return leanIdent(prefix + ":optional:" + sort)
}

// childSorts returns the sorts of the selected fields in order of appearance.
func childSorts(sorts []attrSort, selected func(attrField) bool) []string {
	var names []string
	seen := map[string]bool{}
	for _, sort := range sorts {
		for _, variant := range sort.variants {
			for _, field := range variant.fields {
				if selected(field) && !seen[field.sort] {
					seen[field.sort] = true
					names = append(names, field.sort)
				}
			}
		}
	}
	return names
}

func listSorts(sorts []attrSort) []string {
	return childSorts(sorts, func(field attrField) bool { return field.list })
}

func optionalSorts(sorts []attrSort) []string {
	return childSorts(sorts, func(field attrField) bool { return field.optional })
}

// inputZero renders a finite value of an input sort. Unwrapping an option needs
// one, although a present value never uses it.
func (r *attrRender) inputZero(name string) string {
	typ := "ast." + name
	for _, sort := range r.sorts {
		if sort.name != name || sort.enum {
			continue
		}
		var fields []string
		for _, field := range sort.variants[0].fields {
			var value string
			switch {
			case field.list:
				value = "lean.List[ast." + field.sort + "]{}"
			case field.optional:
				value = "lean.None[ast." + field.sort + "]()"
			case field.sort != "":
				value = r.inputZero(field.sort)
			default:
				value = r.zero(field.value)
			}
			fields = append(fields, field.name+":"+value)
		}
		return typ + "{" + strings.Join(fields, ",") + "}"
	}
	return typ + "{}"
}
