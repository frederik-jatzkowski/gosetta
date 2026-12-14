package stage

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/frederik-jatzkowski/gosetta/internal/infrastructure/gowriter"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
	"golang.org/x/tools/go/packages"
)

// Generate runs the tagged specification for one package.
func (a App) Generate(ctx context.Context, pattern string) error {
	found, err := a.load(ctx, pattern, false)
	if err != nil {
		return err
	}
	if len(found) != 1 {
		return fmt.Errorf("%q resolved to %d packages, want exactly one", pattern, len(found))
	}
	pkg := found[0]
	tagged, err := a.hasSpec(pkg)
	if err != nil {
		return fmt.Errorf("%s: %w", pkg.PkgPath, err)
	}
	if !tagged {
		return fmt.Errorf("%s: no tagged Spec function", pkg.PkgPath)
	}
	return a.generate(ctx, pkg)
}

func (a App) generate(ctx context.Context, pkg *packages.Package) error {
	if pkg.Name == "main" || pkg.Module == nil || pkg.Dir == "" {
		return fmt.Errorf("%s: Spec must be in an importable module package", pkg.PkgPath)
	}
	err := gowriter.Update(pkg.Dir, pkg.Name, func(workspace string) ([]gosetta.SourceFile, error) {
		active, err := a.load(ctx, pkg.PkgPath, false)
		if err != nil {
			return nil, err
		}
		if len(active) != 1 {
			return nil, fmt.Errorf("reload resolved to %d packages, want exactly one", len(active))
		}
		if len(active[0].Errors) != 0 {
			return nil, fmt.Errorf("load tagged stage: %s", active[0].Errors[0])
		}
		return a.runSpec(ctx, workspace, pkg.PkgPath)
	})
	if err != nil {
		return fmt.Errorf("generate %s: %w", pkg.PkgPath, err)
	}
	return nil
}

func (a App) runSpec(ctx context.Context, workspace, path string) ([]gosetta.SourceFile, error) {
	const runnerSource = `package main

import (
	"encoding/json"
	"fmt"
	"os"

	stageSpec %q
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
	var spec func() ([]gosetta.SourceFile, error) = stageSpec.Spec
	files, err := spec()
	if err == nil {
		var contents []byte
		contents, err = json.Marshal(files)
		if err == nil {
			err = os.WriteFile(os.Args[1], contents, 0600)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`
	runner := filepath.Join(workspace, "runner.go")
	result := filepath.Join(workspace, "result.json")
	if err := os.WriteFile(runner, fmt.Appendf(nil, runnerSource, path), 0600); err != nil {
		return nil, fmt.Errorf("write Spec runner: %w", err)
	}
	command := a.goCommand(ctx, "run", "-tags=gosetta", runner, result)
	command.Stdout = a.stdout
	command.Stderr = a.stderr
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("run Spec: %w", err)
	}
	data, err := os.ReadFile(result)
	if err != nil {
		return nil, fmt.Errorf("read Spec result: %w", err)
	}
	var files []gosetta.SourceFile
	if err := json.Unmarshal(data, &files); err != nil {
		return nil, fmt.Errorf("decode Spec result: %w", err)
	}
	return files, nil
}
