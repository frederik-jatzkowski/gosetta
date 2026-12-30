//go:build gosetta

package gosetta

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/application/emit"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/syntaxgen/value"
)

// SyntaxSpec declares an AST and grammar to be shared by AST and parser stages.
type SyntaxSpec struct {
	specSource
	start  NonTerminalSymbol
	rules  []productionRule
	levels []precedenceLevel
	err    error
}

type precedenceLevel struct {
	right     bool
	terminals []terminalSymbol
}

type syntaxFactory struct{ compiler compilerBinding }
type productionsBlock struct{ rules []productionRule }
type precedenceBlock struct{ levels []precedenceLevel }

// SyntaxFactory creates a factory for syntax specs and their AST and parser builders.
func (SyntaxFactories) SyntaxFactory(compiler compilerBinding) syntaxFactory {
	return syntaxFactory{compiler: compiler}
}

func (f syntaxFactory) Spec(start NonTerminalSymbol, productions productionsBlock, precedence ...precedenceBlock) *SyntaxSpec {
	spec := &SyntaxSpec{specSource: captureSpecSource().withCompiler(f.compiler), start: start, rules: productions.rules}
	switch len(precedence) {
	case 0:
	case 1:
		spec.levels = precedence[0].levels
	default:
		spec.err = fmt.Errorf("syntax accepts at most one precedence block")
	}
	return spec
}

type NonTerminalSymbol struct{ name string }

func (syntaxFactory) NonTerminal(name string) NonTerminalSymbol {
	return NonTerminalSymbol{name: name}
}

type terminalSymbol struct {
	terminal syntaxgenvalue.Terminal
	typ      reflect.Type
	err      error
}

func terminalOf[T interface{ Kind() K }, K ~int]() terminalSymbol {
	typ := reflect.TypeFor[T]()
	if typ.Kind() != reflect.Struct || typ.Name() == "" || typ.PkgPath() == "" {
		return terminalSymbol{err: fmt.Errorf("terminal requires a named token value struct, got %s", typ)}
	}
	var zero T
	return terminalSymbol{
		terminal: syntaxgenvalue.Terminal{Name: typ.Name(), Kind: int(zero.Kind()), Variant: typ.Name(), Import: typ.PkgPath()},
		typ:      typ,
	}
}

type occurrence struct {
	nonterminal NonTerminalSymbol
	terminal    *terminalSymbol
	field       string
	bound       bool
}

// productionSymbol is one symbol in a production: an occurrence, a list or an
// optional part.
type productionSymbol interface{ part() productionPart }

// productionPart is an occurrence, or a repetition of one.
type productionPart struct {
	occurrence
	repetition *syntaxgenvalue.Repetition
	delimiter  []occurrence
}

func (o occurrence) part() productionPart { return productionPart{occurrence: o} }

type productionRule struct {
	head    NonTerminalSymbol
	variant string
	symbols []productionPart
}

func (syntaxFactory) Productions(rules ...productionRule) productionsBlock {
	return productionsBlock{rules: rules}
}

func (syntaxFactory) Production(sort NonTerminalSymbol, variant string, symbols ...productionSymbol) productionRule {
	rule := productionRule{head: sort, variant: variant}
	for _, symbol := range symbols {
		rule.symbols = append(rule.symbols, symbol.part())
	}
	return rule
}

func (syntaxFactory) Term[T interface{ Kind() K }, K ~int]() occurrence {
	term := terminalOf[T]()
	return occurrence{terminal: &term}
}

func (syntaxFactory) NonTerm(sort NonTerminalSymbol) occurrence {
	return occurrence{nonterminal: sort}
}

func (syntaxFactory) Child(sort NonTerminalSymbol, field string) occurrence {
	return occurrence{nonterminal: sort, field: field, bound: true}
}

type optionalSymbol struct{ productionPart }

func (o optionalSymbol) part() productionPart { return o.productionPart }

// Optional binds a sort that may be absent as a lean.Option.
func (syntaxFactory) Optional(sort NonTerminalSymbol, field string) optionalSymbol {
	return optionalSymbol{repeated(sort, field, syntaxgenvalue.Repetition{Optional: true})}
}

type (
	listSymbol    struct{ productionPart }
	delimitedList struct{ productionPart }
	trailingList  struct{ productionPart }
)

func (l listSymbol) part() productionPart    { return l.productionPart }
func (l delimitedList) part() productionPart { return l.productionPart }
func (l trailingList) part() productionPart  { return l.productionPart }

