package gosetta_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

type builderFunc func(gosetta.StageContext) ([]gosetta.SourceFile, error)

func (build builderFunc) Generate(ctx gosetta.StageContext) ([]gosetta.SourceFile, error) {
	return build(ctx)
}

func TestComposerRunsThroughTarget(t *testing.T) {
	root := testModule(t)
	composer := gosetta.NewComposerFactory().Composer(root, ".")
	var ran []string
	for _, stage := range []struct {
		name string
		deps []string
	}{
		{name: "parser", deps: []string{"syntax", "tokens"}},
		{name: "unrelated"},
		{name: "syntax", deps: []string{"tokens"}},
		{name: "tokens"},
	} {
		register(t, composer, stage.name, stage.deps, builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) {
			ran = append(ran, stage.name)
			return valueFiles(), nil
		}))
	}

	var stderr bytes.Buffer
	if code := composer.RunCLI([]string{"-through", "parser"}, &bytes.Buffer{}, &stderr); code != 0 {
		t.Fatalf("run CLI: exit %d: %s", code, &stderr)
	}
	want := []string{"tokens", "syntax", "parser"}
	if !slices.Equal(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
	if _, err := os.Stat(filepath.Join(root, "unrelated")); !os.IsNotExist(err) {
		t.Fatalf("unrelated directory should not exist: %v", err)
	}
	ran = nil
	if err := composer.Generate(""); err != nil {
		t.Fatal(err)
	}
	want = append(want, "unrelated")
	if !slices.Equal(ran, want) {
		t.Fatalf("ran %v, want %v", ran, want)
	}
}

func TestComposerRejectsInvalidGraphBeforeGeneration(t *testing.T) {
	for _, test := range []struct {
		name    string
		deps    []string
		through string
		want    string
	}{
		{name: "cycle", deps: []string{"upstream"}, want: "dependency cycle"},
		{name: "missing dependency", deps: []string{"missing"}, want: `depends on unknown stage "missing"`},
		{name: "unknown target", through: "missing", want: `unknown stage "missing"`},
	} {
		t.Run(test.name, func(t *testing.T) {
			composer := gosetta.NewComposerFactory().Composer(testModule(t), ".")
			build := builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) {
				t.Fatal("builder ran before graph validation")
				return nil, nil
			})
			register(t, composer, "valid", nil, build)
			register(t, composer, "upstream", []string{"downstream"}, build)
			register(t, composer, "downstream", test.deps, build)
			err := composer.Generate(test.through)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestComposerKeepsEarlierOutputsAfterFailure(t *testing.T) {
	root := testModule(t)
	composer := gosetta.NewComposerFactory().Composer(root, ".")
	register(t, composer, "upstream", nil, builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) {
		return valueFiles(), nil
	}))
	bad := false
	register(t, composer, "downstream", []string{"upstream"}, builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) {
		if !bad {
			return valueFiles(), nil
		}
		return []gosetta.SourceFile{
			{Filename: "replacement_gen.go", Source: "package sample"},
			{Filename: "invalid_gen.go", Source: "package"},
		}, nil
	}))
	if err := composer.Generate(""); err != nil {
		t.Fatal(err)
	}
	upstream := filepath.Join(root, "upstream", "value_gen.go")
	if err := os.Remove(upstream); err != nil {
		t.Fatal(err)
	}
	bad = true
	err := composer.Generate("")
	if err == nil || !strings.Contains(err.Error(), `stage "downstream"`) {
		t.Fatalf("error = %v, want failing stage", err)
	}
	for _, path := range []string{upstream, filepath.Join(root, "downstream", "value_gen.go")} {
		content, err := os.ReadFile(path)
		if err != nil || string(content) != valueFiles()[0].Source {
			t.Fatalf("read %s: %q, %v", path, content, err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, "downstream"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("downstream files after failed generation = %v, %v", entries, err)
	}
}

func TestComposerReplacesCompleteOutputSet(t *testing.T) {
	root := testModule(t)
	composer := gosetta.NewComposerFactory().Composer(root, ".")
	lex := gosetta.NewTokenFactory()
	spec := lex.Spec(lex.Symbol("Plus", "+"))
	register(t, composer, "tokens", nil, spec)
	tokens := filepath.Join(root, "tokens")
	if err := os.Mkdir(tokens, 0755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(tokens, "obsolete_gen.go")
	if err := os.WriteFile(stale, []byte("old"), 0644); err != nil {
		t.Fatal(err)
	}
	generate := func() []byte {
		t.Helper()
		if err := composer.Generate(""); err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(filepath.Join(tokens, "tokens_gen.go"))
		if err != nil {
			t.Fatal(err)
		}
		return content
	}
	if first, second := generate(), generate(); !bytes.Equal(first, second) {
		t.Fatal("lexer generation changed between runs")
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale output should not exist: %v", err)
	}
}

func TestComposerReportsBuilderFailure(t *testing.T) {
	composer := gosetta.NewComposerFactory().Composer(testModule(t), ".")
	unavailable := errors.New("builder unavailable")
	register(t, composer, "tokens", nil, builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) {
		return nil, unavailable
	}))
	if err := composer.Generate(""); !errors.Is(err, unavailable) {
		t.Fatalf("error = %v, want wrapped builder error", err)
	}
}

