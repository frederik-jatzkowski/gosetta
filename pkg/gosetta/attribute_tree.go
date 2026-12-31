//go:build gosetta

package gosetta

import (
	"fmt"
	"go/token"
	"path"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
)

type attrTarget struct {
	node reflect.Type // nil selects every variant
}
type attrTreeFactory[A any] struct{}

type attrTree struct {
	specSource
	input     treeSpec
	attribute string
	typ       reflect.Type
	targets   []attrTarget
}

// AttrTreeSpec describes the output node types of an attribute pass.
type AttrTreeSpec[A any] struct{ attrTree }

// TreeFactory creates a factory for an attribute tree.
func (AttributeFactories) TreeFactory[A any]() attrTreeFactory[A] { return attrTreeFactory[A]{} }

func (attrTreeFactory[A]) On[S any]() attrTarget { return attrTarget{reflect.TypeFor[S]()} }

// OnAll gives the attribute to every variant of the input tree.
func (attrTreeFactory[A]) OnAll() attrTarget { return attrTarget{} }

func (attrTreeFactory[A]) From(input treeSpec, field string, targets ...attrTarget) *AttrTreeSpec[A] {
	return &AttrTreeSpec[A]{attrTree{captureSpecSource().withCompiler(input), input, field, reflect.TypeFor[A](), targets}}
}

// onAll reports whether every variant has the attribute.
func (p *attrTree) onAll() bool { return len(p.targets) == 1 && p.targets[0].node == nil }

// targetRules returns the variants with the attribute by name. With OnAll, they
// come from the input's schema and have no node type.
func (p *attrTree) targetRules() (map[string]*attrRule, error) {
	var sorts []attrSort
	if p != nil && p.input != nil && p.onAll() {
		var err error
		if _, sorts, err = p.input.treeSchema(&attrRender{imports: map[string]string{}}); err != nil {
			return nil, err
		}
	}
	return p.targetsIn(sorts)
}

func (p *attrTree) targetsIn(sorts []attrSort) (map[string]*attrRule, error) {
	if p == nil || p.input == nil || !token.IsExported(p.attribute) || !token.IsIdentifier(p.attribute) {
		return nil, fmt.Errorf("attribute tree requires an input and exported field name")
	}
	if err := validateAttributeType(p.typ); err != nil {
		return nil, err
	}
	rules := make(map[string]*attrRule, len(p.targets))
	if p.onAll() {
		for _, sort := range sorts {
			for _, variant := range sort.variants {
				rules[variant.name] = &attrRule{}
			}
		}
		return rules, nil
	}
	for _, target := range p.targets {
		if target.node == nil {
			return nil, fmt.Errorf("OnAll cannot be combined with other attribute targets")
		}
		if rules[target.node.Name()] != nil {
			return nil, fmt.Errorf("duplicate attribute target %s", target.node)
		}
		rules[target.node.Name()] = &attrRule{node: target.node}
	}
	return rules, nil
}

func (p *attrTree) treeSchema(r *attrRender) (string, []attrSort, error) {
	if p == nil || p.input == nil {
		return "", nil, fmt.Errorf("attribute tree requires an input and exported field name")
	}
	root, sorts, err := p.input.treeSchema(r)
	if err != nil {
		return "", nil, err
	}
	rules, err := p.targetsIn(sorts)
	if err != nil {
		return "", nil, err
	}
	for i := range sorts {
		for j := range sorts[i].variants {
			variant := &sorts[i].variants[j]
			if rules[variant.name] != nil {
				variant.fields = append(variant.fields, attrField{name: p.attribute, typ: r.typeName(p.typ), value: p.typ})
			}
		}
	}
	return root, sorts, nil
}

func (p *attrTree) stageLocation() (specLocation, error) {
	location, err := p.location()
	if err != nil {
		return location, err
	}
	if path.Base(location.ImportPath) != "tree" {
		return location, fmt.Errorf("attribute tree spec must be declared in a stage's tree package")
	}
	location.ImportPath = path.Dir(location.ImportPath)
	location.OutputDir = filepath.Dir(location.OutputDir)
	stage, ok := strings.CutSuffix(location.Package, "tree")
	if !ok || !token.IsIdentifier(stage) {
		return location, fmt.Errorf("attribute tree package name must be the stage package name followed by tree")
	}
	location.Package = stage
	return location, nil
}

func (p *attrTree) attributeTreeSource() *attrTree { return p }

