package gowriter

import (
	"bytes"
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
)

// Update holds an exclusive stage lock and installs formatted replacements.
func Update(dir, packageName string, generate func() ([]SourceFile, error), leanEnums func(string) error) (err error) {
	return update(dir, packageName, generate, leanEnums, false, false, false)
}

// UpdatePassModel installs runtime and model outputs under the same stage lock.
func UpdatePassModel(dir, packageName string, generate func() ([]SourceFile, error), leanEnums func(string) error) error {
	return update(dir, packageName, generate, leanEnums, true, false, false)
}

// UpdateTree installs a stage's node declarations and enums under its stage lock.
func UpdateTree(dir, packageName string, generate func() ([]SourceFile, error), leanEnums func(string) error) error {
	return update(dir, packageName, generate, leanEnums, true, true, false)
}

// UpdateAttributePass installs pass outputs while preserving the separately generated tree.
func UpdateAttributePass(dir, packageName string, generate func() ([]SourceFile, error), leanEnums func(string) error) error {
	return update(dir, packageName, generate, leanEnums, true, false, true)
}

func update(dir, packageName string, generate func() ([]SourceFile, error), leanEnums func(string) error, model, treeOnly, preserveTree bool) (err error) {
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
	createdModelDir := false
	defer func() {
		if !committed {
			if rollbackErr := restore(dir, backup, saved, installed); rollbackErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback incomplete; recover files in %s: %w", workspace, rollbackErr))
				return
			}
			if createdModelDir {
				if cleanupErr := os.Remove(filepath.Join(dir, "model")); cleanupErr != nil {
					err = errors.Join(err, fmt.Errorf("clean up model directory: %w", cleanupErr))
				}
			}
		}
		if cleanupErr := os.RemoveAll(workspace); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("clean up generation workspace %s: %w", workspace, cleanupErr))
		}
	}()

	if err := os.Mkdir(backup, 0700); err != nil {
		return err
	}
	files, err := generate()
	if err != nil {
		return err
	}
	prepared := filepath.Join(workspace, "prepared")
	if err := os.Mkdir(prepared, 0700); err != nil {
		return err
	}
	enumDir := prepared
	if model {
		enumDir = filepath.Join(prepared, "model")
		if err := os.Mkdir(enumDir, 0700); err != nil {
			return err
		}
		var runtimeFiles, modelFiles []SourceFile
		seenLean := false
		for _, file := range files {
			name, inModel := strings.CutPrefix(file.Filename, "model/")
			if !inModel {
				if name == "spec_gen.lean" || name == "pass_gen.lean" {
					if seenLean || !strings.HasPrefix(file.Source, leanModelHeader) {
						return fmt.Errorf("invalid or duplicate Lean model %q", name)
					}
					seenLean = true
					if err := os.WriteFile(filepath.Join(prepared, name), []byte(file.Source), 0644); err != nil {
						return err
					}
					continue
				}
				runtimeFiles = append(runtimeFiles, file)
				continue
			}
			file.Filename = name
			modelFiles = append(modelFiles, file)
		}
		if !seenLean && !treeOnly {
			return fmt.Errorf("missing Lean pass model")
		}
		if err := prepare(enumDir, packageName+"model", modelFiles); err != nil {
			return err
		}
		if err := prepare(prepared, packageName, runtimeFiles); err != nil {
			return err
		}
	} else if err := prepare(prepared, packageName, files); err != nil {
		return err
	}
	generateEnums := false
	for _, file := range files {
		if !strings.HasSuffix(file.Filename, ".go") {
			continue
		}
		syntax, err := parser.ParseFile(token.NewFileSet(), file.Filename, file.Source, parser.PackageClauseOnly|parser.ParseComments)
		if err != nil {
			return fmt.Errorf("read enum directives in %s: %w", file.Filename, err)
		}
		if syntax.Doc == nil {
			continue
		}
		for _, comment := range syntax.Doc.List {
			if strings.HasPrefix(comment.Text, "//golean:generate:enum ") {
				generateEnums = true
				break
			}
		}
	}
	if generateEnums {
		if leanEnums == nil {
			return fmt.Errorf("generated enum declarations require go-lean")
		}
		if err := leanEnums(enumDir); err != nil {
			return err
		}
		generated, err := os.ReadFile(filepath.Join(enumDir, leanEnumFile))
		if err != nil {
			return fmt.Errorf("read generated enums: %w", err)
		}
		if !bytes.HasPrefix(generated, leanEnumHeader) {
			return fmt.Errorf("invalid generated enum source")
		}
		name := leanEnumFile
		if model {
			name = "model/" + name
		}
		files = append(files, SourceFile{Filename: name})
	}
	folders := []string{""}
	if model {
		modelDir := filepath.Join(dir, "model")
		err := os.Mkdir(modelDir, 0755)
		createdModelDir = err == nil
		if err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		info, err := os.Lstat(modelDir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("model path %q must be a directory", modelDir)
		}
		if err := os.Mkdir(filepath.Join(backup, "model"), 0700); err != nil {
			return err
		}
		folders = append(folders, "model")
	}
	pending := make(map[string]bool, len(files))
	for _, file := range files {
		pending[filepath.FromSlash(file.Filename)] = true
	}
	for _, folder := range folders {
		entries, err := os.ReadDir(filepath.Join(dir, folder))
		if err != nil {
			return err
		}
		for _, entry := range entries {
			base := entry.Name()
			if preserveTree && folder == "model" && (base == "types_gen.go" || base == leanEnumFile) {
				continue
			}
			if treeOnly && (folder != "model" || base != "types_gen.go" && base != leanEnumFile) {
				continue
			}
			name := filepath.Join(folder, base)
			var header []byte
			switch {
			case strings.HasSuffix(base, "_gen.go"):
				if model {
					header = []byte("// Code generated by gosetta. DO NOT EDIT.")
				}
			case base == leanEnumFile && (generateEnums || model):
				header = leanEnumHeader
			case model && folder == "" && (base == "spec_gen.lean" || base == "pass_gen.lean"):
				header = []byte(leanModelHeader)
			default:
				continue
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("generated path %q must be a regular file", name)
			}
			old, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return err
			}
			if header != nil {
				if !bytes.HasPrefix(old, header) {
					if model {
						continue
					}
					return fmt.Errorf("generated file %s would overwrite a handwritten file", name)
				}
			}
			if pending[name] {
				next, err := os.ReadFile(filepath.Join(prepared, name))
				if err != nil {
					return err
				}
				if bytes.Equal(old, next) {
					delete(pending, name)
					continue
				}
			}
			if err := os.Rename(filepath.Join(dir, name), filepath.Join(backup, name)); err != nil {
				return fmt.Errorf("back up %s: %w", name, err)
			}
			saved = append(saved, name)
		}
	}

	for _, file := range files {
		if !pending[filepath.FromSlash(file.Filename)] {
			continue
		}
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

const leanEnumFile = "lean.gen.go"
const leanModelHeader = "-- Code generated by gosetta. DO NOT EDIT."

var leanEnumHeader = []byte("// Code generated by go-lean; DO NOT EDIT.")

var outputName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]*_gen[.]go$")

func prepare(dir, packageName string, files []SourceFile) error {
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
			if path == module ||
				strings.HasPrefix(path, module+"/pkg/gosetta/") ||
				strings.HasPrefix(path, module+"/internal/application/") ||
				strings.HasPrefix(path, module+"/internal/domain/") ||
				strings.HasPrefix(path, module+"/internal/infrastructure/") {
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
