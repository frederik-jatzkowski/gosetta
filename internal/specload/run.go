package specload

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/frederik-jatzkowski/gosetta/internal/generator"
	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
)

// Change is a difference between the module and what its specs generate.
type Change = gowriter.Change

// Plan generates the packages that match the patterns, as seen from dir. It
// returns the root of the module and the changes that bring it up to date.
func Plan(dir string, patterns ...string) (root string, changes []Change, err error) {
	l, err := newLoader(dir)
	if err != nil {
		return "", nil, err
	}
	targets, err := l.expand(dir, patterns)
	if err != nil {
		return "", nil, err
	}
	if err := l.preload(targets); err != nil {
		return "", nil, err
	}
	var failures []error
	seen := map[string]bool{}
	fail := func(err error) {
		if !seen[err.Error()] {
			seen[err.Error()] = true
			failures = append(failures, err)
		}
	}
	// Generating a package can open others. Each of them must be complete, since
	// files that no spec generates are deleted.
	complete := map[string]bool{}
	for len(targets) != 0 {
		for _, target := range targets {
			complete[target] = true
			if _, err := l.complete(target); err != nil {
				fail(err)
			}
		}
		targets = nil
		for _, path := range slices.Sorted(maps.Keys(l.packages)) {
			if !complete[path] {
				targets = append(targets, path)
			}
		}
	}
	if err := errors.Join(failures...); err != nil {
		return "", nil, err
	}
	changes, err = l.changes()
	return l.root, changes, err
}

// expand resolves package patterns to packages of the module.
func (l *loader) expand(dir string, patterns []string) ([]string, error) {
	matched, err := packages.Load(&packages.Config{Dir: dir, Mode: packages.NeedName | packages.NeedFiles, BuildFlags: []string{"-tags=" + specTag}}, patterns...)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, p := range matched {
		if !l.local(p.PkgPath) {
			if len(p.Errors) != 0 {
				return nil, p.Errors[0]
			}
			return nil, fmt.Errorf("package %s is not in module %s", p.ID, l.module)
		}
		opened, err := l.open(p.PkgPath)
		if err != nil {
			return nil, err
		}
		if len(opened.handwritten) == 0 && len(opened.owned) == 0 && len(p.Errors) != 0 {
			return nil, p.Errors[0]
		}
		paths = append(paths, p.PkgPath)
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("%s matches no packages", strings.Join(patterns, " "))
	}
	slices.Sort(paths)
	return paths, nil
}

// preload loads the packages that the sources import from other modules at once.
func (l *loader) preload(paths []string) error {
	seen, external := map[string]bool{}, map[string]bool{}
	for len(paths) != 0 {
		path := paths[len(paths)-1]
		paths = paths[:len(paths)-1]
		if seen[path] {
			continue
		}
		seen[path] = true
		if !l.local(path) {
			external[path] = true
			continue
		}
		p, err := l.open(path)
		if err != nil {
			return err
		}
		for _, syntax := range p.handwritten {
			for _, spec := range syntax.Imports {
				paths = append(paths, strings.Trim(spec.Path.Value, "`\""))
			}
		}
	}
	delete(external, "C")
	_, err := l.importExternal(slices.Sorted(maps.Keys(external))...)
	return err
}

// changes compares the generated files with those on disk.
func (l *loader) changes() ([]Change, error) {
	var changes []Change
	var models []string
	deleted := map[string]bool{}
	for _, path := range slices.Sorted(maps.Keys(l.packages)) {
		p := l.packages[path]
		relative, err := filepath.Rel(l.root, p.dir)
		if err != nil {
			return nil, err
		}
		names := maps.Clone(p.owned)
		for name, file := range p.generated {
			names[name] = file.source
			if isPassModel(name) {
				models = append(models, filepath.Join(relative, name))
			}
		}
		for _, name := range slices.Sorted(maps.Keys(names)) {
			change := Change{Path: filepath.Join(relative, name), Old: p.owned[name]}
			if file := p.generated[name]; file != nil {
				change.New = file.source
			} else {
				deleted[change.Path] = true
			}
			if change.New == nil || change.Old == nil || !bytes.Equal(change.Old, change.New) {
				changes = append(changes, change)
			}
		}
	}
	slices.Sort(models)
	before, after, err := generator.PassRoots(l.root, models, func(file string) (bool, error) {
		if deleted[file] {
			return false, nil
		}
		_, err := os.Stat(filepath.Join(l.root, file))
		if os.IsNotExist(err) {
			return false, nil
		}
		return err == nil, err
	})
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(before, after) {
		changes = append(changes, Change{Path: "lakefile.toml", Old: before, New: after})
	}
	return changes, nil
}
