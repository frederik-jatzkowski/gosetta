package stage

import (
	"context"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/packages"
)

// App runs stage specifications and builds the resulting Go packages.
type App struct {
	dir    string
	stdout io.Writer
	stderr io.Writer
}

func NewApp(dir string, stdout, stderr io.Writer) App {
	return App{dir: dir, stdout: stdout, stderr: stderr}
}

func (a App) load(ctx context.Context, pattern string, graph bool) ([]*packages.Package, error) {
	if pattern == "" || strings.HasPrefix(pattern, "-") {
		return nil, fmt.Errorf("invalid Go package pattern %q", pattern)
	}
	mode := packages.NeedName | packages.NeedFiles | packages.NeedModule
	if graph {
		mode |= packages.NeedImports | packages.NeedDeps
	}
	found, err := packages.Load(&packages.Config{
		Context:    ctx,
		Dir:        a.dir,
		Mode:       mode,
		BuildFlags: []string{"-tags=gosetta"},
	}, pattern)
	if err != nil {
		return nil, fmt.Errorf("load %q: %w", pattern, err)
	}
	if len(found) == 0 {
		return nil, fmt.Errorf("%q matched no Go packages", pattern)
	}
	for _, pkg := range found {
		if pkg.Dir == "" && len(pkg.Errors) != 0 {
			return nil, fmt.Errorf("load %q: %s", pattern, pkg.Errors[0])
		}
	}
	return found, nil
}

func (a App) hasSpec(pkg *packages.Package) (bool, error) {
	for _, path := range pkg.GoFiles {
		name := filepath.Base(path)
		if strings.HasSuffix(name, "_gen.go") {
			continue
		}
		defaultFile, err := build.Default.MatchFile(filepath.Dir(path), name)
		if err != nil {
			return false, err
		}
		if defaultFile {
			continue
		}
		syntax, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return false, err
		}
		for _, decl := range syntax.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Name.Name == "Spec" {
				return true, nil
			}
		}
	}
	return false, nil
}

func (a App) goCommand(ctx context.Context, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, "go", args...)
	command.Dir = a.dir
	return command
}