func TestComposerValidatesRegistration(t *testing.T) {
	build := builderFunc(func(gosetta.StageContext) ([]gosetta.SourceFile, error) { return valueFiles(), nil })
	composer := gosetta.NewComposerFactory().Composer(testModule(t), ".")
	register(t, composer, "tokens", nil, build)
	for _, stage := range []gosetta.Stage{
		{Name: "tokens", Package: "sample", Builder: build},
		{Name: "Tokens", Package: "sample", Builder: build},
		{Name: "../outside", Package: "sample", Builder: build},
		{Name: "syntax/../outside", Package: "sample", Builder: build},
		{Name: "/outside", Package: "sample", Builder: build},
		{Name: `syntax\parser`, Package: "sample", Builder: build},
		{Name: "keyword", Package: "package", Builder: build},
		{Name: "missing", Package: "sample"},
	} {
		if err := composer.Register(stage); err == nil {
			t.Errorf("invalid stage accepted: %+v", stage)
		}
	}
}

type FixtureToken struct{ Value int64 }

func (FixtureToken) Kind() int { return 7 }

type MarkerToken struct{}

func (MarkerToken) Kind() int { return 8 }

func TestComposerDerivesParserImport(t *testing.T) {
	root := testModule(t)
	repo, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	workspace := exec.CommandContext(t.Context(), "go", "work", "init", ".", repo)
	workspace.Dir = root
	workspace.Env = append(os.Environ(), "GOWORK=off")
	if output, err := workspace.CombinedOutput(); err != nil {
		t.Fatalf("create workspace: %v\n%s", err, output)
	}
	t.Setenv("GOWORK", filepath.Join(root, "go.work"))
	composer := gosetta.NewComposerFactory().Composer(root, "compiler/internal")
	syntax := gosetta.NewSyntaxFactory()
	program := syntax.NonTerminal("Program")
	spec := syntax.Spec(program, syntax.Productions(
		syntax.Production(program, "ProgramNode", syntax.Term[MarkerToken](), syntax.Payload[FixtureToken]("Value")),
	))
	for _, stage := range []gosetta.Stage{
		{Name: "syntax", Package: "syntax", Builder: syntax.AST(spec)},
		{Name: "syntax/parser", Package: "parser", Builder: syntax.Parser(spec, "syntax"), DependsOn: []string{"syntax"}},
	} {
		if err := composer.Register(stage); err != nil {
			t.Fatal(err)
		}
	}
	if err := composer.Generate("syntax/parser"); err != nil {
		t.Fatal(err)
	}
	syntaxDir := filepath.Join(root, "compiler", "internal", "syntax")
	for _, file := range []string{"ast_gen.go", "lean.gen.go", "parser/spec_gen.lean"} {
		if _, err := os.Stat(filepath.Join(syntaxDir, file)); err != nil {
			t.Fatal(err)
		}
	}
	source, err := os.ReadFile(filepath.Join(syntaxDir, "parser", "parser_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`ast "example.test/pipeline/compiler/internal/syntax"`, "case 7:", "Value: values[1].(lexer.FixtureToken).Value"} {
		if !bytes.Contains(source, []byte(want)) {
			t.Errorf("generated parser is missing %q", want)
		}
	}
}

func TestSyntaxSpecRejectsInvalidRules(t *testing.T) {
	syntax := gosetta.NewSyntaxFactory()
	program := syntax.NonTerminal("Program")
	missing := syntax.NonTerminal("Missing")
	rule := syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Term[MarkerToken]()))
	ctx := gosetta.StageContext{StageLocation: gosetta.StageLocation{Package: "syntax", ImportPath: "example.test/syntax"}}
	for _, test := range []struct {
		name string
		spec *gosetta.SyntaxSpec
		want string
	}{
		{"missing start", syntax.Spec(gosetta.NonTerminalSymbol{}, rule), "must be an AST sort"},
		{"undefined nonterminal", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Term[MarkerToken](), syntax.NonTerm(missing)))), "undefined nonterminal"},
		{"payload-free token", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Payload[MarkerToken]("Value")))), "exactly one exported"},
		{"duplicate binding", syntax.Spec(program, syntax.Productions(syntax.Production(program, "ProgramNode", syntax.Payload[FixtureToken]("Value"), syntax.Payload[FixtureToken]("Value")))), "duplicate field"},
		{"unused precedence", syntax.Spec(program, rule, syntax.Precedence(syntax.Left(syntax.Term[FixtureToken]()))), "absent from the grammar"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := syntax.AST(test.spec).Generate(ctx)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func testModule(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.test/pipeline\n\ngo 1.27.1\n"), 0644)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func register(t *testing.T, composer *gosetta.Composer, name string, deps []string, build gosetta.Builder) {
	t.Helper()
	err := composer.Register(gosetta.Stage{Name: name, Package: "sample", Builder: build, DependsOn: deps})
	if err != nil {
		t.Fatal(err)
	}
}

func valueFiles() []gosetta.SourceFile {
	return []gosetta.SourceFile{{Filename: "value_gen.go", Source: "package sample\n\nconst Value = 1\n"}}
}
