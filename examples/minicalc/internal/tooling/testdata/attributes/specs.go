//go:build gosetta

package attributes

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/core"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/desugar/surface"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func SelectedTable() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[symbolsmodel.Key]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "DefKey", tree.On[syntax.VarExpr]()), syntax.Spec())
	return f.Pass(f.Rules(f.For[syntax.VarExpr]().FromReference(symbols.Spec(), "variables", syntax.VarExpr.UseName)))
}

// want "unknown namespace \"functions\": expected variables"
func UnknownNamespace() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[symbolsmodel.Key]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "DefKey", tree.On[syntax.VarExpr]()), syntax.Spec())
	return f.Pass(f.Rules(f.For[syntax.VarExpr]().FromReference(symbols.Spec(), "functions", syntax.VarExpr.UseName)))
}

// want "field collision"
func FieldCollision() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[string]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Name", tree.On[syntax.VarExpr]()), syntax.Spec())
	variable := f.For[syntax.VarExpr]()
	return f.Pass(f.Rules(variable.Use("test")))
}

// want "field collision Span"
func ReservedSpan() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint32]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Span", tree.On[syntax.VarExpr]()), syntax.Spec())
	variable := f.For[syntax.VarExpr]()
	return f.Pass(f.Rules(variable.Use(1)))
}

// want "duplicate"
func DuplicateRule() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint32]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Extra", tree.On[syntax.VarExpr]()), syntax.Spec())
	variable := f.For[syntax.VarExpr]()
	return f.Pass(f.Rules(variable.Use(1), variable.Use(2)))
}

// want "exactly one rule"
func MissingRule() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint32]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Extra", tree.On[syntax.VarExpr]()), syntax.Spec())
	return f.Pass(f.Rules())
}

// want "does not match executable upstream"
func OtherUpstream() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint32]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Extra", tree.On[syntax.VarExpr]()), core.Schema())
	variable := f.For[syntax.VarExpr]()
	return f.Pass(f.Rules(variable.Use(1)))
}

// want "no matching target"
func UnknownVariant() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint32]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Extra", tree.On[syntax.VarExpr]()), syntax.Spec())
	return f.Pass(f.Rules(f.For[build.Diagnostic]().Use(1)))
}

// want "unsupported attribute type"
func UnsupportedType() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[[]string]()
	f := gosetta.Attributes().PassFactory(tree.From(syntax.Spec(), "Extra", tree.On[syntax.VarExpr]()), syntax.Spec())
	variable := f.For[syntax.VarExpr]()
	return f.Pass(f.Rules(variable.Use(nil)))
}

func OnAllVariants() *gosetta.AttrSpec {
	tree := gosetta.Attributes().TreeFactory[uint64]()
	f := gosetta.Attributes().PassFactory(tree.From(surface.Grammar(), "Weight", tree.OnAll()), surface.Grammar())
	return f.Pass(f.Rules(
		f.For[surface.Literal]().Use(1), f.For[surface.Group]().Use(2), f.For[surface.Unless]().Use(3),
	))
}
