//go:build gosetta

package gosetta

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func modulePath(root string) (string, error) {
	command := exec.Command("go", "list", "-m", "-json")
	command.Dir = root
	command.Env = append(os.Environ(), "GOWORK=off")
	output, err := command.Output()
	if err != nil {
		if failure, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("resolve Go module: %w: %s", err, strings.TrimSpace(string(failure.Stderr)))
		}
		return "", fmt.Errorf("resolve Go module: %w", err)
	}
	var module struct{ Path, Dir string }
	if err := json.Unmarshal(output, &module); err != nil {
		return "", fmt.Errorf("read Go module: %w", err)
	}
	relative, err := filepath.Rel(module.Dir, root)
	if err != nil || relative != "." || module.Path == "" {
		return "", fmt.Errorf("project root %q must be a Go module root", root)
	}
	return module.Path, nil
}

func outputPath(root, dir string) (string, error) {
	path := root
	if dir == "." {
		return path, nil
	}
	for _, component := range strings.Split(dir, string(filepath.Separator)) {
		path = filepath.Join(path, component)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return filepath.Join(root, dir), nil
		}
		if err != nil {
			return "", err
		}
		if !info.IsDir() {
			return "", fmt.Errorf("output path component %q must be a directory", path)
		}
	}
	return path, nil
}

func generateLeanEnums(root, dir string) error {
	relative, err := filepath.Rel(root, dir)
	if err != nil {
		return err
	}
	command := exec.Command("go", "run", "github.com/frederik-jatzkowski/go-lean/cmd/go-lean", "generate", "./"+filepath.ToSlash(relative))
	command.Dir = root
	output, err := command.CombinedOutput()
	if err != nil {
		return fmt.Errorf("generate go-lean enums: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}
