//go:build gosetta

// Package syntax uses every form of list and optional part.
package syntax

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/tokens"
	"github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func Spec() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(build.Types())
	program, decl, param := f.NonTerminal("Program"), f.NonTerminal("Decl"), f.NonTerminal("Param")
	typ, item, result := f.NonTerminal("Type"), f.NonTerminal("Item"), f.NonTerminal("Result")
	stmt, initializer, alternative := f.NonTerminal("Stmt"), f.NonTerminal("Initializer"), f.NonTerminal("Alternative")
	expr, rest, label, separator := f.NonTerminal("Expr"), f.NonTerminal("Rest"), f.NonTerminal("Label"), f.NonTerminal("Separator")

	comma, semicolon := f.Term[tokens.CommaToken](), f.Term[tokens.SemicolonToken]()
	body := f.List(stmt, "Body").DelimitedBy(semicolon).RequireTrailing()

	return f.Spec(program, f.Productions(
		f.Production(program, "ProgramNode", f.List(decl, "Decls")),

		f.Production(decl, "TypeDecl", f.Term[tokens.TypeToken](), f.Payload[tokens.IdentToken]("Name"), f.Term[tokens.AssignToken](), f.Child(typ, "Type")),
		f.Production(decl, "FnDecl", f.Term[tokens.FnToken](), f.Payload[tokens.IdentToken]("Name"),
			f.Term[tokens.LParenToken](), f.List(param, "Params").DelimitedBy(comma).AllowTrailing(), f.Term[tokens.RParenToken](),
			f.Optional(result, "Result"),
			f.Term[tokens.LBraceToken](), body, f.Term[tokens.RBraceToken]()),
		f.Production(param, "ParamNode", f.Payload[tokens.IdentToken]("Name"), f.Term[tokens.ColonToken](), f.Child(typ, "Type")),
		f.Production(result, "ResultNode", f.Term[tokens.ColonToken](), f.Child(typ, "Type")),

		f.Production(typ, "ScalarType", f.Term[tokens.IntTypeToken]()),
		f.Production(typ, "CompositeType", f.Term[tokens.LBraceToken](), f.List(item, "Items").DelimitedBy(comma), f.Term[tokens.RBraceToken]()),
		f.Production(item, "ItemNode", f.Payload[tokens.IdentToken]("Name"), f.Term[tokens.ColonToken](), f.Child(typ, "Type")),

		f.Production(stmt, "Let", f.Term[tokens.LetToken](), f.Payload[tokens.IdentToken]("Name"), f.Optional(initializer, "Init")),
		f.Production(stmt, "If", f.Term[tokens.IfToken](), f.Child(expr, "Condition"),
			f.Term[tokens.LBraceToken](), body, f.Term[tokens.RBraceToken](), f.Optional(alternative, "Else")),
		f.Production(stmt, "Print", f.Term[tokens.PrintToken](), f.NonEmptyList(expr, "Values").DelimitedBy(comma, f.Term[tokens.BarToken]()).AllowTrailing()),
		f.Production(stmt, "Mark", f.Term[tokens.MarkToken](), f.NonEmptyList(label, "Labels")),
		f.Production(initializer, "InitializerNode", f.Term[tokens.AssignToken](), f.Child(expr, "Value")),
		f.Production(alternative, "AlternativeNode", f.Term[tokens.ElseToken](), f.Term[tokens.LBraceToken](), body, f.Term[tokens.RBraceToken]()),
		f.Production(label, "LabelNode", f.Payload[tokens.IdentToken]("Name")),

		f.Production(expr, "Number", f.Payload[tokens.IntToken]("Value")),
		f.Production(expr, "Variable", f.Payload[tokens.IdentToken]("Name")),
		f.Production(expr, "Tuple", f.Term[tokens.LParenToken](), f.NonEmptyList(expr, "Values").DelimitedBy(f.NonTerm(separator)), f.Term[tokens.RParenToken]()),
		f.Production(expr, "Cell", f.Term[tokens.LBracketToken](), f.Child(expr, "First"), f.Optional(rest, "Rest"), f.Term[tokens.RBracketToken]()),
		f.Production(rest, "RestNode", comma, f.Child(expr, "Value")),
		f.Production(separator, "CommaSeparator", comma),
		f.Production(separator, "SemicolonSeparator", semicolon),
	))
}
