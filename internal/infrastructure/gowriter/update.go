package gowriter

import (
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// Generator returns the complete new output set. Its temporary workspace is
// inside the stage directory, on the same filesystem as the output.
type Generator func(workspace string) ([]gosetta.SourceFile, error)

// Update holds an exclusive stage lock, hides the old generated files during
// generation, and installs the formatted replacements.
func Update(dir, packageName string, generate Generator) (err error) {
	workspace := filepath.Join(dir, ".gosetta-lock")
	if err := os.Mkdir(workspace, 0700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("generation workspace %s already exists (a run may be active or interrupted)", workspace)
		}
		return err
	}

	backup := filepath.Join(workspace, "backup")
	var saved, installed []string
	committed := false
	defer func() {
		if !committed {
			if rollbackErr := restore(dir, backup, saved, installed); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback incomplete; recover files in %s: %w", workspace, rollbackErr))
				return
			}
		}
		if cleanupErr := os.RemoveAll(workspace); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("clean up generation workspace %s: %w", workspace, cleanupErr))
		}
	}()

	if err := os.Mkdir(backup, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, "_gen.go") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("generated path %q must be a regular file", name)
		}
		if err := os.Rename(filepath.Join(dir, name), filepath.Join(backup, name)); err != nil {
			return fmt.Errorf("back up %s: %w", name, err)
		}
		saved = append(saved, name)
	}

	files, err := generate(workspace)
	if err != nil {
		return err
	}
	prepared := filepath.Join(workspace, "prepared")
	if err := os.Mkdir(prepared, 0700); err != nil {
		return err
	}
	if err := prepare(prepared, packageName, files); err != nil {
		return err
	}
	for _, file := range files {
		dest := filepath.Join(dir, file.Filename)
		if _, err := os.Lstat(dest); !errors.Is(err, fs.ErrNotExist) {
			if err != nil {
				return err
			}
			return fmt.Errorf("output %s appeared during generation", file.Filename)
		}
		if err := os.Rename(filepath.Join(prepared, file.Filename), dest); err != nil {
			return fmt.Errorf("install %s: %w", file.Filename, err)
		}
		installed = append(installed, file.Filename)
	}
	committed = true
	return nil
}

var outputName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]*_gen[.]go$")

func prepare(dir, packageName string, files []gosetta.SourceFile) error {
	seen := make(map[string]bool)
	for _, file := range files {
		name := file.Filename
		if !filepath.IsLocal(name) || !outputName.MatchString(name) {
			return fmt.Errorf("invalid output filename %q: expected a local *_gen.go filename", name)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Errorf("duplicate output filename %q", name)
		}
		seen[key] = true
		source, err := format.Source([]byte(file.Source))
		if err != nil {
			return fmt.Errorf("format %s: %w", name, err)
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("read package clause of %s: %w", name, err)
		}
		if parsed.Name.Name != packageName {
			return fmt.Errorf("output %s uses package %q, want %q", name, parsed.Name.Name, packageName)
		}
		const module = "github.com/frederik-jatzkowski/gosetta"
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("read import in %s: %w", name, err)
			}
			if path == module || path == module+"/pkg/gosetta" ||
				strings.HasPrefix(path, module+"/pkg/gosetta/") ||
				strings.HasPrefix(path, module+"/internal/application/") ||
				strings.HasPrefix(path, module+"/internal/domain/") ||
				strings.HasPrefix(path, module+"/internal/infrastructure/") ||
				path == module+"/cmd/gosetta" {
				return fmt.Errorf("output %s imports gosetta package %q", name, path)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, name), source, 0644); err != nil {
			return fmt.Errorf("prepare %s: %w", name, err)
		}
	}
	return nil
}

func restore(dir, backup string, saved, installed []string) error {
	var failures []error
	for _, name := range installed {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, fmt.Errorf("remove new %s: %w", name, err))
		}
	}
	for _, name := range saved {
		destination := filepath.Join(dir, name)
		if _, err := os.Lstat(destination); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = errors.New("destination already exists")
			}
			failures = append(failures, fmt.Errorf("restore %s: %w", name, err))
			continue
		}
		if err := os.Rename(filepath.Join(backup, name), destination); err != nil {
			failures = append(failures, fmt.Errorf("restore %s: %w", name, err))
		}
	}
	return errors.Join(failures...)
}
