package specload

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/frederik-jatzkowski/gosetta/internal/generator"
)

// Reader renders specs of single functions, for fixtures.
type Reader struct{ loader *loader }

// NewReader reads specs of the module that contains dir.
func NewReader(dir string) (*Reader, error) {
	l, err := newLoader(dir)
	if err != nil {
		return nil, err
	}
	return &Reader{l}, nil
}

// Module returns the root and the path of the module.
func (r *Reader) Module() (root, path string) { return r.loader.root, r.loader.module }

// Functions returns the functions of a package that can declare a spec.
func (r *Reader) Functions(importPath string) ([]*ast.FuncDecl, error) {
	p, err := r.loader.open(importPath)
	if err != nil {
		return nil, err
	}
	if err := r.loader.preload([]string{importPath}); err != nil {
		return nil, err
	}
	var functions []*ast.FuncDecl
	for _, syntax := range p.files() {
		if !importsDSL(syntax) {
			continue
		}
		for _, decl := range syntax.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Type.Params.NumFields() == 0 && fn.Type.Results.NumFields() == 1 {
				functions = append(functions, fn)
			}
		}
	}
	return functions, nil
}

// Position returns the source position of a function.
func (r *Reader) Position(pos token.Pos) token.Position { return r.loader.position(pos) }

// Render renders the spec that a function returns into the package at location,
// without a Lean model. The result has no files if the function returns only a
// part of a spec.
func (r *Reader) Render(importPath, function string, location generator.StageLocation) ([]generator.SourceFile, error) {
	functions, err := r.Functions(importPath)
	if err != nil {
		return nil, err
	}
	for _, fn := range functions {
		if fn.Name.Name != function {
			continue
		}
		if _, err := r.loader.complete(importPath); err != nil {
			return nil, err
		}
		value, err := r.loader.call(r.loader.packages[importPath], fn)
		if err != nil || !value.IsValid() || !isSpec(value) {
			return nil, err
		}
		files, err := r.loader.generator.Render(value.Interface(), location)
		if err != nil {
			return nil, r.loader.fail(fn.Pos(), err)
		}
		for i, file := range files {
			source, err := formatted(file)
			if err != nil {
				return nil, r.loader.fail(fn.Pos(), err)
			}
			files[i].Source = string(source)
		}
		return files, nil
	}
	return nil, fmt.Errorf("package %s has no function %s", importPath, function)
}
