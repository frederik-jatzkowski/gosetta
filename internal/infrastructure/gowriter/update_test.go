package gowriter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// expect checks all files below root.
func expect(t *testing.T, root string, want map[string]string) {
	t.Helper()
	found := 0
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil || path == root {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if entry.IsDir() {
			if !strings.Contains(strings.Join(keys(want), " "), name+"/") {
				t.Errorf("unexpected directory %s", name)
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if content, ok := want[name]; !ok || content != string(data) {
			t.Errorf("%s contains %q, want %q", name, data, content)
		}
		found++
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if found != len(want) {
		t.Errorf("found %d files, want %d", found, len(want))
	}
}

func keys(files map[string]string) []string {
	var names []string
	for name := range files {
		names = append(names, name)
	}
	return names
}

func changes() []Change {
	return []Change{
		{Path: "a/old.go", Old: []byte("old")},
		{Path: "a/pass.go", Old: []byte("before"), New: []byte("after")},
		{Path: "b/model/new.go", New: []byte("new")},
	}
}

func TestApply(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a/old.go", "old")
	write(t, root, "a/pass.go", "before")
	write(t, root, "a/other.go", "other")
	if err := Apply(root, changes()); err != nil {
		t.Fatal(err)
	}
	expect(t, root, map[string]string{"a/pass.go": "after", "a/other.go": "other", "b/model/new.go": "new"})
}

func TestApplyChangesNothingOnFailure(t *testing.T) {
	for _, test := range []struct {
		name  string
		extra Change
		want  string
	}{
		{"changed file", Change{Path: "a/other.go", Old: []byte("another"), New: []byte("next")}, "changed during generation"},
		{"new file exists", Change{Path: "a/other.go", New: []byte("next")}, "changed during generation"},
		{"outside the root", Change{Path: "../other.go", New: []byte("next")}, "invalid output path"},
		{"not a file", Change{Path: "a", New: []byte("next")}, "must be a regular file"},
		// This one only fails after the other changes were made.
		{"file as directory", Change{Path: "a/other.go/new.go", New: []byte("next")}, "a/other.go"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			files := map[string]string{"a/old.go": "old", "a/pass.go": "before", "a/other.go": "other"}
			for name, content := range files {
				write(t, root, name, content)
			}
			err := Apply(root, append(changes(), test.extra))
			if err == nil || !strings.Contains(filepath.ToSlash(err.Error()), test.want) {
				t.Errorf("got %v, want %q", err, test.want)
			}
			expect(t, root, files)
		})
	}
}

func TestApplyRequiresLock(t *testing.T) {
	root := t.TempDir()
	write(t, root, "a/old.go", "old")
	write(t, root, "a/pass.go", "before")
	if err := os.Mkdir(filepath.Join(root, workspaceName), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Apply(root, changes()); err == nil || !strings.Contains(err.Error(), "a run may be active or interrupted") {
		t.Fatalf("got %v", err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "a/pass.go")); err != nil || string(data) != "before" {
		t.Fatalf("got %q, %v", data, err)
	}
}
