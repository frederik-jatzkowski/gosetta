package generator

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

const (
	testModule   = "generator.test"
	testSettings = testModule + "/build"
)

// testPackages is a Host for packages that a test declares.
type testPackages struct {
	t        *testing.T
	universe *Types
	packages map[string]*types.Package
}

func newTestPackages(t *testing.T) *testPackages {
	p := &testPackages{t, NewTypes(), map[string]*types.Package{}}
	p.add(leanImport, "package lean; type Result[T,E any] struct{}; type List[T any] struct{}; type Option[T any] struct{}")
	p.add(testSettings, `package build
type Settings struct{}
func (Settings) Enabled() bool
type Diagnostic struct{}
func Predicate(Settings) bool
func Limit(Settings) uint
`)
	return p
}

func (p *testPackages) Import(path string) (*types.Package, error) {
	if pkg := p.packages[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unknown fixture package %s", path)
}

func (p *testPackages) add(path, source string) {
	p.t.Helper()
	set := token.NewFileSet()
	file, err := parser.ParseFile(set, "source.go", source, 0)
	if err != nil {
		p.t.Fatal(err)
	}
	config := types.Config{Importer: p, IgnoreFuncBodies: true}
	if p.packages[path], err = config.Check(path, set, []*ast.File{file}, nil); err != nil {
		p.t.Fatal(err)
	}
}

func (p *testPackages) typ(path, name string) *Type {
	p.t.Helper()
	object := p.packages[path].Scope().Lookup(name)
	if object == nil {
		p.t.Fatalf("no type %s in %s", name, path)
	}
	return p.universe.Of(object.Type())
}

func (p *testPackages) fn(path, name string) *Func {
	p.t.Helper()
	return &Func{Package: path, PackageName: p.packages[path].Name(), Name: name, Type: p.typ(path, name), Exported: true}
}

// method returns a method expression.
func (p *testPackages) method(path, receiver, name string) *Func {
	p.t.Helper()
	object, _, _ := types.LookupFieldOrMethod(p.packages[path].Scope().Lookup(receiver).Type(), true, p.packages[path], name)
	method, ok := object.(*types.Func)
	if !ok {
		p.t.Fatalf("no method %s.%s in %s", receiver, name, path)
	}
	signature := method.Signature()
	params := []*types.Var{types.NewVar(token.NoPos, nil, "", signature.Recv().Type())}
	for param := range signature.Params().Variables() {
		params = append(params, param)
	}
	expression := types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), signature.Results(), signature.Variadic())
	return &Func{Package: path, PackageName: p.packages[path].Name(), Name: name, Receiver: p.typ(path, receiver), Type: p.universe.Of(expression), Exported: true}
}

func (p *testPackages) text(value string) Constant {
	return Constant{Value: constant.MakeString(value), Type: p.universe.Of(types.Typ[types.String])}
}
