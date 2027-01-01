//go:build gosetta

package specs

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"

	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

// want "incompatible compiler types in dependency"
func DifferentAnalysisDiagnostics() *gosetta.PipelineSpec[Settings, Diagnostic] {
	inner := gosetta.Pipelines().AnalysisFactory(gosetta.NewCompilerTypes[Settings](NewCodelessDiagnostic))
	return gosetta.Pipelines().PipelineFactory(Types()).Pipeline(inner.Analysis())
}

type Node struct{ Name string }

func (node Node) UseName() string { return node.Name }

// want "definition pass requires a namespace"
func NoNamespace() *gosetta.DefSpec {
	return gosetta.Passes().DefinitionFactory(Tree()).Pass()
}

// want "a namespace requires a name"
func UnnamedNamespace() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(Tree())
	return f.Pass(f.Namespace("", f.Declarations(f.Declare(Node.UseName, f.VisibleIn[Node]())), f.Scopes(f.IndependentScope[Node]())))
}

// want "duplicate namespace \"names\""
func DuplicateNamespace() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(Tree())
	return f.Pass(
		f.Namespace("names", f.Declarations(f.Declare(Node.UseName, f.VisibleIn[Node]())), f.Scopes(f.IndependentScope[Node]())),
		f.Namespace("names", f.Declarations(), f.Scopes()),
	)
}

// want "namespace \"names\" requires a scope and declaration rule"
func EmptyNamespace() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(Tree())
	return f.Pass(f.Namespace("names", f.Declarations(), f.Scopes()))
}

// want "duplicate declaration rule for"
func DeclarationInTwoNamespaces() *gosetta.DefSpec {
	f := gosetta.Passes().DefinitionFactory(Tree())
	return f.Pass(
		f.Namespace("first", f.Declarations(f.Declare(Node.UseName, f.VisibleIn[Node]())), f.Scopes(f.IndependentScope[Node]())),
		f.Namespace("second", f.Declarations(f.Declare(Node.UseName, f.VisibleIn[Node]())), f.Scopes(f.IndependentScope[Node]())),
	)
}

func Tree() *gosetta.IRSpec {
	f := gosetta.IR().Factory(Types())
	root := f.Sort("Node")
	return f.Spec(root, f.Record(root, f.Field[string]("Name")))
}

// want "expected a named helper function"
func NilHelper() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(Tree())
	return f.Pass(f.Check(nil))
}

// want "a function literal is not supported"
func Closure() *gosetta.ValidationSpec {
	f := gosetta.Passes().ValidationFactory(Tree())
	return f.Pass(f.Check(func(Node) lean.Result[bool, lean.List[Diagnostic]] {
		return lean.Ok[bool, lean.List[Diagnostic]](true)
	}))
}

// want "a function literal is not supported"
func PredicateLiteral() *gosetta.OptionalPipelineSpec[Settings, Diagnostic] {
	return gosetta.Pipelines().OptionalFactory(Types()).Optional(Tree(), func(Settings) bool { return true })
}
