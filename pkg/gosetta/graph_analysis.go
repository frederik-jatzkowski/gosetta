//go:build gosetta

package gosetta

import (
	"fmt"
	"go/token"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

// GraphAnalysisSpec describes a graph algorithm that produces a fact index.
type GraphAnalysisSpec struct {
	specSource
	graph      *GraphIRSpec
	graphStage string
	graphType  reflect.Type
	entry      reflect.Type
	compute    any
}

type graphAnalysisFactory struct {
	graph *GraphIRSpec
	stage string
}

// NewGraphAnalysisPassFactory binds an analysis to a graph schema and stage.
func NewGraphAnalysisPassFactory(graph *GraphIRSpec) graphAnalysisFactory {
	return graphAnalysisFactory{graph, graph.producerKey()}
}

func (f graphAnalysisFactory) Pass[G, E any](compute func(G) lean.List[E]) *GraphAnalysisSpec {
	return &GraphAnalysisSpec{specSource: captureSpecSource().withCompiler(f.graph), graph: f.graph, graphStage: f.stage, graphType: reflect.TypeFor[G](), entry: reflect.TypeFor[E](), compute: compute}
}

func (s *GraphAnalysisSpec) indexInfo() (attrIndex, reflect.Type, string, error) {
	if s == nil || s.entry == nil || s.entry.Kind() != reflect.Struct || !token.IsExported(s.entry.Name()) || s.entry.NumField() != 2 {
		return attrIndex{}, nil, "", fmt.Errorf("analysis entry must be a named record with Key and Fact fields")
	}
	key, hasKey := s.entry.FieldByName("Key")
	fact, hasFact := s.entry.FieldByName("Fact")
	if !hasKey || !hasFact || key.Anonymous || fact.Anonymous {
		return attrIndex{}, nil, "", fmt.Errorf("analysis entry must have named Key and Fact fields")
	}
	index, err := indexKey(key.Type)
	return index, fact.Type, "Index", err
}

// Generate emits the Go analysis driver, modeled index, and Lean contract.
func (s *GraphAnalysisSpec) render(ctx stageContext) ([]SourceFile, error) {
	return s.generate(ctx, nil)
}

func (s *GraphAnalysisSpec) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	if s.graph == nil {
		return nil, fmt.Errorf("graph analysis requires a graph schema")
	}
	if err := s.graph.validate(); err != nil {
		return nil, err
	}
	graph, ok := dependencyLocation(ctx, s.graphStage)
	if !ok {
		return nil, fmt.Errorf("graph analysis requires direct graph dependency %q", s.graphStage)
	}
	graphModel := graph.ImportPath + "/model"
	if s.graphType.Name() != "Graph" || s.graphType.PkgPath() != graphModel {
		return nil, fmt.Errorf("analysis input must be %s.Graph", graphModel)
	}
	index, fact, _, err := s.indexInfo()
	if err != nil {
		return nil, err
	}
	modelPath := ctx.ImportPath + "/model"
	if s.entry.PkgPath() != modelPath {
		return nil, fmt.Errorf("analysis entry must be declared in %s", modelPath)
	}
	if model == nil {
		model, err = loadGraphStageModel(ctx)
		if err != nil {
			return nil, err
		}
	}
	r := attrRender{ctx: ctx, imports: map[string]string{
		leanImport: "lean", diagnosticsImport: "gosetta", modelPath: "model", "slices": "slices", "cmp": "cmp", "fmt": "fmt",
	}}
	helper, _, err := r.helper(s.compute)
	if err != nil {
		return nil, err
	}
	entry := r.typeName(s.entry)
	target := r.qualifier(graph.ImportPath)
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n\ntype Index = model.Index\n", ctx.Package)
	fmt.Fprintf(&body, `
func Run(graph %sGraph) lean.Result[Index, gosetta.Diagnostics] {
	return indexEntries(%s(graph))
}

func indexEntries(facts lean.List[%s]) lean.Result[Index, gosetta.Diagnostics] {
	entries := lean.FoldList(facts, []%s(nil), func(entry %s, entries []%s) []%s {
		return append(entries, entry)
	})
	slices.SortFunc(entries, func(a, b %s) int { return cmp.Compare(a.Key%s, b.Key%s) })
	for i := 1; i < len(entries); i++ {
		if entries[i-1].Key == entries[i].Key {
			return lean.Err[Index](lean.Cons(gosetta.NewDiagnostic("graph analysis", "graph.duplicate_fact", fmt.Sprintf("duplicate fact key %%v", entries[i].Key), lean.None[gosetta.SourceSpan]()),gosetta.Diagnostics{}))
		}
	}
	return lean.Ok[Index, gosetta.Diagnostics](Index{Root: buildIndex(entries)})
}

func buildIndex(entries []%s) lean.Box[model.FactNode] {
	if len(entries) == 0 { return lean.Box[model.FactNode]{} }
	mid := len(entries)/2
	return lean.NewBox(model.FactNode{Entry: entries[mid], Left: buildIndex(entries[:mid]), Right: buildIndex(entries[mid+1:])})
}
`, target, helper, entry, entry, entry, entry, entry, entry, index.id, index.id, entry)
	files := r.file(body.String())

	mr := attrRender{ctx: ctx, imports: map[string]string{leanImport: "lean"}}
	mr.ctx.Package += "model"
	mr.ctx.ImportPath = modelPath
	keyType := mr.typeName(index.key)
	factType, err := mr.analysisFactType(fact, map[reflect.Type]bool{})
	if err != nil {
		return nil, err
	}
	var types strings.Builder
	fmt.Fprintf(&types, "package %s\n", mr.ctx.Package)
	fmt.Fprintf(&types, `
type Index struct { Root lean.Box[FactNode] }
type FactNode struct { Entry %s; Left lean.Box[FactNode]; Right lean.Box[FactNode] }

//golean:export
func (idx Index) Lookup(key %s) lean.Option[%s] {
	if idx.Root.IsSome() { return lookupFact(idx.Root.Get(), key) }
	return lean.None[%s]()
}

//golean:termination:by sizeOf node
func lookupFact(node FactNode, key %s) lean.Option[%s] {
	if key%s == node.Entry.Key%s { return lean.Some(node.Entry.Fact) }
	if key%s < node.Entry.Key%s {
		if node.Left.IsSome() { return lookupFact(node.Left.Get(), key) }
		return lean.None[%s]()
	}
	if node.Right.IsSome() { return lookupFact(node.Right.Get(), key) }
	return lean.None[%s]()
}
`, s.entry.Name(), keyType, factType, factType, keyType, factType, index.id, index.id, index.id, index.id, factType, factType)
	typesFile := mr.file(types.String())[0]
	typesFile.Filename = "model/types_gen.go"

	var formal strings.Builder
	fmt.Fprintln(&formal, "-- Code generated by gosetta. DO NOT EDIT.")
	fmt.Fprintln(&formal, "import", model.moduleName(graphModel, graph.Package+"model"))
	fmt.Fprintln(&formal, "import", model.moduleName(modelPath, ctx.Package+"model"))
	fmt.Fprintf(&formal, "\nnamespace %s\n", model.namespace())
	leanEntry, leanIndex := leanGoName(modelPath, s.entry.Name()), leanGoName(modelPath, "Index")
	fmt.Fprintf(&formal, "\ndef IndexesEntries (entries : List %s) (idx : %s) : Prop :=\n", leanEntry, leanIndex)
	fmt.Fprintf(&formal, "  (entries.map (fun entry => entry.«field:Key»)).Nodup ∧\n  (∀ key fact, %s idx key = some fact ↔ ∃ entry ∈ entries, entry.«field:Key» = key ∧ entry.«field:Fact» = fact)\n", leanGoName(modelPath, "Index$Lookup"))
	fmt.Fprintf(&formal, "\ndef Allows (compute : %s → List %s) (graph : %s) (idx : %s) : Prop :=\n  IndexesEntries (compute graph) idx\n\nend %s\n",
		leanGoName(graphModel, "Graph"), leanEntry, leanGoName(graphModel, "Graph"), leanIndex, model.namespace())
	return append(files, typesFile, SourceFile{Filename: "pass_gen.lean", Source: formal.String()}), nil
}

