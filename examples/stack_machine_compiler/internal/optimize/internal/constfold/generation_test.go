//go:build gosetta

package constfold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/optimize/internal/constfold/model"
	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/typed"
	"github.com/frederik-jatzkowski/gosetta/internal/specgen"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func TestGeneratedTraversalStrategies(t *testing.T) {
	const module = "github.com/frederik-jatzkowski/gosetta"
	const example = module + "/examples/stack_machine_compiler"
	const internal = example + "/internal"
	repo, err := filepath.Abs("../../../../../..")
	if err != nil {
		t.Fatal(err)
	}
	f := gosetta.Passes().TransformFactory(typed.Spec())
	rules := f.Rules(f.Rewrite(constfoldmodel.FoldExpr))
	for _, test := range []struct {
		name       string
		spec       *gosetta.TransformSpec
		foldsOuter bool
	}{
		{"top-down", f.Pass(f.Driver(f.TopDown()), rules), false},
		{"bottom-up", f.Pass(f.Driver(f.BottomUp()), rules), true},
	} {
		t.Run(test.name, func(t *testing.T) {
			files, err := specgen.Render(test.spec, specgen.Context{
				StageLocation: specgen.StageLocation{Package: "fixture", ImportPath: internal + "/optimize/internal/constfold"},
				Dependencies:  map[string]specgen.StageLocation{"typed": {ImportPath: internal + "/typed"}},
			})
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			write := func(name, contents string) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
					t.Fatal(err)
				}
			}
			write("go.mod", fmt.Sprintf("module %s/optimize/transformfixture\n\ngo 1.27.1\n\nrequire %s v0.0.0\nreplace %s => %q\n", internal, module, module, filepath.ToSlash(repo)))
			for _, file := range files {
				write(file.Filename, file.Source)
			}
			write("pass_test.go", fmt.Sprintf(`package fixture

import (
 "testing"
 ast %q
 build %q
 "github.com/frederik-jatzkowski/go-lean/pkg/lean"
 "github.com/frederik-jatzkowski/gosetta/pkg/transform"
)

var _ func(ast.Program) transform.Step[ast.Program] = Run

func TestSpans(t *testing.T) {
 span := func(start, end uint) lean.Option[build.SourceSpan] { return lean.Some(build.SourceSpan{Start: start, End: end}) }
 lit := func(value int64, start uint) ast.Expr { return ast.NewExprIntLit(ast.IntLit{Value: value, Span: span(start, start+1)}) }
 add := ast.NewExprAddExpr(ast.AddExpr{Left: lit(1, 8), Right: lit(2, 10), Span: span(4, 11)})
 not := ast.NewExprNotExpr(ast.NotExpr{Operand: add, Span: span(0, 11)})
 result := Run(ast.NewProgramProgramNode(ast.ProgramNode{Expression: not, Span: span(0, 11)}))
 root := result.Value.Case().(ast.ProgramNode).Expression.Case().(ast.NotExpr)
 folded := root.Operand.Case().(ast.IntLit)
 if folded.Value != 3 || folded.Span != span(4, 11) || root.Span != span(0, 11) {
  t.Fatalf("got %%+v in %%+v", folded, root)
 }
}

func TestTraversal(t *testing.T) {
 lit := func(value int64) ast.Expr { return ast.NewExprIntLit(ast.IntLit{Value: value}) }
 add := func(left, right ast.Expr) ast.Expr { return ast.NewExprAddExpr(ast.AddExpr{Left: left, Right: right}) }
 program := func(expr ast.Expr) ast.Program { return ast.NewProgramProgramNode(ast.ProgramNode{Expression: expr}) }
 if Run(program(lit(7))).Changed {
  t.Fatal("literal changed")
 }
 siblings := ast.NewExprSubExpr(ast.SubExpr{Left: add(lit(1), lit(2)), Right: add(lit(4), lit(5)), InferredType: 1})
 transformed := Run(program(siblings))
 if !transformed.Changed {
  t.Fatal("lost changes from siblings")
 }
 subtraction := transformed.Value.Case().(ast.ProgramNode).Expression.Case().(ast.SubExpr)
 if subtraction.Left.Case().(ast.IntLit).Value != 3 ||
    subtraction.Right.Case().(ast.IntLit).Value != 9 || subtraction.InferredType != 1 {
  t.Fatalf("unexpected subtraction: %%v", subtraction)
 }
 first := Run(program(add(add(lit(255), lit(1)), lit(7))))
 if !first.Changed {
  t.Fatal("lost child change")
 }
 expr := first.Value.Case().(ast.ProgramNode).Expression
 if %t {
  if lit, ok := expr.Case().(ast.IntLit); !ok || lit.Value != 7 {
   t.Fatalf("got %%v, want 7", expr.Case())
  }
 } else {
  outer, ok := expr.Case().(ast.AddExpr)
  if !ok {
   t.Fatalf("got %%v, want addition", expr.Case())
  }
  if lit, ok := outer.Left.Case().(ast.IntLit); !ok || lit.Value != 0 {
   t.Fatalf("got %%v, want 0", outer.Left.Case())
  }
  if !Run(first.Value).Changed {
   t.Fatal("expected second sweep to fold the outer addition")
  }
 }
}
`, internal+"/typed/model", internal+"/build", test.foldsOuter))
			cmd := exec.Command("go", "test", "-mod=mod", ".")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off")
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v\n%s", err, output)
			}
		})
	}
}
