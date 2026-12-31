package generator

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestTransformIndexArguments(t *testing.T) {
	leaf := attrVariant{fields: []attrField{{name: "Leaves", sort: "Leaf", list: true}}}
	rules := map[string]helperCall{
		"Root": {"rewriteRoot", ", index0"}, "Leaf": {"rewriteLeaf", ", index1"}, "Plain": {name: "rewritePlain"},
	}
	arguments := indexArguments{
		names: []string{"index0", "index1"},
		types: []*Type{{typ: types.Typ[types.String]}, {typ: types.Typ[types.Bool]}},
	}
	for _, test := range []struct {
		traversal transformTraversal
		want      []string
	}{
		{transformTopDown, []string{
			"replacement := rewriteLeaf(input, index1)",
			"replacement := rewritePlain(input)",
		}},
		{transformBottomUp, []string{
			"func rewriteLeaf(rebuilt stepLeaf, index0 string, index1 bool) stepLeaf",
			"replacement := rewriteLeaf(rebuilt.Value, index1)",
		}},
	} {
		r := &attrRender{root: "Root", ast: "example.test/ir", imports: map[string]string{}, sorts: []attrSort{
			{name: "Root", variants: []attrVariant{leaf}},
			{name: "Leaf", variants: []attrVariant{{}}},
			{name: "Plain", variants: []attrVariant{{}}},
		}}
		pass := &TransformSpec{driver: transformDriver{traversal: test.traversal}}
		source := pass.renderGo(r, rules, arguments)[0].Source
		for _, want := range append(test.want,
			"func walkRoot(input ast.Root, index0 string, index1 bool) Step",
			"childLeaves := listLeaf(node.Leaves, index0, index1)",
			"child := walkLeaf(node, state.Index0, state.Index1)",
			"func Run(program ast.Root, index0 string, index1 bool) Step",
		) {
			if !strings.Contains(source, want) {
				t.Errorf("traversal %v: missing %q in generated Go:\n%s", test.traversal, want, source)
			}
		}
	}
}

func TestTransformNamesDiffer(t *testing.T) {
	names := []string{"Root", "Leaf", "LeafItem", "LeafList", "OptionalLeaf", "StepLeaf"}
	var fields []attrField
	rules := map[string]helperCall{}
	for _, name := range names {
		fields = append(fields, attrField{name: name, sort: name, list: true}, attrField{name: "Maybe" + name, sort: name, optional: true})
		rules[name] = helperCall{name: "rewrite"}
	}
	r := &attrRender{ctx: stageContext{StageLocation: StageLocation{Package: "rewrite"}}, root: "Root", ast: "example.test/ir", imports: map[string]string{}}
	for _, name := range names {
		r.sorts = append(r.sorts, attrSort{name: name, variants: []attrVariant{{fields: fields}}})
	}
	pass := &TransformSpec{driver: transformDriver{traversal: transformBottomUp}}
	source := pass.renderGo(r, rules, indexArguments{})[0].Source
	file, err := parser.ParseFile(token.NewFileSet(), "pass_gen.go", source, 0)
	if err != nil {
		t.Fatalf("%v\n%s", err, source)
	}
	declared := map[string]bool{}
	declare := func(name string) {
		if declared[name] {
			t.Errorf("%s is declared twice", name)
		}
		declared[name] = true
	}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			declare(decl.Name.Name)
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				if spec, ok := spec.(*ast.TypeSpec); ok {
					declare(spec.Name.Name)
				}
			}
		}
	}
}
