package structuredmodel

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir"
)

type Context struct{}

//golean:export
func Prepend(_ Context, head optir.Stmt, tail lean.List[optir.Stmt]) lean.Result[lean.List[optir.Stmt], CompileError] {
	return lean.Ok[lean.List[optir.Stmt], CompileError](lean.Cons(head, tail))
}