func attrTreeInput(spec treeSpec) (*attrTree, bool) {
	if tree, ok := spec.(interface{ attributeTreeSource() *attrTree }); ok {
		return tree.attributeTreeSource(), true
	}
	if pass, ok := spec.(attributePass); ok {
		tree := pass.attributePass().tree
		return tree, tree != nil
	}
	return nil, false
}

// Generate writes the node declarations before compiling pass helpers.
func (p *AttrTreeSpec[A]) Generate() error {
	rules, err := p.targetRules()
	if err != nil {
		return err
	}
	location, err := p.stageLocation()
	if err != nil {
		return err
	}
	var input specLocation
	if tree, ok := attrTreeInput(p.input); ok {
		input, err = tree.stageLocation()
	} else {
		var owner ownedSpec
		owner, err = treeDependency(p.input)
		if err == nil {
			input, err = owner.sourceLocation()
		}
	}
	if err != nil {
		return err
	}
	compiler := configOf(p.input)
	ctx := stageContext{StageLocation: location.StageLocation, Compiler: compiler, Dependencies: map[string]stageLocation{input.ImportPath: input.StageLocation}}
	var nodes []reflect.Type
	for _, target := range p.targets {
		if target.node != nil {
			nodes = append(nodes, target.node)
		}
	}
	r, err := p.prepare(ctx, p.input, nodes)
	if err != nil {
		return err
	}
	r.ctx.Package += "model"
	var declarations strings.Builder
	if err := r.declarations(&declarations, p.attribute, p.typ, rules); err != nil {
		return err
	}
	file := r.file(declarations.String())[0]
	file.Filename = "model/types_gen.go"
	return gowriter.UpdateTree(location.OutputDir, location.Package, func() ([]SourceFile, error) {
		return specializeDiagnostics([]SourceFile{file}, compiler, nil), nil
	})
}

// prepare locates the AST of a pass over this tree. Selected node types name its
// package. Without any, OnAll takes the package from the upstream spec.
func (p *attrTree) prepare(ctx stageContext, upstream treeSpec, nodes []reflect.Type) (*attrRender, error) {
	if len(nodes) != 0 || !p.onAll() {
		return prepareTreePass(ctx, upstream, nodes)
	}
	tree, err := describePipelineTree(upstream)
	if err != nil {
		return nil, err
	}
	return prepareTreePassIn(ctx, upstream, tree.pkg, nil, false)
}

func sameAttrUpstream(input, upstream treeSpec) bool {
	if tree, ok := attrTreeInput(input); ok {
		other, ok := attrTreeInput(upstream)
		return ok && tree.producerKey() == other.producerKey()
	}
	first, err := treeDependency(input)
	if err != nil {
		return false
	}
	second, err := treeDependency(upstream)
	return err == nil && first.producerKey() == second.producerKey()
}

func (p *AttrSpec) validateIndices() error {
	declared := map[string]bool{}
	for _, ref := range p.indices {
		if ref.producer == nil {
			return fmt.Errorf("missing index producer")
		}
		idx, _, _, err := ref.producer.indexInfo()
		if err != nil {
			return err
		}
		key := ref.producer.producerKey()
		if idx.key == nil {
			return fmt.Errorf("%s does not publish an index", key)
		}
		if declared[key] {
			return fmt.Errorf("duplicate index declaration for %s", key)
		}
		declared[key] = true
	}
	for _, rule := range p.rules {
		for _, ref := range rule.indices {
			if ref.producer == nil || !declared[ref.producer.producerKey()] {
				return fmt.Errorf("helper for %s uses an undeclared index", rule.node)
			}
		}
	}
	return nil
}

// indexOwner resolves the defining package of the generated index. Graph
// analysis exposes an alias in its public stage package.
func (r *attrRender) indexOwner(stage string, producer indexProducer) (string, error) {
	dep, ok := dependencyLocation(r.ctx, stage)
	if !ok {
		return "", fmt.Errorf("missing direct dependency %q", stage)
	}
	switch producer.(type) {
	case *GraphAnalysisSpec, *AttrSpec:
		if dep.ImportPath == stage+"/model" {
			return dep.ImportPath, nil
		}
		return dep.ImportPath + "/model", nil
	}
	if r.model != nil {
		return r.model.owner(stage), nil
	}
	return dep.ImportPath, nil
}

func (r *attrRender) attributeIndexInput(ref indexRef) (input, pkg, typ string, err error) {
	stage := ref.producer.producerKey()
	_, _, typ, err = ref.producer.indexInfo()
	if err != nil {
		return "", "", "", err
	}
	pkg, err = r.indexOwner(stage, ref.producer)
	if err != nil {
		return "", "", "", err
	}
	return r.bindDependency(pkg, typ), pkg, typ, nil
}
