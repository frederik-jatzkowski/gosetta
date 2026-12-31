package generator

import (
	"fmt"
	"strings"
)

type projectionKind uint8

const (
	projectionVertices projectionKind = iota
	projectionEdges
	projectionRoots
)

type projectionFamily struct {
	kind       projectionKind
	name       string
	collection string
	record     string
	fields     []graphField
	key        *Type
	from, to   *graphVertexDef
}

func (s *GraphIRSpec) projectionFamilies() []projectionFamily {
	var families []projectionFamily
	for _, vertex := range s.vertices {
		v := vertex.def
		families = append(families, projectionFamily{
			kind: projectionVertices, name: v.name, collection: graphCollection(v.name),
			record: v.name, fields: v.allFields(),
			from: v,
		})
	}
	for _, edge := range s.edges {
		families = append(families, projectionFamily{
			kind: projectionEdges, name: edge.name, collection: edge.name, record: edge.name + "Edge",
			fields: []graphField{{"From", edge.from.def.key.typ}, {"To", edge.to.def.key.typ}},
			from:   edge.from.def, to: edge.to.def,
		})
	}
	for _, root := range s.roots {
		families = append(families, projectionFamily{
			kind: projectionRoots, name: root.name, collection: root.name, key: root.vertex.def.key.typ,
			to: root.vertex.def,
		})
	}
	return families
}

func (s *GraphIRSpec) renderGraphEmissions(ctx stageContext) SourceFile {
	r := attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean"}}
	r.ctx.Package += "model"
	r.ctx.ImportPath += "/model"
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
	families := s.projectionFamilies()
	for _, family := range families {
		if family.record == "" {
			continue
		}
		fmt.Fprintf(&out, "\ntype %s struct {\n", family.record)
		for _, field := range family.fields {
			fmt.Fprintf(&out, "%s %s\n", field.name, r.typeName(field.typ))
		}
		fmt.Fprintln(&out, "}")
		for _, field := range family.fields {
			fmt.Fprintf(&out, "//golean:export\nfunc (v %s) Use%s() %s { return v.%s }\n",
				family.record, field.name, r.typeName(field.typ), field.name)
		}
	}

	for _, vertex := range s.vertices {
		fmt.Fprintf(&out, "type %sIndex uint\n", vertex.def.name)
	}
	fmt.Fprintln(&out, "// GraphInput contains keyed vertices, edges, and root sets.\ntype GraphInput struct {")
	for _, family := range families {
		item := family.record
		if item == "" {
			item = r.typeName(family.key)
		}
		fmt.Fprintf(&out, "%s lean.List[%s]\n", family.collection, item)
	}
	fmt.Fprintln(&out, "}")
	fmt.Fprintln(&out, "type Graph struct {")
	for _, family := range families {
		fmt.Fprintf(&out, "%sData %s\n", family.collection, family.arrayType())
	}
	fmt.Fprintln(&out, "}")
	for _, family := range families {
		if family.kind == projectionEdges {
			fmt.Fprintf(&out, "//golean:export\nfunc (g Graph) %sFrom(source %sIndex) lean.Option[lean.Array[%sIndex]] { return g.%sData.Get(uint(source)) }\n",
				family.name, family.from.name, family.to.name, family.collection)
		} else {
			fmt.Fprintf(&out, "//golean:export\nfunc (g Graph) %s() %s { return g.%sData }\n",
				family.collection, family.arrayType(), family.collection)
		}
	}
	fmt.Fprintln(&out, "//golean:export\nfunc EmptyGraph() Graph { return Graph{")
	for _, family := range families {
		fmt.Fprintf(&out, "%sData: %s{},\n", family.collection, family.arrayType())
	}
	fmt.Fprintln(&out, "} }")

	file := r.file(out.String())[0]
	file.Filename = "model/types_gen.go"
	return file
}

func (f projectionFamily) arrayType() string {
	switch f.kind {
	case projectionVertices:
		return "lean.Array[" + f.record + "]"
	case projectionEdges:
		return "lean.Array[lean.Array[" + f.to.name + "Index]]"
	default:
		return "lean.Array[" + f.to.name + "Index]"
	}
}

// GraphProjectionSpec describes a pass from a tree to a graph.
type GraphProjectionSpec struct {
	specSource
	upstream       treeSpec
	graph          *GraphIRSpec
	graphStage     string
	program, input *Type
	project        any
}

type graphProjectionFactory struct {
	upstream   treeSpec
	graph      *GraphIRSpec
	graphStage string
}

// ProjectionFactory creates a projection factory for a tree and graph stage.
func (GraphFactories) ProjectionFactory(upstream treeSpec, graph *GraphIRSpec) graphProjectionFactory {
	return graphProjectionFactory{upstream, graph, graph.producerKey()}
}

func (f graphProjectionFactory) Pass(program, input *Type, project *Func) *GraphProjectionSpec {
	return &GraphProjectionSpec{specSource: sourceOf(f.upstream), upstream: f.upstream, graph: f.graph, graphStage: f.graphStage, program: program, input: input, project: project}
}

func (s *GraphProjectionSpec) render(ctx stageContext) ([]SourceFile, error) {
	if s.graph == nil {
		return nil, fmt.Errorf("graph projection requires a target graph schema")
	}
	if err := s.graph.validate(); err != nil {
		return nil, err
	}
	graph, ok := dependencyLocation(ctx, s.graphStage)
	if !ok {
		return nil, fmt.Errorf("graph projection requires direct graph dependency %q", s.graphStage)
	}
	r, err := prepareTreePassFor(ctx, s.upstream, []*Type{s.program}, true)
	if err != nil {
		return nil, err
	}
	if s.program.Name() != r.root {
		return nil, fmt.Errorf("projection helper takes %s, expected the root %s", s.program, r.root)
	}
	model := graph.ImportPath + "/model"
	if s.input.Name() != "GraphInput" || s.input.PkgPath() != model {
		return nil, fmt.Errorf("projection helper returns %s, expected %s.GraphInput", s.input, model)
	}
	helper, _, err := r.helper(s.project)
	if err != nil {
		return nil, err
	}
	r.imports[diagnosticsImport] = "gosetta"
	return r.file(fmt.Sprintf(`package %s

// Run projects a tree into a validated graph.
//
//golean:export
func Run(program ast.%s) lean.Result[%sGraph, gosetta.Diagnostics] {
	return %sNewGraph(%s(program))
}
`, ctx.Package, r.root, r.qualifier(model), r.qualifier(graph.ImportPath), helper)), nil
}