// List binds any number of adjacent elements as a lean.List in source order.
func (syntaxFactory) List(sort NonTerminalSymbol, field string) listSymbol {
	return listSymbol{repeated(sort, field, syntaxgenvalue.Repetition{})}
}

// NonEmptyList is a List with at least one element.
func (syntaxFactory) NonEmptyList(sort NonTerminalSymbol, field string) listSymbol {
	return listSymbol{repeated(sort, field, syntaxgenvalue.Repetition{NonEmpty: true})}
}

// DelimitedBy requires a sequence of unbound symbols between two elements. A
// delimiter after the last element is a syntax error.
func (l listSymbol) DelimitedBy(first occurrence, rest ...occurrence) delimitedList {
	l.delimiter = append([]occurrence{first}, rest...)
	return delimitedList(l)
}

// AllowTrailing accepts a delimiter after the last element.
func (l delimitedList) AllowTrailing() trailingList {
	return trailingList{l.trailing(syntaxgenvalue.AllowTrailing)}
}

// RequireTrailing requires a delimiter after every element. An empty list has
// no delimiter.
func (l delimitedList) RequireTrailing() trailingList {
	return trailingList{l.trailing(syntaxgenvalue.RequireTrailing)}
}

func repeated(sort NonTerminalSymbol, field string, repetition syntaxgenvalue.Repetition) productionPart {
	repetition.Element = sort.name
	return productionPart{occurrence: occurrence{nonterminal: sort, field: field, bound: true}, repetition: &repetition}
}

func (p productionPart) trailing(trailing syntaxgenvalue.Trailing) productionPart {
	repetition := *p.repetition
	repetition.Trailing = trailing
	p.repetition = &repetition
	return p
}

func (syntaxFactory) Payload[T interface{ Kind() K }, K ~int](field string) occurrence {
	term := terminalOf[T]()
	return occurrence{terminal: &term, field: field, bound: true}
}

func (syntaxFactory) Precedence(levels ...precedenceLevel) precedenceBlock {
	return precedenceBlock{levels: levels}
}

func (syntaxFactory) Left(term occurrence, sameLevel ...occurrence) precedenceLevel {
	return makePrecedence(false, term, sameLevel)
}

func (syntaxFactory) Right(term occurrence, sameLevel ...occurrence) precedenceLevel {
	return makePrecedence(true, term, sameLevel)
}

func makePrecedence(right bool, term occurrence, sameLevel []occurrence) precedenceLevel {
	level := precedenceLevel{right: right}
	for _, symbol := range append([]occurrence{term}, sameLevel...) {
		if symbol.terminal == nil || symbol.bound {
			level.terminals = append(level.terminals, terminalSymbol{err: fmt.Errorf("precedence requires an unbound token")})
			continue
		}
		level.terminals = append(level.terminals, *symbol.terminal)
	}
	return level
}

func (s *SyntaxSpec) compileGrammar() (syntaxgenvalue.Grammar, error) {
	g := syntaxgenvalue.Grammar{Start: s.start.name}
	if s.err != nil {
		return g, s.err
	}
	sorts := make(map[string]bool)
	terminals := make(map[string]syntaxgenvalue.Terminal)
	for _, rule := range s.rules {
		if !sorts[rule.head.name] {
			sorts[rule.head.name] = true
			g.Sorts = append(g.Sorts, syntaxgenvalue.Sort{Name: rule.head.name})
		}
	}
	// resolve registers the symbol of an occurrence and returns its name.
	resolve := func(head string, symbol occurrence) (string, error) {
		if symbol.terminal == nil {
			name := symbol.nonterminal.name
			if !sorts[name] {
				return "", fmt.Errorf("%s production refers to undefined nonterminal %q", head, name)
			}
			return name, nil
		}
		term := *symbol.terminal
		if err := term.validate(); err != nil {
			return "", err
		}
		name := term.terminal.Name
		if previous, exists := terminals[name]; exists {
			if previous != term.terminal {
				return "", fmt.Errorf("conflicting terminals named %q", name)
			}
			return name, nil
		}
		terminals[name] = term.terminal
		g.Terminals = append(g.Terminals, term.terminal)
		return name, nil
	}
	repetitions := make(map[string]bool)
	for _, rule := range s.rules {
		stmt := syntaxgenvalue.Statement{Left: rule.head.name, Variant: rule.variant}
		for position, symbol := range rule.symbols {
			field := syntaxgenvalue.Field{Name: symbol.field, Position: position}
			name, err := resolve(rule.head.name, symbol.occurrence)
			if err != nil {
				return g, err
			}
			switch {
			case symbol.repetition != nil:
				repetition := *symbol.repetition
				for _, delimiter := range symbol.delimiter {
					if delimiter.bound {
						return g, fmt.Errorf("%s.%s: a delimiter cannot bind field %s", rule.variant, symbol.field, delimiter.field)
					}
					part, err := resolve(rule.head.name, delimiter)
					if err != nil {
						return g, err
					}
					repetition.Delimiter = append(repetition.Delimiter, part)
				}
				field.Sort, field.List, field.Optional = name, !repetition.Optional, repetition.Optional
				name = repetition.Name()
				if !repetitions[name] {
					repetitions[name] = true
					g.Repetitions = append(g.Repetitions, repetition)
				}
			case symbol.terminal == nil:
				field.Sort = name
			case symbol.bound:
				if field, err = symbol.terminal.payload(field); err != nil {
					return g, err
				}
			}
			stmt.Right = append(stmt.Right, name)
			if symbol.bound {
				stmt.Fields = append(stmt.Fields, field)
			}
		}
		g.Statements = append(g.Statements, stmt)
	}
	for _, level := range s.levels {
		group := syntaxgenvalue.Precedence{Right: level.right}
		for _, term := range level.terminals {
			if err := term.validate(); err != nil {
				return g, err
			}
			if terminals[term.terminal.Name] != term.terminal {
				return g, fmt.Errorf("precedence terminal %q is absent from the grammar", term.terminal.Name)
			}
			group.Names = append(group.Names, term.terminal.Name)
		}
		g.Precedence = append(g.Precedence, group)
	}
	return g, nil
}

