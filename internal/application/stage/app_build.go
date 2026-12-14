package stage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Build generates the stage packages in the tagged import graph before invoking
// the ordinary Go build.
func (a App) Build(ctx context.Context, pattern string) error {
	roots, err := a.load(ctx, pattern, true)
	if err != nil {
		return err
	}
	manifest, err := a.goCommand(ctx, "env", "GOMOD").Output()
	if err != nil {
		return fmt.Errorf("locate module for %q: %w", pattern, err)
	}
	moduleFile := strings.TrimSpace(string(manifest))
	if moduleFile == "" || filepath.Clean(moduleFile) == filepath.Clean(os.DevNull) {
		return fmt.Errorf("build %q: run from within a Go module", pattern)
	}
	moduleDir := filepath.Dir(moduleFile)
	order, err := a.stagesInOrder(roots, moduleDir)
	if err != nil {
		return err
	}
	for _, pkg := range order {
		if err := a.generate(ctx, pkg); err != nil {
			return err
		}
	}
	command := a.goCommand(ctx, "build", pattern)
	command.Stdout = a.stdout
	command.Stderr = a.stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("go build %q: %w", pattern, err)
	}
	return nil
}

func (a App) stagesInOrder(roots []*packages.Package, moduleDir string) ([]*packages.Package, error) {
	fileInfo, err := os.Stat(moduleDir)
	if err != nil {
		return nil, fmt.Errorf("inspect module directory %s: %w", moduleDir, err)
	}
	var ordered []*packages.Package
	visiting := make(map[string]bool)
	finished := make(map[string]bool)
	inModule := make(map[string]bool)
	var visit func(*packages.Package) error
	visit = func(pkg *packages.Package) error {
		if pkg.Module == nil || pkg.Module.Dir == "" || finished[pkg.ID] {
			return nil
		}
		local, known := inModule[pkg.Module.Dir]
		if !known {
			info, err := os.Stat(pkg.Module.Dir)
			if err != nil {
				return fmt.Errorf("discover %s: %w", pkg.PkgPath, err)
			}
			local = os.SameFile(info, fileInfo)
			inModule[pkg.Module.Dir] = local
		}
		if !local {
			return nil
		}
		if visiting[pkg.ID] {
			return fmt.Errorf("discover %s: package import cycle", pkg.PkgPath)
		}
		visiting[pkg.ID] = true
		names := make([]string, 0, len(pkg.Imports))
		for name := range pkg.Imports {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if err := visit(pkg.Imports[name]); err != nil {
				return err
			}
		}
		tagged, err := a.hasSpec(pkg)
		if err != nil {
			return fmt.Errorf("discover %s: %w", pkg.PkgPath, err)
		}
		if tagged {
			ordered = append(ordered, pkg)
		}
		delete(visiting, pkg.ID)
		finished[pkg.ID] = true
		return nil
	}
	slices.SortFunc(roots, func(left, right *packages.Package) int {
		return strings.Compare(left.PkgPath, right.PkgPath)
	})
	for _, root := range roots {
		if err := visit(root); err != nil {
			return nil, err
		}
	}
	return ordered, nil
}
