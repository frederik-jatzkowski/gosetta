//go:build gosetta

package gosetta

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

// GraphIRSpec describes the vertex, edge, and root families of a graph.
type GraphIRSpec struct{}

func (*GraphIRSpec) compilerBinding() {}

type graphIRFactory struct{}
type graphField struct{}
type graphVertex struct{}
type graphEdge struct{}
type graphRootSet struct{}
type graphVertices struct{}
type graphEdges struct{}
type graphRoots struct{}

// IRFactory creates a factory for directed graph schemas.
func (GraphFactories) IRFactory(compiler compilerBinding) graphIRFactory { panic(notRun) }

func (graphIRFactory) Field[T any](name string) graphField { panic(notRun) }

func (graphIRFactory) Vertex(name string, key graphField, fields ...graphField) graphVertex {
	panic(notRun)
}

func (graphIRFactory) Edge(name string, from, to graphVertex) graphEdge { panic(notRun) }

func (graphIRFactory) RootSet(name string, vertex graphVertex) graphRootSet { panic(notRun) }

func (graphIRFactory) Vertices(records ...graphVertex) graphVertices { panic(notRun) }

func (graphIRFactory) Edges(edges ...graphEdge) graphEdges { panic(notRun) }

func (graphIRFactory) Roots(roots ...graphRootSet) graphRoots { panic(notRun) }

func (graphIRFactory) Spec(vertices graphVertices, edges graphEdges, roots graphRoots) *GraphIRSpec {
	panic(notRun)
}

// GraphProjectionSpec describes a tree walk that collects graph entries.
type GraphProjectionSpec struct{}

func (*GraphProjectionSpec) pipelineStep()    {}
func (*GraphProjectionSpec) compilerBinding() {}

type graphProjectionFactory struct{}
type projectionRule struct{}

// ProjectionFactory creates a projection factory for a tree and graph stage.
func (GraphFactories) ProjectionFactory(upstream treeSpec, graph *GraphIRSpec) graphProjectionFactory {
	panic(notRun)
}

func (graphProjectionFactory) VerticesFrom[N, V any](family string, collect func(N) lean.List[V]) projectionRule {
	panic(notRun)
}

func (graphProjectionFactory) EdgesFrom[N, E any](family string, collect func(N) lean.List[E]) projectionRule {
	panic(notRun)
}

func (graphProjectionFactory) RootsFrom[N, K any](family string, collect func(N) lean.List[K]) projectionRule {
	panic(notRun)
}

func (graphProjectionFactory) Pass(rules ...projectionRule) *GraphProjectionSpec { panic(notRun) }

// GraphAnalysisSpec describes a graph algorithm that produces a fact index.
type GraphAnalysisSpec struct{}

func (*GraphAnalysisSpec) indexProducer()   {}
func (*GraphAnalysisSpec) pipelineStep()    {}
func (*GraphAnalysisSpec) compilerBinding() {}

type graphAnalysisFactory struct{}

// AnalysisFactory binds an analysis to a graph schema and stage.
func (GraphFactories) AnalysisFactory(graph *GraphIRSpec) graphAnalysisFactory { panic(notRun) }

func (graphAnalysisFactory) Pass[G, E any](compute func(G) lean.List[E]) *GraphAnalysisSpec {
	panic(notRun)
}
