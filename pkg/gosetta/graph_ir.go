//go:build gosetta

package gosetta

import (
	"fmt"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// GraphIRSpec describes the vertex, edge, and root families of a graph.
type GraphIRSpec struct {
	specSource
	vertices graphVertices
	edges    graphEdges
	roots    graphRoots
}

type graphIRFactory struct{ compiler compilerBinding }
type graphField struct {
	name string
	typ  reflect.Type
}
type graphVertex struct {
	def *graphVertexDef
}
type graphVertexDef struct {
	name   string
	key    graphField
	fields []graphField
}
type graphEdge struct {
	name     string
	from, to graphVertex
}
type graphRootSet struct {
	name   string
	vertex graphVertex
}
type graphVertices []graphVertex
type graphEdges []graphEdge
type graphRoots []graphRootSet

// IRFactory creates a factory for directed graph schemas.
func (GraphFactories) IRFactory(compiler compilerBinding) graphIRFactory {
	return graphIRFactory{compiler: compiler}
}

func (graphIRFactory) Field[T any](name string) graphField {
	return graphField{name, reflect.TypeFor[T]()}
}

func (graphIRFactory) Vertex(name string, key graphField, fields ...graphField) graphVertex {
	return graphVertex{&graphVertexDef{name, key, fields}}
}

func (graphIRFactory) Edge(name string, from, to graphVertex) graphEdge {
	return graphEdge{name, from, to}
}

func (graphIRFactory) RootSet(name string, vertex graphVertex) graphRootSet {
	return graphRootSet{name, vertex}
}

func (graphIRFactory) Vertices(records ...graphVertex) graphVertices { return records }
func (graphIRFactory) Edges(edges ...graphEdge) graphEdges           { return edges }
func (graphIRFactory) Roots(roots ...graphRootSet) graphRoots        { return roots }

func (f graphIRFactory) Spec(vertices graphVertices, edges graphEdges, roots graphRoots) *GraphIRSpec {
	return &GraphIRSpec{specSource: captureSpecSource().withCompiler(f.compiler), vertices: vertices, edges: edges, roots: roots}
}

func (v *graphVertexDef) allFields() []graphField {
	return append([]graphField{v.key}, v.fields...)
}

func graphCollection(name string) string {
	if strings.HasSuffix(name, "s") {
		return name
	}
	return name + "s"
}

func (s *GraphIRSpec) validate() error {
	names := map[string]bool{}
	goNames := map[string]bool{"Graph": true, "GraphInput": true, "GraphError": true, "NewGraph": true, "EmptyGraph": true, "NewGraphError": true}
	collections := map[string]bool{}
	members := map[string]bool{}
	registerMember := func(collection, accessor string) error {
		for _, member := range []string{collection + "Data", accessor} {
			if members[member] {
				return fmt.Errorf("duplicate generated graph member %q", member)
			}
			members[member] = true
		}
		return nil
	}
	register := func(name, collection string) error {
		if !token.IsIdentifier(name) || !token.IsExported(name) || names[name] {
			return fmt.Errorf("invalid or duplicate graph declaration %q", name)
		}
		if collections[collection] {
			return fmt.Errorf("duplicate graph collection %q", collection)
		}
		names[name], collections[collection] = true, true
		return nil
	}
	registerType := func(name string) error {
		if goNames[name] {
			return fmt.Errorf("duplicate generated graph name %q", name)
		}
		goNames[name] = true
		return nil
	}

	vertices := map[graphVertex]bool{}
	for _, vertex := range s.vertices {
		v := vertex.def
		if v == nil {
			return fmt.Errorf("missing graph vertex definition")
		}
		if err := register(v.name, graphCollection(v.name)); err != nil {
			return err
		}
		if err := registerType(v.name); err != nil {
			return err
		}
		if err := registerType(v.name + "Index"); err != nil {
			return err
		}
		if err := registerMember(graphCollection(v.name), graphCollection(v.name)); err != nil {
			return err
		}
		vertices[vertex] = true
		fields := map[string]bool{}
		for i, field := range v.allFields() {
			if field.typ == nil || !token.IsIdentifier(field.name) || !token.IsExported(field.name) || fields[field.name] {
				return fmt.Errorf("invalid or duplicate graph field %s.%s", v.name, field.name)
			}
			fields[field.name] = true
			if i != 0 && isGraphEnum(field.typ) {
				continue
			}
			if err := validateAttributeType(field.typ); err != nil {
				return fmt.Errorf("graph field %s.%s: %w", v.name, field.name, err)
			}
		}
		for field := range fields {
			if fields["Use"+field] {
				return fmt.Errorf("graph field %s.Use%s collides with an accessor", v.name, field)
			}
		}
	}
	for _, edge := range s.edges {
		if err := register(edge.name, edge.name); err != nil {
			return err
		}
		if err := registerType(edge.name + "Edge"); err != nil {
			return err
		}
		if err := registerMember(edge.name, edge.name+"From"); err != nil {
			return err
		}
		if !vertices[edge.from] || !vertices[edge.to] {
			return fmt.Errorf("edge %s refers to an undeclared vertex family", edge.name)
		}
	}
	for _, root := range s.roots {
		if err := register(root.name, root.name); err != nil {
			return err
		}
		if err := registerMember(root.name, root.name); err != nil {
			return err
		}
		if !vertices[root.vertex] {
			return fmt.Errorf("root set %s refers to an undeclared vertex family", root.name)
		}
	}
	return nil
}

// isGraphEnum recognizes the representation emitted by go-lean's enum generator.
func isGraphEnum(typ reflect.Type) bool {
	if typ.Kind() != reflect.Struct || typ.Name() == "" || typ.NumField() != 2 {
		return false
	}
	marker, payload := typ.Field(0), typ.Field(1)
	method, ok := typ.MethodByName("Case")
	anyType := reflect.TypeFor[any]()
	return marker.Name == "_" && marker.Type == reflect.TypeFor[[0]func()]() &&
		payload.Name == "payload" && payload.Type == anyType && ok &&
		method.Type.NumIn() == 1 && method.Type.NumOut() == 1 && method.Type.Out(0) == anyType
}

// Generate emits Go and Lean definitions for the graph.
func (s *GraphIRSpec) render(ctx stageContext) ([]SourceFile, error) {
	return s.generate(ctx, nil)
}

func (s *GraphIRSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	if model == nil {
		var err error
		model, err = loadGraphStageModel(ctx)
		if err != nil {
			return nil, err
		}
	}
	leanFile, err := s.renderGraphLean(model)
	if err != nil {
		return nil, err
	}
	files := []SourceFile{s.renderGraphGo(ctx), leanFile}
	return append(files, s.renderGraphEmissions(ctx)), nil
}

func loadGraphStageModel(ctx stageContext) (*leanPassModel, error) {
	model := &leanPassModel{ctx: ctx}
	output, err := filepath.Abs(ctx.OutputDir)
	if err != nil {
		return nil, err
	}
	for dir := output; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			model.module, err = modulePath(dir)
			return model, err
		}
		if filepath.Dir(dir) == dir {
			return nil, fmt.Errorf("no Go module for graph stage %s", ctx.ImportPath)
		}
	}
}

// Generate writes the artifacts owned by this spec.
func (s *GraphIRSpec) Generate() error { return generateOwned(s) }
