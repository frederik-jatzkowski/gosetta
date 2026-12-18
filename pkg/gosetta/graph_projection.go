package gosetta

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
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
	key        reflect.Type
}

func (s *GraphIRSpec) projectionFamilies() []projectionFamily {
	var families []projectionFamily
	for _, vertex := range s.vertices {
		v := vertex.def
		families = append(families, projectionFamily{
			kind: projectionVertices, name: v.name, collection: graphCollection(v.name),
			record: v.name, fields: v.allFields(),
		})
	}
	for _, edge := range s.edges {
		families = append(families, projectionFamily{
			kind: projectionEdges, name: edge.name, collection: edge.name, record: edge.name + "Edge",
			fields: []graphField{{"From", edge.from.def.key.typ}, {"To", edge.to.def.key.typ}},
		})
	}
	for _, root := range s.roots {
		families = append(families, projectionFamily{
			kind: projectionRoots, name: root.name, collection: root.name, key: root.vertex.def.key.typ,
		})
	}
	return families
}

func (s *GraphIRSpec) renderGraphEmissions(ctx StageContext) (SourceFile, bool) {
	r := attrRender{ctx: ctx, imports: map[string]string{}}
	r.ctx.Package += "model"
	r.ctx.ImportPath += "/model"
	var out strings.Builder
	fmt.Fprintf(&out, "package %s\n", r.ctx.Package)
	count := 0
	for _, family := range s.projectionFamilies() {
		if family.record == "" {
			continue
		}
		count++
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
	file := r.file(out.String())[0]
	file.Filename = "model/types_gen.go"
	return file, count != 0
}

// GraphProjectionSpec describes a tree walk that collects graph entries.
type GraphProjectionSpec struct {
	upstream   treeSpec
	graph      *GraphIRSpec
	graphStage string
	rules      []projectionRule
}

type graphProjectionFactory struct {
	upstream   treeSpec
	graph      *GraphIRSpec
	graphStage string
}

type projectionRule struct {
	kind      projectionKind
	family    string
	node      reflect.Type
	item      reflect.Type
	collector any
}

// NewGraphProjectionPassFactory creates a projection factory for a tree and graph stage.
func NewGraphProjectionPassFactory(upstream treeSpec, graph *GraphIRSpec, graphStage string) graphProjectionFactory {
	return graphProjectionFactory{upstream, graph, graphStage}
}

func (graphProjectionFactory) VerticesFrom[N, V any](family string, collect func(N) lean.List[V]) projectionRule {
	return projectionRule{projectionVertices, family, reflect.TypeFor[N](), reflect.TypeFor[V](), collect}
}

func (graphProjectionFactory) EdgesFrom[N, E any](family string, collect func(N) lean.List[E]) projectionRule {
	return projectionRule{projectionEdges, family, reflect.TypeFor[N](), reflect.TypeFor[E](), collect}
}

func (graphProjectionFactory) RootsFrom[N, K any](family string, collect func(N) lean.List[K]) projectionRule {
	return projectionRule{projectionRoots, family, reflect.TypeFor[N](), reflect.TypeFor[K](), collect}
}

func (f graphProjectionFactory) Pass(rules ...projectionRule) *GraphProjectionSpec {
	return &GraphProjectionSpec{f.upstream, f.graph, f.graphStage, rules}
}

type projectionCollector struct {
	family projectionFamily
	item   reflect.Type
	goName string
	lean   string
}

// Generate emits the Go driver and its mathematical Lean model.
func (s *GraphProjectionSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	return s.generate(ctx, nil)
}

func (s *GraphProjectionSpec) generate(ctx StageContext, model *leanPassModel) ([]SourceFile, error) {
	if s.graph == nil {
		return nil, fmt.Errorf("graph projection requires a target graph schema")
	}
	if err := s.graph.validate(); err != nil {
		return nil, err
	}
	graph, ok := ctx.Dependencies[s.graphStage]
	if !ok {
		return nil, fmt.Errorf("graph projection requires direct graph dependency %q", s.graphStage)
	}

	nodes := make([]reflect.Type, len(s.rules))
	for i, rule := range s.rules {
		nodes[i] = rule.node
	}
	r, err := prepareTreePass(ctx, s.upstream, nodes, true)
	if err != nil {
		return nil, err
	}
	if model == nil {
		model, err = loadGraphStageModel(ctx)
		if err != nil {
			return nil, err
		}
	}

	families := s.graph.projectionFamilies()
	byName := make(map[string]projectionFamily, len(families))
	for _, family := range families {
		byName[family.name] = family
	}
	rules := map[string][]projectionCollector{}
	for _, rule := range s.rules {
		family, ok := byName[rule.family]
		if !ok || family.kind != rule.kind {
			return nil, fmt.Errorf("unknown graph family %q for this collector", rule.family)
		}
		if err := family.checkItem(rule.item, graph.ImportPath+"/model"); err != nil {
			return nil, err
		}
		goName, _, err := r.helper(rule.collector)
		if err != nil {
			return nil, err
		}
		leanName, err := model.helper(rule.collector)
		if err != nil {
			return nil, err
		}
		name := rule.node.Name()
		rules[name] = append(rules[name], projectionCollector{family, rule.item, goName, leanName})
	}

	leanFile, err := renderProjectionLean(r, model, graph, families, rules)
	if err != nil {
		return nil, err
	}
	return append(renderProjectionGo(r, graph, rules), leanFile), nil
}

func (f projectionFamily) checkItem(item reflect.Type, graphModel string) error {
	if f.record == "" {
		if item != f.key {
			return fmt.Errorf("collector for %s returns %s, expected %s", f.name, item, f.key)
		}
		return nil
	}
	if item.Name() != f.record || item.PkgPath() != graphModel || item.Kind() != reflect.Struct {
		return fmt.Errorf("collector for %s returns %s, expected %s.%s", f.name, item, graphModel, f.record)
	}
	if item.NumField() == len(f.fields) {
		for i, field := range f.fields {
			if actual := item.Field(i); actual.Name != field.name || actual.Type != field.typ {
				return fmt.Errorf("modeled record %s has stale fields; regenerate the graph schema", item)
			}
		}
		return nil
	}
	return fmt.Errorf("modeled record %s has stale fields; regenerate the graph schema", item)
}
