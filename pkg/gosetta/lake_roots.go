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
)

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
	const begin = "# BEGIN gosetta managed roots"
	const end = "# END gosetta managed roots"
	const goLean = "# BEGIN go-lean managed roots"
	filename := filepath.Join(root, "lakefile.toml")
	old, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	lines := strings.Split(string(old), "\n")
	var kept []string
	roots := make(map[string]bool)
	for _, module := range generated {
		roots[module] = true
	}
	managed := false
	for _, line := range lines {
		switch strings.TrimSpace(line) {
		case begin:
			managed = true
			continue
		case end:
			managed = false
			continue
		}
		module := strings.Trim(strings.TrimSpace(line), "',\"\r")
		if managed {
			path := filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(module, ".", "/"))+".lean")
			if _, err := os.Stat(path); err == nil {
				roots[module] = true
			}
			continue
		}
		if roots[module] {
			continue
		}
		kept = append(kept, line)
	}
	index := slices.IndexFunc(kept, func(line string) bool { return strings.TrimSpace(line) == goLean })
	if index < 0 {
		return fmt.Errorf("%s has no go-lean managed roots block", filename)
	}
	names := make([]string, 0, len(roots))
	for module := range roots {
		names = append(names, module)
	}
	slices.Sort(names)
	block := []string{"  " + begin}
	for _, module := range names {
		block = append(block, fmt.Sprintf("  '%s',", module))
	}
	block = append(block, "  "+end)
	updated := []byte(strings.Join(slices.Insert(kept, index, block...), "\n"))
	if bytes.Equal(old, updated) {
		return nil
	}
	return os.WriteFile(filename, updated, 0644)
}
