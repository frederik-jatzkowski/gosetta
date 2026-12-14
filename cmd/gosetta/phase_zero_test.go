package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGenerationAndBuild(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "gosetta")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	command := exec.Command("go", "build", "-o", binary, "./cmd/gosetta")
	command.Dir = root
	command.Env = append(os.Environ(), "GOWORK=off")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build gosetta: %v\n%s", err, output)
	}

	workspace := t.TempDir()
	writeFixture(t, workspace, "go.mod", fmt.Sprintf(
		"module fixture.test/stages\n\ngo 1.27.1\n\nrequire github.com/frederik-jatzkowski/gosetta v0.0.0\n\nreplace github.com/frederik-jatzkowski/gosetta => %s\n",
		strconv.Quote(filepath.ToSlash(root))))
	run := func(t *testing.T, want string, args ...string) {
		t.Helper()
		command := exec.Command(binary, args...)
		command.Dir = workspace
		command.Env = append(os.Environ(), "GOWORK=off")
		output, err := command.CombinedOutput()
		if want == "" {
			if err != nil {
				t.Fatalf("gosetta %v: %v\n%s", args, err, output)
			}
			return
		}
		if err == nil || !strings.Contains(string(output), want) {
			t.Fatalf("gosetta %v wanted failure with %q, got %v\n%s", args, want, err, output)
		}
	}

	const specStart = "//go:build gosetta\n\npackage upstream\n\n" +
		"import (\n \"fmt\"\n \"github.com/frederik-jatzkowski/gosetta/pkg/gosetta\"\n)\n\n" +
		"func Spec() ([]gosetta.SourceFile, error) {\n"
	const fresh = "package upstream\n\nconst Fresh = 42\n"
	const old = "package upstream\n\nconst Old = 2\n"
	const obsolete = "package upstream\n\nconst Obsolete = 3\n"
	writeFixture(t, workspace, "upstream/value_gen.go", old)
	writeFixture(t, workspace, "upstream/obsolete_gen.go", obsolete)

	t.Run("rollback", func(t *testing.T) {
		tests := []struct {
			name string
			body string
			want string
		}{
			{"Spec error", "return nil, fmt.Errorf(\"spec refused\")", "spec refused"},
			{"invalid Go", "fmt.Println(\"noise\"); return []gosetta.SourceFile{{Filename:\"valid_gen.go\", Source:\"package upstream\"}, {Filename:\"bad_gen.go\", Source:\"package upstream\\nfunc\"}}, nil", "format bad_gen.go"},
			{"unsafe filename", "fmt.Println(\"noise\"); return []gosetta.SourceFile{{Filename:\"../escape_gen.go\", Source:\"package upstream\"}}, nil", "invalid output filename"},
			{"duplicate filename", "fmt.Println(\"noise\"); return []gosetta.SourceFile{{Filename:\"valid_gen.go\", Source:\"package upstream\"}, {Filename:\"VALID_gen.go\", Source:\"package upstream\"}}, nil", "duplicate output filename"},
			{"gosetta runtime import", "fmt.Println(\"noise\"); return []gosetta.SourceFile{{Filename:\"valid_gen.go\", Source:\"package upstream\\nimport _ \\\"github.com/frederik-jatzkowski/gosetta/pkg/gosetta\\\"\"}}, nil", "imports gosetta package"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				writeFixture(t, workspace, "upstream/spec.go", specStart+test.body+"\n}\n")
				run(t, test.want, "gen", "./upstream")
				assertFixture(t, workspace, "upstream/value_gen.go", old)
				assertFixture(t, workspace, "upstream/obsolete_gen.go", obsolete)
				assertAbsent(t, workspace, "upstream/valid_gen.go")
				assertAbsent(t, workspace, "upstream/.gosetta-lock")
			})
		}
	})

	t.Run("dependency generation precedes final build", func(t *testing.T) {
		writeFixture(t, workspace, "upstream/spec.go", specStart+
			"fmt.Println(\"ordinary stdout\"); return []gosetta.SourceFile{{Filename:\"value_gen.go\", Source:"+strconv.Quote(fresh)+"}}, nil\n}\n")
		writeFixture(t, workspace, "downstream/spec.go", `//go:build gosetta

package downstream

import (
	"fmt"
	"fixture.test/stages/upstream"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() ([]gosetta.SourceFile, error) {
	return []gosetta.SourceFile{{
		Filename: "value_gen.go",
		Source: fmt.Sprintf("package downstream\n\nconst Answer = %d\n", upstream.Fresh),
	}}, nil
}
`)
		// This ordinary file only type checks after downstream generation and
		// exercises the final default-tag build of the requested package.
		writeFixture(t, workspace, "downstream/entry.go", "//go:build !gosetta\n\npackage downstream\n\nconst Entry = Answer\n")
		run(t, "", "build", "./downstream")
		assertFixture(t, workspace, "upstream/value_gen.go", fresh)
		assertFixture(t, workspace, "downstream/value_gen.go", "package downstream\n\nconst Answer = 42\n")
		assertAbsent(t, workspace, "upstream/obsolete_gen.go")

		run(t, "", "gen", "./upstream")
		assertFixture(t, workspace, "upstream/value_gen.go", fresh)

		writeFixture(t, workspace, "downstream/entry.go", "//go:build !gosetta\n\npackage downstream\n\nconst Entry = Missing\n")
		run(t, "go build", "build", "./downstream")
		assertFixture(t, workspace, "downstream/value_gen.go", "package downstream\n\nconst Answer = 42\n")
	})
}

func writeFixture(t *testing.T, root, name, contents string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
}

func assertFixture(t *testing.T, root, name, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte(want)) {
		t.Fatalf("%s = %q, want %q", name, got, want)
	}
}

func assertAbsent(t *testing.T, root, name string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Fatalf("%s should be absent, stat returned %v", name, err)
	}
}
