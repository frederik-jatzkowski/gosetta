// Package gowriter writes the files of a generation run.
package gowriter

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const workspaceName = ".gosetta-lock"

// Change replaces one file. Old is nil for a new file, and New for a deleted one.
type Change struct {
	Path     string // relative to the root
	Old, New []byte
}

// Apply makes all changes below root, or none of them if one fails. A file that
// no longer has its old content is an error.
func Apply(root string, changes []Change) (err error) {
	if len(changes) == 0 {
		return nil
	}
	workspace := filepath.Join(root, workspaceName)
	if err := os.Mkdir(workspace, 0o700); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("generation workspace %s already exists (a run may be active or interrupted)", workspace)
		}
		return err
	}
	var undo []func() error
	defer func() {
		if err != nil {
			var failures []error
			for i := len(undo) - 1; i >= 0; i-- {
				failures = append(failures, undo[i]())
			}
			if failure := errors.Join(failures...); failure != nil {
				err = errors.Join(err, fmt.Errorf("rollback incomplete; recover files in %s: %w", workspace, failure))
				return
			}
		}
		if cleanup := os.RemoveAll(workspace); cleanup != nil {
			err = errors.Join(err, fmt.Errorf("clean up generation workspace %s: %w", workspace, cleanup))
		}
	}()

	prepared := func(i int) string { return filepath.Join(workspace, fmt.Sprintf("%d.new", i)) }
	backup := func(i int) string { return filepath.Join(workspace, fmt.Sprintf("%d.old", i)) }
	modes := make([]fs.FileMode, len(changes))
	for i, change := range changes {
		if !filepath.IsLocal(change.Path) {
			return fmt.Errorf("invalid output path %q", change.Path)
		}
		if modes[i], err = verify(filepath.Join(root, change.Path), change.Old); err != nil {
			return err
		}
		if change.New == nil {
			continue
		}
		if err := os.WriteFile(prepared(i), change.New, modes[i]); err != nil {
			return err
		}
	}
	for i, change := range changes {
		target := filepath.Join(root, change.Path)
		if change.Old != nil {
			if err := os.Rename(target, backup(i)); err != nil {
				return fmt.Errorf("back up %s: %w", change.Path, err)
			}
			undo = append(undo, func() error { return os.Rename(backup(i), target) })
		}
		if change.New == nil {
			continue
		}
		created, err := makeDir(filepath.Dir(target))
		for _, dir := range created {
			undo = append(undo, func() error { return os.Remove(dir) })
		}
		if err != nil {
			return err
		}
		if err := os.Rename(prepared(i), target); err != nil {
			return fmt.Errorf("install %s: %w", change.Path, err)
		}
		undo = append(undo, func() error { return os.Remove(target) })
	}
	return nil
}

// verify checks that a file still has the expected content.
func verify(path string, want []byte) (fs.FileMode, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) && want == nil {
		return 0o644, nil
	}
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, fmt.Errorf("generated path %s must be a regular file", path)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if want == nil || !bytes.Equal(got, want) {
		return 0, fmt.Errorf("%s changed during generation", path)
	}
	return info.Mode().Perm(), nil
}

// makeDir creates a directory and returns the new ones, parents first.
func makeDir(dir string) ([]string, error) {
	err := os.Mkdir(dir, 0o755)
	switch {
	case err == nil:
		return []string{dir}, nil
	case errors.Is(err, fs.ErrExist):
		return nil, nil
	case !errors.Is(err, fs.ErrNotExist):
		return nil, err
	}
	created, err := makeDir(filepath.Dir(dir))
	if err != nil {
		return created, err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return created, err
	}
	return append(created, dir), nil
}
