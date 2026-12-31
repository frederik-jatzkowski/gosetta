//go:build gosetta

package specs

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

type (
	FirstToken  struct{}
	SecondToken struct{}
	ThirdToken  struct{}
	ValueToken  struct{ Value string }
)

func (FirstToken) Kind() int  { return 1 }
func (SecondToken) Kind() int { return 2 }
func (ThirdToken) Kind() int  { return 3 }
func (ValueToken) Kind() int  { return 4 }

func Precedence() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	expr := f.NonTerminal("Expr")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "First", f.Term[FirstToken]()),
		f.Production(expr, "Second", f.Term[SecondToken]()),
		f.Production(expr, "Third", f.Term[ThirdToken]()),
	), f.Precedence(
		f.Left(f.Term[ThirdToken]()),
		f.Right(f.Term[FirstToken](), f.Term[SecondToken]()),
	))
}

// want "duplicate precedence"
func DuplicatePrecedence() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	expr := f.NonTerminal("Expr")
	return f.Spec(expr, f.Productions(
		f.Production(expr, "First", f.Term[FirstToken]()),
		f.Production(expr, "Second", f.Term[SecondToken]()),
	), f.Precedence(
		f.Right(f.Term[FirstToken](), f.Term[SecondToken]()),
		f.Left(f.Term[FirstToken]()),
	))
}

// want "at most one precedence block"
func SeveralPrecedenceBlocks() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	return f.Spec(f.NonTerminal("Expr"), f.Productions(), f.Precedence(), f.Precedence())
}

// Productions with a common prefix share the rules of equal lists.
func EqualLists() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	comma := f.Term[SecondToken]()
	return f.Spec(root, f.Productions(
		f.Production(root, "Plain", f.List(item, "Items").DelimitedBy(comma)),
		f.Production(root, "Ended", f.List(item, "Items").DelimitedBy(comma), f.Term[ThirdToken]()),
		f.Production(root, "Filled", f.Term[ValueToken](), f.NonEmptyList(item, "Items").DelimitedBy(comma).AllowTrailing()),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
	))
}

// want "Test.Items: a delimiter cannot bind field Value"
func BoundDelimiter() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items").DelimitedBy(f.Payload[ValueToken]("Value"))),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "list of Item delimited by Empty: the delimiter can match empty input"
func EmptyDelimiter() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items").DelimitedBy(f.NonTerm(f.NonTerminal("Empty")))),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want `undefined nonterminal "Missing"`
func UndefinedElement() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(f.NonTerminal("Missing"), "Items")),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want `undefined nonterminal "Missing"`
func UndefinedDelimiter() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items").DelimitedBy(f.NonTerm(f.NonTerminal("Missing")))),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "list of Item"
func ListBeforeItsElement() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items"), f.Child(item, "Last")),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "conflict"
func TrailingDelimiterBeforeSameToken() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items").DelimitedBy(f.Term[SecondToken]()).AllowTrailing(), f.Term[SecondToken]()),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "optional Item"
func OptionalBeforeSameSort() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.Optional(item, "Maybe"), f.Child(item, "Last")),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "Items"
func DuplicateListField() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	root, item := f.NonTerminal("Root"), f.NonTerminal("Item")
	return f.Spec(root, f.Productions(
		f.Production(root, "Test", f.List(item, "Items"), f.Term[SecondToken](), f.Optional(item, "Items")),
		f.Production(item, "ItemNode", f.Term[FirstToken]()),
		f.Production(f.NonTerminal("Empty"), "EmptyNode"),
	))
}

// want "must be an AST sort"
func MissingStart() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	return f.Spec(f.NonTerminal(""), f.Productions(f.Production(f.NonTerminal("Program"), "ProgramNode", f.Term[FirstToken]())))
}

// want "absent from the grammar"
func UnusedPrecedence() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Term[FirstToken]())), f.Precedence(f.Left(f.Term[ValueToken]())))
}

type ComputedToken struct{}

func (ComputedToken) Kind() int { return kind() }

func kind() int { return 5 }

// want "method Kind must return a constant"
func ComputedKind() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Term[ComputedToken]())))
}

// want "undefined nonterminal"
func UndefinedNonterminal() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Term[FirstToken](), f.NonTerm(f.NonTerminal("Missing")))))
}

// want "exactly one exported"
func PayloadOfMarker() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Payload[FirstToken]("Value"))))
}

// want "duplicate field"
func DuplicateBinding() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Payload[ValueToken]("Value"), f.Payload[ValueToken]("Value"))))
}

// want "reserved for the generated source span"
func ReservedSpanPayload() *gosetta.SyntaxSpec {
	f := gosetta.Syntax().SyntaxFactory(nil)
	program := f.NonTerminal("Program")
	return f.Spec(program, f.Productions(f.Production(program, "ProgramNode", f.Payload[ValueToken]("Span"))))
}
