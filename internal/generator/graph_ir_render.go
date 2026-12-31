package generator

import (
	"fmt"
	"strings"
)

func (s *GraphIRSpec) renderGraphGo(ctx stageContext) SourceFile {
	r := attrRender{ctx: ctx, imports: map[string]string{
		leanImport: "lean", diagnosticsImport: "gosetta", ctx.ImportPath + "/model": "model",
	}}
	var out, checks, result strings.Builder
	fmt.Fprintf(&out, "package %s\n\ntype Graph = model.Graph\ntype GraphInput = model.GraphInput\n", ctx.Package)
	keys, vertices := map[graphVertex]string{}, map[graphVertex]string{}
	for i, vertex := range s.vertices {
		v := vertex.def
		fmt.Fprintf(&out, "type %s = model.%s\ntype %sIndex = model.%sIndex\n", v.name, v.name, v.name, v.name)
		collection := graphCollection(v.name)
		keySet := fmt.Sprintf("keys%d", i)
		vertices[vertex] = fmt.Sprintf("vertices%d", i)
		keys[vertex] = keySet
		fmt.Fprintf(&checks, "%[1]s := items(input.%[2]s)\n%[3]s := make(map[%[4]s]%[5]sIndex, len(%[1]s))\n", vertices[vertex], collection, keySet, r.typeName(v.key.typ), v.name)
		fmt.Fprintf(&checks, "for i, vertex := range %s {\nkey := vertex.%s\n", vertices[vertex], v.key.name)
		fmt.Fprintf(&checks, "if _, exists := %s[key]; exists { return invalidGraph(%q, key) }\n", keySet, "duplicate "+v.name+" key %v")
		fmt.Fprintf(&checks, "%s[key] = %sIndex(i)\n}\n", keySet, v.name)
		fmt.Fprintf(&result, "%sData: lean.ArrayFromSlice(%s),\n", collection, vertices[vertex])
	}
	for i, edge := range s.edges {
		item := edge.name + "Edge"
		fmt.Fprintf(&out, "type %s = model.%s\n", item, item)
		rows := fmt.Sprintf("rows%d", i)
		dest := edge.to.def.name + "Index"
		fmt.Fprintf(&checks, "%s := make([][]%s, len(%s))\n", rows, dest, vertices[edge.from])
		fmt.Fprintf(&checks, "for _, edge := range items(input.%s) {\n", edge.name)
		fmt.Fprintf(&checks, "from, found := %s[edge.From]\nif !found { return invalidGraph(%q, edge.From) }\n",
			keys[edge.from], edge.name+" source key %v is undeclared")
		fmt.Fprintf(&checks, "to, found := %s[edge.To]\nif !found { return invalidGraph(%q, edge.To) }\n",
			keys[edge.to], edge.name+" target key %v is undeclared")
		fmt.Fprintf(&checks, "%s[from] = append(%s[from], to)\n}\n", rows, rows)
		fmt.Fprintf(&result, "%sData: neighborArrays(%s),\n", edge.name, rows)
	}
	for i, root := range s.roots {
		list := fmt.Sprintf("roots%d", i)
		fmt.Fprintf(&checks, "var %s []%sIndex\n", list, root.vertex.def.name)
		fmt.Fprintf(&checks, "for _, key := range items(input.%s) {\nindex, found := %s[key]\n", root.name, keys[root.vertex])
		fmt.Fprintf(&checks, "if !found { return invalidGraph(%q, key) }\n%s = append(%s, index)\n}\n",
			root.name+" root key %v is undeclared", list, list)
		fmt.Fprintf(&result, "%sData: lean.ArrayFromSlice(%s),\n", root.name, list)
	}
	fmt.Fprintf(&out, "\n// NewGraph resolves keyed links and builds the adjacency arrays.\n//\n//golean:opaque\n%sfunc NewGraph(input GraphInput) lean.Result[Graph, gosetta.Diagnostics] {\n%sreturn lean.Ok[Graph, gosetta.Diagnostics](Graph{\n%s})\n}\n", s.graphLaw(), checks.String(), result.String())
	if len(s.vertices) > 0 {
		r.imports["fmt"] = "fmt"
		fmt.Fprintln(&out, `
func invalidGraph(message string, key any) lean.Result[Graph, gosetta.Diagnostics] {
	return lean.Err[Graph](lean.Cons(gosetta.NewDiagnostic("graph", "graph.invalid_link", fmt.Sprintf(message,key), lean.None[gosetta.SourceSpan]()),gosetta.Diagnostics{}))
}

func items[T any](list lean.List[T]) []T {
	return lean.FoldList(list, nil, func(item T, items []T) []T { return append(items, item) })
}`)
	}
	if len(s.edges) > 0 {
		fmt.Fprintln(&out, `
func neighborArrays[I any](rows [][]I) lean.Array[lean.Array[I]] {
	neighbors := make([]lean.Array[I], len(rows))
	for i, row := range rows {
		neighbors[i] = lean.ArrayFromSlice(row)
	}
	return lean.ArrayFromSlice(neighbors)
}`)
	}
	file := r.file(out.String())[0]
	file.Filename = "graph_gen.go"
	return file
}

// graphLaw returns the directives with the assumed law of NewGraph. It relates
// the graph to its input by the keys of the vertices.
func (s *GraphIRSpec) graphLaw() string {
	field := func(value, name string) string { return value + "." + leanIdent("field:"+name) }
	vertices := func(v *graphVertexDef) string { return field("input", graphCollection(v.name)) }
	var laws []string
	for _, vertex := range s.vertices {
		v := vertex.def
		laws = append(laws,
			fmt.Sprintf("%s = %s.toArray", field("graph", graphCollection(v.name)+"Data"), vertices(v)),
			fmt.Sprintf("(%s.map (%s)).Nodup", vertices(v), field("·", v.key.name)))
	}
	for _, edge := range s.edges {
		from, to := edge.from.def, edge.to.def
		rows := field("graph", edge.name+"Data")
		laws = append(laws,
			fmt.Sprintf("%s.size = %s.length", rows, vertices(from)),
			fmt.Sprintf("(∀ row ∈ %s, ∀ index ∈ row, index.toNat < %s.length)", rows, vertices(to)),
			fmt.Sprintf("(∀ source target, (∃ edge ∈ %s, %s = source ∧ %s = target) ↔ ∃ (i : Nat), ∃ row, %s[i]? = some row ∧ ∃ index ∈ row, (%s[i]?).map (%s) = some source ∧ (%s[index.toNat]?).map (%s) = some target)",
				field("input", edge.name), field("edge", "From"), field("edge", "To"), rows,
				vertices(from), field("·", from.key.name), vertices(to), field("·", to.key.name)))
	}
	for _, root := range s.roots {
		v := root.vertex.def
		laws = append(laws, fmt.Sprintf("%s.toList.map (fun index => (%s[index.toNat]?).map (%s)) = %s.map some",
			field("graph", root.name+"Data"), vertices(v), field("·", v.key.name), field("input", root.name)))
	}
	if len(laws) == 0 {
		return ""
	}
	return "//golean:assume resolvesKeys : ∀ input graph, NewGraph input = .ok graph →\n//golean:assume+   " +
		strings.Join(laws, " ∧\n//golean:assume+   ") + "\n"
}
