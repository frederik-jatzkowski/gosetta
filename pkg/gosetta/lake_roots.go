//go:build gosetta

package gosetta

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

const (
	gosettaRootsBegin = "# BEGIN gosetta managed roots"
	gosettaRootsEnd   = "# END gosetta managed roots"
	goLeanRootsBegin  = "# BEGIN go-lean managed roots"
	goLeanRootsEnd    = "# END go-lean managed roots"
)

type lakeRootBlock struct {
	start, end int
	gosetta    bool
}

type lakeLibrary struct {
	dir             string
	gosetta, goLean *lakeRootBlock
	manual          []string
}

type lakeLayout struct {
	libraries []lakeLibrary
	lines     []string
	err       error
}

type lakeConfig struct {
	Libraries []struct {
		Name  string   `toml:"name"`
		Dir   string   `toml:"srcDir"`
		Roots []string `toml:"roots"`
	} `toml:"lean_lib"`
}

// Marker entries associate comment-delimited blocks with their actual TOML
// roots array without rewriting the surrounding configuration.
func readLakeLayout(root string) (*lakeLayout, error) {
	data, err := os.ReadFile(filepath.Join(root, "lakefile.toml"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	layout := &lakeLayout{lines: strings.Split(string(data), "\n")}
	var config lakeConfig
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("lakefile.toml: %w", err)
	}
	var marked []string
	var blocks []*lakeRootBlock
	var active *lakeRootBlock
	for i, line := range layout.lines {
		switch strings.TrimSpace(line) {
		case gosettaRootsBegin, goLeanRootsBegin:
			if active != nil {
				return nil, fmt.Errorf("lakefile.toml: nested managed roots at line %d", i+1)
			}
			active = &lakeRootBlock{start: i, gosetta: strings.TrimSpace(line) == gosettaRootsBegin}
		case gosettaRootsEnd, goLeanRootsEnd:
			if active == nil || active.gosetta != (strings.TrimSpace(line) == gosettaRootsEnd) {
				return nil, fmt.Errorf("lakefile.toml: unmatched managed roots at line %d", i+1)
			}
			active.end = i
			marked = append(marked, fmt.Sprintf("  '__gosetta_root_block_%d__',", len(blocks)))
			blocks = append(blocks, active)
			active = nil
		default:
			if active == nil {
				marked = append(marked, line)
			}
		}
	}
	if active != nil {
		return nil, fmt.Errorf("lakefile.toml: unclosed managed roots block")
	}
	var identified lakeConfig
	if err := toml.Unmarshal([]byte(strings.Join(marked, "\n")), &identified); err != nil {
		return nil, fmt.Errorf("lakefile.toml: %w", err)
	}
	seen := map[int]bool{}
	dirs := map[string]string{}
	for _, lib := range identified.Libraries {
		library := lakeLibrary{dir: filepath.Clean(lib.Dir), manual: lib.Roots}
		for j, block := range blocks {
			marker := fmt.Sprintf("__gosetta_root_block_%d__", j)
			if !slices.Contains(lib.Roots, marker) {
				continue
			}
			if seen[j] {
				return nil, fmt.Errorf("lakefile.toml: ambiguous managed roots")
			}
			seen[j] = true
			target := &library.goLean
			if block.gosetta {
				target = &library.gosetta
			}
			if *target != nil {
				return nil, fmt.Errorf("lakefile.toml: duplicate managed roots in %s", lib.Name)
			}
			*target = block
		}
		if library.goLean == nil && library.gosetta == nil {
			continue
		}
		if !filepath.IsLocal(library.dir) {
			return nil, fmt.Errorf("lakefile.toml: invalid srcDir %q", lib.Dir)
		}
		if previous, ok := dirs[library.dir]; ok {
			return nil, fmt.Errorf("lakefile.toml: libraries %s and %s have the same srcDir %q", previous, lib.Name, library.dir)
		}
		dirs[library.dir] = lib.Name
		layout.libraries = append(layout.libraries, library)
	}
	if len(seen) != len(blocks) {
		return nil, fmt.Errorf("lakefile.toml: managed roots must be within lean_lib roots arrays")
	}
	return layout, nil
}

func (l *lakeLayout) locate(dir string) (int, string, error) {
	if l == nil {
		return -1, filepath.ToSlash(dir), nil
	}
	best := -1
	relative := ""
	for i, lib := range l.libraries {
		rel, err := filepath.Rel(lib.dir, dir)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		if best < 0 || lib.dir != "." && (l.libraries[best].dir == "." || len(lib.dir) > len(l.libraries[best].dir)) {
			best, relative = i, filepath.ToSlash(rel)
		}
	}
	if best < 0 {
		return -1, "", fmt.Errorf("lakefile.toml: no managed srcDir covers %s", dir)
	}
	if relative != "." {
		for _, segment := range strings.Split(relative, "/") {
			if strings.ContainsAny(segment, ".'\r\n\x00«»") {
				return -1, "", fmt.Errorf("directory segment %q cannot be used as a Lean module name", segment)
			}
		}
	}
	return best, relative, nil
}

func (l *lakeLayout) moduleParts(dir, stem string) []string {
	_, rel, err := l.locate(filepath.FromSlash(dir))
	if err != nil {
		l.err = errors.Join(l.err, err)
		return []string{stem}
	}
	if rel == "." || rel == "" {
		return []string{stem}
	}
	return append(strings.Split(rel, "/"), stem)
}

func updatePassRoots(root string, generated []string) error {
	if len(generated) == 0 {
		return nil
	}
	lock := filepath.Join(root, ".gosetta-lake-roots-lock")
	for deadline := time.Now().Add(10 * time.Second); ; {
		err := os.Mkdir(lock, 0700)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || !time.Now().Before(deadline) {
			return fmt.Errorf("lock Lake roots at %s: %w", lock, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	defer os.Remove(lock)
	layout, err := readLakeLayout(root)
	if err != nil || layout == nil {
		return err
	}
	roots := make([]map[string]bool, len(layout.libraries))
	for i := range roots {
		roots[i] = map[string]bool{}
	}
	addRoot := func(file string) error {
		i, rel, err := layout.locate(filepath.Dir(file))
		if err != nil {
			return err
		}
		module := strings.TrimSuffix(filepath.Base(file), ".lean")
		if rel != "." {
			module = strings.ReplaceAll(rel, "/", ".") + "." + module
		}
		roots[i][module] = true
		return nil
	}
	for _, lib := range layout.libraries {
		if lib.gosetta == nil {
			continue
		}
		for _, line := range layout.lines[lib.gosetta.start+1 : lib.gosetta.end] {
			module := strings.Trim(strings.TrimSpace(line), "',\"")
			if module == "" {
				continue
			}
			file := filepath.Join(lib.dir, filepath.FromSlash(strings.ReplaceAll(module, ".", "/"))+".lean")
			if _, err := os.Stat(filepath.Join(root, file)); errors.Is(err, fs.ErrNotExist) {
				continue
			} else if err != nil {
				return err
			}
			if err := addRoot(file); err != nil {
				return err
			}
		}
	}
	for _, file := range generated {
		if err := addRoot(file); err != nil {
			return err
		}
	}
	type replacement struct {
		start, end int
		lines      []string
	}
	var changes []replacement
	for i, lib := range layout.libraries {
		if lib.gosetta == nil && len(roots[i]) == 0 {
			continue
		}
		var start, end int
		if lib.gosetta != nil {
			start, end = lib.gosetta.start, lib.gosetta.end+1
		} else {
			start, end = lib.goLean.start, lib.goLean.start
		}
		names := make([]string, 0, len(roots[i]))
		for module := range roots[i] {
			if !slices.Contains(lib.manual, module) {
				names = append(names, module)
			}
		}
		slices.Sort(names)
		eol := ""
		if strings.HasSuffix(layout.lines[start], "\r") {
			eol = "\r"
		}
		lines := []string{"  " + gosettaRootsBegin + eol}
		for _, name := range names {
			lines = append(lines, fmt.Sprintf("  '%s',%s", name, eol))
		}
		lines = append(lines, "  "+gosettaRootsEnd+eol)
		changes = append(changes, replacement{start, end, lines})
	}
	slices.SortFunc(changes, func(a, b replacement) int { return b.start - a.start })
	before := []byte(strings.Join(layout.lines, "\n"))
	for _, change := range changes {
		layout.lines = slices.Replace(layout.lines, change.start, change.end, change.lines...)
	}
	after := []byte(strings.Join(layout.lines, "\n"))
	if bytes.Equal(before, after) {
		return nil
	}
	filename := filepath.Join(root, "lakefile.toml")
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}
	pending := filepath.Join(lock, "lakefile.toml")
	defer os.Remove(pending)
	if err := os.WriteFile(pending, after, info.Mode().Perm()); err != nil {
		return err
	}
	return os.Rename(pending, filename)
}
