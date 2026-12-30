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

type attrTarget struct{ node reflect.Type }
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

func (attrTreeFactory[A]) From(input treeSpec, field string, targets ...attrTarget) *AttrTreeSpec[A] {
	return &AttrTreeSpec[A]{attrTree{captureSpecSource().withCompiler(input), input, field, reflect.TypeFor[A](), targets}}
}

func (p *attrTree) targetRules() (map[string]*attrRule, error) {
	if p == nil || p.input == nil || !token.IsExported(p.attribute) || !token.IsIdentifier(p.attribute) {
		return nil, fmt.Errorf("attribute tree requires an input and exported field name")
	}
	if err := validateAttributeType(p.typ); err != nil {
		return nil, err
	}
	rules := make(map[string]*attrRule, len(p.targets))
	for _, target := range p.targets {
		if rules[target.node.Name()] != nil {
			return nil, fmt.Errorf("duplicate attribute target %s", target.node)
		}
		rules[target.node.Name()] = &attrRule{node: target.node}
	}
	return rules, nil
}

func (p *attrTree) treeSchema(r *attrRender) (string, []attrSort, error) {
	rules, err := p.targetRules()
	if err != nil {
		return "", nil, err
	}
	root, sorts, err := p.input.treeSchema(r)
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
	if pass, ok := spec.(*AttrSpec); ok {
		return pass.tree, pass.tree != nil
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
		nodes = append(nodes, target.node)
	}
	r, err := prepareTreePass(ctx, p.input, nodes, true)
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
