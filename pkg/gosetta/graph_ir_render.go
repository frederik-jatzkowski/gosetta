package gosetta

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
)

func (s *GraphIRSpec) renderGraphGo(ctx StageContext) SourceFile {
	r := attrRender{ctx: ctx, imports: map[string]string{"fmt": "fmt", "slices": "slices"}}
	var out, fields, copyFields, accessors, checks strings.Builder
	fmt.Fprintf(&out, "package %s\n", ctx.Package)
	addCollection := func(name, item string) {
		clone := r.qualifier("slices") + "Clone"
		fmt.Fprintf(&fields, "%s []%s\n", name, item)
		fmt.Fprintf(&copyFields, "%s: %s(input.%s),\n", name, clone, name)
		fmt.Fprintf(&accessors, "func (g Graph) %s() []%s { return %s(g.data.%s) }\n", name, item, clone, name)
	}

	keys := map[graphVertex]string{}
	for i, vertex := range s.vertices {
		v := vertex.def
		fmt.Fprintf(&out, "\ntype %s struct {\n", v.name)
		for _, field := range v.allFields() {
			fmt.Fprintf(&out, "%s %s\n", field.name, r.typeName(field.typ))
		}
		fmt.Fprintln(&out, "}")
		for _, field := range v.allFields() {
			fmt.Fprintf(&out, "func (v %s) Use%s() %s { return v.%s }\n", v.name, field.name, r.typeName(field.typ), field.name)
		}
		collection := graphCollection(v.name)
		addCollection(collection, v.name)
		keys[vertex] = fmt.Sprintf("keys%d", i)
		keySet := keys[vertex]
		fmt.Fprintf(&checks, "%s := make(map[%s]struct{}, len(input.%s))\n", keySet, r.typeName(v.key.typ), collection)
		fmt.Fprintf(&checks, "for _, vertex := range input.%s {\nkey := vertex.%s\n", collection, v.key.name)
		fmt.Fprintf(&checks, "if _, exists := %s[key]; exists { return Graph{}, %sErrorf(%q, key) }\n",
			keySet, r.qualifier("fmt"), "duplicate "+v.name+" key %v")
		fmt.Fprintf(&checks, "%s[key] = struct{}{}\n}\n", keySet)
	}
	for _, edge := range s.edges {
		item := edge.name + "Edge"
		fmt.Fprintf(&out, "\ntype %s struct {\nFrom %s\nTo %s\n}\n", item,
			r.typeName(edge.from.def.key.typ), r.typeName(edge.to.def.key.typ))
		addCollection(edge.name, item)
		fmt.Fprintf(&checks, "for _, edge := range input.%s {\n", edge.name)
		fmt.Fprintf(&checks, "if _, exists := %s[edge.From]; !exists { return Graph{}, %sErrorf(%q, edge.From) }\n",
			keys[edge.from], r.qualifier("fmt"), edge.name+" source key %v is undeclared")
		fmt.Fprintf(&checks, "if _, exists := %s[edge.To]; !exists { return Graph{}, %sErrorf(%q, edge.To) }\n}\n",
			keys[edge.to], r.qualifier("fmt"), edge.name+" target key %v is undeclared")
	}
	for _, root := range s.roots {
		addCollection(root.name, r.typeName(root.vertex.def.key.typ))
		fmt.Fprintf(&checks, "for _, key := range input.%s {\n", root.name)
		fmt.Fprintf(&checks, "if _, exists := %s[key]; !exists { return Graph{}, %sErrorf(%q, key) }\n}\n",
			keys[root.vertex], r.qualifier("fmt"), root.name+" root key %v is undeclared")
	}

	fmt.Fprintf(&out, "\n// GraphInput contains keyed vertices, edges, and root sets.\ntype GraphInput struct {\n%s}\n", fields.String())
	fmt.Fprintln(&out, "\n// Graph is a validated graph. Its zero value is empty.\ntype Graph struct { data GraphInput }")
	fmt.Fprintf(&out, "\n// NewGraph validates and copies the input.\nfunc NewGraph(input GraphInput) (Graph, error) {\n%sreturn Graph{data: GraphInput{\n%s}}, nil\n}\n",
		checks.String(), copyFields.String())
	out.WriteString(accessors.String())
	file := r.file(out.String())[0]
	file.Filename = "graph_gen.go"
	return file
}