func (r *attrRender) analysisFactType(typ reflect.Type, visited map[reflect.Type]bool) (string, error) {
	if typ.PkgPath() == leanImport {
		name, _, generic := strings.Cut(typ.Name(), "[")
		if !generic {
			if name == "ByteArray" || name == "BitVec" {
				return r.typeName(typ), nil
			}
			return "", fmt.Errorf("unsupported analysis fact type %s", typ)
		}
		var arguments []reflect.Type
		switch name {
		case "Array":
			arguments = []reflect.Type{typ.Field(0).Type.Elem()}
		case "List":
			arguments = []reflect.Type{typ.Field(0).Type.Elem().Field(0).Type}
		case "Box":
			arguments = []reflect.Type{typ.Field(0).Type.Elem()}
		case "Option":
			arguments = []reflect.Type{typ.Field(0).Type}
		case "Result":
			arguments = []reflect.Type{typ.Field(0).Type, typ.Field(1).Type}
		case "OrderedMap":
			entry := typ.Field(0).Type.Elem()
			arguments = []reflect.Type{entry.Field(0).Type, entry.Field(1).Type}
		case "OrderedSet":
			entry := typ.Field(0).Type.Field(0).Type.Elem()
			arguments = []reflect.Type{entry.Field(0).Type}
		default:
			return "", fmt.Errorf("unsupported analysis fact type %s", typ)
		}
		var names []string
		for _, argument := range arguments {
			value, err := r.analysisFactType(argument, visited)
			if err != nil {
				return "", err
			}
			names = append(names, value)
		}
		return r.qualifier(leanImport) + name + "[" + strings.Join(names, ", ") + "]", nil
	}
	if typ.Kind() == reflect.Struct && typ.Name() != "" && !strings.Contains(typ.Name(), "[") {
		if !visited[typ] && !isGraphEnum(typ) {
			visited[typ] = true
			for field := range typ.Fields() {
				if !field.IsExported() || field.Anonymous {
					return "", fmt.Errorf("analysis fact %s requires exported, named fields", typ)
				}
				if _, err := r.analysisFactType(field.Type, visited); err != nil {
					return "", err
				}
			}
		}
		return r.typeName(typ), nil
	}
	if err := validateAttributeType(typ); err != nil {
		return "", fmt.Errorf("analysis fact: %w", err)
	}
	return r.typeName(typ), nil
}

// Generate writes the artifacts owned by this spec.
func (s *GraphAnalysisSpec) Generate() error { return generateOwned(s) }