func (t terminalSymbol) validate() error {
	if t.err != nil {
		return t.err
	}
	return t.terminal.Validate()
}

func (t terminalSymbol) payload(field syntaxgenvalue.Field) (syntaxgenvalue.Field, error) {
	for i := 0; i < t.typ.NumField(); i++ {
		member := t.typ.Field(i)
		if !member.IsExported() {
			continue
		}
		if field.TokenField != "" {
			field.TokenField = ""
			break
		}
		field.TokenField, field.ValueType = member.Name, member.Type.Name()
		if member.Type != reflect.TypeFor[string]() && member.Type != reflect.TypeFor[int64]() && member.Type != reflect.TypeFor[bool]() {
			field.TokenField = ""
			break
		}
	}
	if field.TokenField == "" {
		return field, fmt.Errorf("token %s must have exactly one exported string, int64 or bool payload field", t.terminal.Name)
	}
	field.TokenType, field.TokenImport = t.terminal.Variant, t.terminal.Import
	return field, nil
}

// Parser declares a parser for the AST produced by the syntax spec.
func (syntaxFactory) Parser(s *SyntaxSpec) *ParserSpec {
	return &ParserSpec{syntaxBuilder{specSource: captureSpecSource().withCompiler(s), spec: s, parser: true}}
}

// ParserSpec describes the parser generated alongside a syntax specification.
type ParserSpec struct{ syntaxBuilder }

type syntaxBuilder struct {
	specSource
	spec   *SyntaxSpec
	parser bool
}

// Generate writes the AST artifacts owned by this syntax spec.
func (s *SyntaxSpec) Generate() error {
	return generateOwned(syntaxBuilder{specSource: s.specSource, spec: s})
}

func (b syntaxBuilder) Generate() error { return generateOwned(b) }

func (b syntaxBuilder) render(ctx stageContext) ([]SourceFile, error) {
	return b.generate(ctx, nil)
}

func (b syntaxBuilder) generate(ctx stageContext, model *leanPassModel) ([]SourceFile, error) {
	grammar, err := b.spec.compileGrammar()
	if err != nil {
		return nil, err
	}
	app := emit.NewApp()
	grammar.Package, grammar.Import = ctx.Package, ctx.ImportPath
	if b.parser {
		ast, ok := ctx.Dependencies["syntax"]
		if !ok {
			return nil, fmt.Errorf("parser requires its syntax spec as a direct dependency")
		}
		grammar.Package, grammar.Import = ast.Package, ast.ImportPath
		body, err := app.EmitParser(ctx.Package, grammar)
		if err != nil {
			return nil, err
		}
		files := []SourceFile{{Filename: "parser_gen.go", Source: body}}
		if model != nil {
			assume := "//golean:assume diagnosticStage : ∀ input, " + model.namespace() + ".Allows (Parse input)\n"
			files[0].Source = strings.Replace(body, "func Parse(", assume+"func Parse(", 1)
			files = append(files, model.parser(ast, grammar.Start))
		}
		return files, nil
	}
	body, err := app.EmitAst(grammar)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "ast_gen.go", Source: body}}, nil
}