func (s *GraphIRSpec) renderGraphLean(model *leanPassModel) (SourceFile, error) {
	r := attrRender{ctx: model.ctx, imports: map[string]string{}, model: model}
	imports := map[string]bool{}
	fieldType := func(typ reflect.Type) (string, error) {
		if path := typ.PkgPath(); path != "" {
			module := model.dependencyModule(path)
			if module == "" {
				return "", fmt.Errorf("no Lean module location for graph field type %s; register its package as a direct stage dependency", typ)
			}
			imports[module] = true
			return leanGoName(path, typ.Name()), nil
		}
		if typ.Kind() == reflect.String {
			return "(_root_.List _root_.UInt8)", nil
		}
		return "_root_." + r.leanType(typ.String()), nil
	}
	field := func(name string) string { return leanIdent("field:" + name) }

	var body, graphFields, relations strings.Builder
	var conditions []string
	keyTypes := map[graphVertex]string{}
	for _, vertex := range s.vertices {
		v := vertex.def
		fmt.Fprintf(&body, "\nstructure %s where\n", leanIdent(v.name))
		for i, member := range v.allFields() {
			typ, err := fieldType(member.typ)
			if err != nil {
				return SourceFile{}, fmt.Errorf("%s.%s: %w", v.name, member.name, err)
			}
			fmt.Fprintf(&body, "  %s : %s\n", field(member.name), typ)
			if i == 0 {
				keyTypes[vertex] = typ
			}
		}
		collection := field(graphCollection(v.name))
		fmt.Fprintf(&graphFields, "  %s : _root_.List %s\n", collection, leanIdent(v.name))
		fmt.Fprintf(&relations, "\ndef %s (g : Graph) (key : %s) : Prop :=\n  ∃ vertex ∈ g.%s, vertex.%s = key\n",
			leanIdent("Has"+graphCollection(v.name)), keyTypes[vertex], collection, field(v.key.name))
		conditions = append(conditions, fmt.Sprintf("(g.%s.map (fun vertex => vertex.%s)).Nodup", collection, field(v.key.name)))
	}
	for _, edge := range s.edges {
		fmt.Fprintf(&graphFields, "  %s : _root_.List (%s × %s)\n", field(edge.name), keyTypes[edge.from], keyTypes[edge.to])
		name := leanIdent("Has" + edge.name)
		fmt.Fprintf(&relations, "\ndef %s (g : Graph) (source : %s) (target : %s) : Prop :=\n  (source, target) ∈ g.%s\n",
			name, keyTypes[edge.from], keyTypes[edge.to], field(edge.name))
		conditions = append(conditions, fmt.Sprintf("(∀ source target, %s g source target → %s g source ∧ %s g target)", name,
			leanIdent("Has"+graphCollection(edge.from.def.name)), leanIdent("Has"+graphCollection(edge.to.def.name))))
	}
	for _, root := range s.roots {
		fmt.Fprintf(&graphFields, "  %s : _root_.List %s\n", field(root.name), keyTypes[root.vertex])
		name := leanIdent("Has" + root.name)
		fmt.Fprintf(&relations, "\ndef %s (g : Graph) (key : %s) : Prop :=\n  key ∈ g.%s\n", name, keyTypes[root.vertex], field(root.name))
		conditions = append(conditions, fmt.Sprintf("(∀ key, %s g key → %s g key)", name, leanIdent("Has"+graphCollection(root.vertex.def.name))))
	}

	var out strings.Builder
	fmt.Fprintln(&out, "-- Code generated by gosetta. DO NOT EDIT.\nimport Std")
	modules := make([]string, 0, len(imports))
	for module := range imports {
		modules = append(modules, module)
	}
	sort.Strings(modules)
	for _, module := range modules {
		fmt.Fprintln(&out, "import", module)
	}
	fmt.Fprintf(&out, "\nnamespace %s\n%s\nstructure Graph where\n%s\nnamespace Graph\n%s",
		model.namespace(), body.String(), graphFields.String(), relations.String())
	if len(conditions) == 0 {
		fmt.Fprintln(&out, "\ndef WellFormed (_g : Graph) : Prop := True")
	} else {
		fmt.Fprintf(&out, "\ndef WellFormed (g : Graph) : Prop :=\n  %s\n", strings.Join(conditions, " ∧\n  "))
	}
	fmt.Fprintf(&out, "\nend Graph\nend %s\n", model.namespace())
	return SourceFile{Filename: "spec_gen.lean", Source: out.String()}, nil
}
