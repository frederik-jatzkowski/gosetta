//go:build gosetta

package gosetta

import (
	"errors"
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

type specSource struct {
	compiler specgen.Compiler
	file     string
	key      string
}

func captureSpecSource() specSource {
	var pcs [1]uintptr
	n := runtime.Callers(3, pcs[:])
	if n == 0 {
		return specSource{}
	}
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	slash := strings.LastIndexByte(frame.Function, '/') + 1
	packageName, _, _ := strings.Cut(frame.Function[slash:], ".")
	return specSource{file: frame.File, key: frame.Function[:slash] + packageName}
}

type specLocation struct {
	specgen.StageLocation
	root   string
	module string
}

func (s specSource) producerKey() string { return s.key }

func dependencyLocation(ctx stageContext, key string) (stageLocation, bool) {
	if location, ok := ctx.Dependencies[key]; ok {
		return location, true
	}
	for _, location := range ctx.Dependencies {
		if location.ImportPath == key || location.ImportPath == key+"/model" {
			return location, true
		}
	}
	return stageLocation{}, false
}

func (s specSource) location() (specLocation, error) {
	if !filepath.IsAbs(s.file) {
		return specLocation{}, fmt.Errorf("cannot locate spec source %q: expected an absolute source path", s.file)
	}
	syntax, err := parser.ParseFile(token.NewFileSet(), s.file, nil, parser.PackageClauseOnly)
	if err != nil {
		return specLocation{}, fmt.Errorf("read spec source %q: %w", s.file, err)
	}
	dir := filepath.Dir(s.file)
	root, err := findSpecModule(dir)
	if err != nil {
		return specLocation{}, fmt.Errorf("locate module for spec source %q: %w", s.file, err)
	}
	module, err := modulePath(root)
	if err != nil {
		return specLocation{}, err
	}
	relative, err := filepath.Rel(root, dir)
	if err != nil {
		return specLocation{}, err
	}
	output, err := outputPath(root, relative)
	if err != nil {
		return specLocation{}, err
	}
	return specLocation{
		StageLocation: stageLocation{
			Package: syntax.Name.Name, OutputDir: output, ImportPath: path.Join(module, filepath.ToSlash(relative)),
		},
		root: root, module: module,
	}, nil
}

func findSpecModule(dir string) (string, error) {
	for {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			if !info.Mode().IsRegular() {
				return "", fmt.Errorf("%s is not a regular file", filepath.Join(dir, "go.mod"))
			}
			return dir, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no enclosing go.mod")
		}
		dir = parent
	}
}
