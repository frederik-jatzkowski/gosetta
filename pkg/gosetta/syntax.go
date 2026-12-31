//go:build gosetta

package gosetta

// SyntaxSpec declares an AST and grammar to be shared by AST and parser stages.
type SyntaxSpec struct{}

func (*SyntaxSpec) treeSpec()        {}
func (*SyntaxSpec) compilerBinding() {}

// ParserSpec describes the parser generated alongside a syntax specification.
type ParserSpec struct{}

func (*ParserSpec) pipelineStep() {}

type syntaxFactory struct{}
type productionsBlock struct{}
type precedenceBlock struct{}
type precedenceLevel struct{}
type productionRule struct{}

type NonTerminalSymbol struct{}

// productionSymbol is one symbol in a production: an occurrence, a list or an
// optional part.
type productionSymbol interface{ productionSymbol() }

type (
	occurrence     struct{}
	optionalSymbol struct{}
	listSymbol     struct{}
	delimitedList  struct{}
	trailingList   struct{}
)

func (occurrence) productionSymbol()     {}
func (optionalSymbol) productionSymbol() {}
func (listSymbol) productionSymbol()     {}
func (delimitedList) productionSymbol()  {}
func (trailingList) productionSymbol()   {}

// SyntaxFactory creates a factory for syntax specs and their AST and parser builders.
func (SyntaxFactories) SyntaxFactory(compiler compilerBinding) syntaxFactory { panic(notRun) }

func (syntaxFactory) Spec(start NonTerminalSymbol, productions productionsBlock, precedence ...precedenceBlock) *SyntaxSpec {
	panic(notRun)
}

func (syntaxFactory) NonTerminal(name string) NonTerminalSymbol { panic(notRun) }

func (syntaxFactory) Productions(rules ...productionRule) productionsBlock { panic(notRun) }

func (syntaxFactory) Production(sort NonTerminalSymbol, variant string, symbols ...productionSymbol) productionRule {
	panic(notRun)
}

func (syntaxFactory) Term[T interface{ Kind() K }, K ~int]() occurrence { panic(notRun) }

func (syntaxFactory) NonTerm(sort NonTerminalSymbol) occurrence { panic(notRun) }

func (syntaxFactory) Child(sort NonTerminalSymbol, field string) occurrence { panic(notRun) }

// Optional binds a sort that may be absent as a lean.Option.
func (syntaxFactory) Optional(sort NonTerminalSymbol, field string) optionalSymbol { panic(notRun) }

// List binds any number of adjacent elements as a lean.List in source order.
func (syntaxFactory) List(sort NonTerminalSymbol, field string) listSymbol { panic(notRun) }

// NonEmptyList is a List with at least one element.
func (syntaxFactory) NonEmptyList(sort NonTerminalSymbol, field string) listSymbol { panic(notRun) }

// DelimitedBy requires a sequence of unbound symbols between two elements. A
// delimiter after the last element is a syntax error.
func (listSymbol) DelimitedBy(first occurrence, rest ...occurrence) delimitedList { panic(notRun) }

// AllowTrailing accepts a delimiter after the last element.
func (delimitedList) AllowTrailing() trailingList { panic(notRun) }

// RequireTrailing requires a delimiter after every element. An empty list has
// no delimiter.
func (delimitedList) RequireTrailing() trailingList { panic(notRun) }

func (syntaxFactory) Payload[T interface{ Kind() K }, K ~int](field string) occurrence {
	panic(notRun)
}

func (syntaxFactory) Precedence(levels ...precedenceLevel) precedenceBlock { panic(notRun) }

func (syntaxFactory) Left(term occurrence, sameLevel ...occurrence) precedenceLevel { panic(notRun) }

func (syntaxFactory) Right(term occurrence, sameLevel ...occurrence) precedenceLevel { panic(notRun) }

// Parser declares a parser for the AST produced by the syntax spec.
func (syntaxFactory) Parser(s *SyntaxSpec) *ParserSpec { panic(notRun) }
