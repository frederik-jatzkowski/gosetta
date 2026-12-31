package specload

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/frederik-jatzkowski/gosetta/internal/generator"
)

// findModule returns the root and path of the module that contains dir.
func findModule(dir string) (root, module string, err error) {
	root, err = filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(root, "go.mod"))
		if err == nil {
			module := modfile.ModulePath(data)
			if module == "" {
				return "", "", fmt.Errorf("%s has no module path", filepath.Join(root, "go.mod"))
			}
			return root, module, nil
		}
		if !os.IsNotExist(err) {
			return "", "", err
		}
		parent := filepath.Dir(root)
		if parent == root {
			return "", "", fmt.Errorf("no go.mod in %s or its parents", dir)
		}
		root = parent
	}
}

func formatted(file generator.SourceFile) ([]byte, error) {
	if !strings.HasSuffix(file.Filename, ".go") {
		return []byte(file.Source), nil
	}
	source, err := format.Source([]byte(file.Source))
	if err != nil {
		return nil, fmt.Errorf("format %s: %w", file.Filename, err)
	}
	return source, nil
}
