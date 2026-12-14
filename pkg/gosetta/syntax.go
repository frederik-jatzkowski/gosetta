package gosetta

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/frederik-jatzkowski/gosetta/internal/application/emit"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/syntaxgen/value"
)

// SyntaxSpec declares an AST and grammar to be shared by AST and parser stages.
type SyntaxSpec struct {
	start  NonTerminalSymbol
	rules  []ProductionRule
	levels []precedenceLevel
	err    error
}

type precedenceLevel struct {
	right     bool
	terminals []terminalSymbol
}

// NewSyntaxSpec creates a grammar that can be shared by AST and parser stages.
func NewSyntaxSpec() *SyntaxSpec { return &SyntaxSpec{} }

// NonTerminalSymbol names a generated AST sort.
type NonTerminalSymbol struct{ name string }

// NonTerminal names an AST sort defined by its productions.
func NonTerminal(name string) NonTerminalSymbol { return NonTerminalSymbol{name: name} }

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

// ProductionHead is the left-hand side of a production.
type ProductionHead struct{ sort NonTerminalSymbol }

// From starts a rule for the given AST sort.
func From(sort NonTerminalSymbol) ProductionHead { return ProductionHead{sort: sort} }

// Produce begins the right-hand side. With no symbols it matches empty input.
func (h ProductionHead) Produce() *Production { return &Production{head: h.sort} }

// Production builds a production from left to right.
type Production struct {
	head    NonTerminalSymbol
	symbols []occurrence
}

type occurrence struct {
	nonterminal NonTerminalSymbol
	terminal    *terminalSymbol
	field       string
	bound       bool
}

// Term matches a token without binding an AST field.
func (p *Production) Term[T interface{ Kind() K }, K ~int]() *Production {
	term := terminalOf[T]()
	p.symbols = append(p.symbols, occurrence{terminal: &term})
	return p
}

// NonTerm matches an AST sort without binding an AST field.
func (p *Production) NonTerm(sort NonTerminalSymbol) *Production {
	p.symbols = append(p.symbols, occurrence{nonterminal: sort})
	return p
}

// Child matches a sort and binds its value to a payload field.
func (p *Production) Child(sort NonTerminalSymbol, field string) *Production {
	p.symbols = append(p.symbols, occurrence{nonterminal: sort, field: field, bound: true})
	return p
}

// Payload matches a token and binds its sole exported payload field.
func (p *Production) Payload[T interface{ Kind() K }, K ~int](field string) *Production {
	term := terminalOf[T]()
	p.symbols = append(p.symbols, occurrence{terminal: &term, field: field, bound: true})
	return p
}

// ProductionRule is a completed production that constructs an AST variant.
type ProductionRule struct {
	head    NonTerminalSymbol
	variant string
	symbols []occurrence
}

// As constructs the named variant from the bound fields.
func (p *Production) As(variant string) ProductionRule {
	return ProductionRule{head: p.head, variant: variant, symbols: slices.Clone(p.symbols)}
}

// Start selects the parser entry sort.
func (s *SyntaxSpec) Start(sort NonTerminalSymbol) *SyntaxSpec {
	s.start = sort
	return s
}

// Grammar adds completed productions in declaration order.
func (s *SyntaxSpec) Grammar(rules ...ProductionRule) *SyntaxSpec {
	s.rules = append(s.rules, rules...)
	return s
}

// Left declares a left-associative precedence level above earlier levels.
func (s *SyntaxSpec) Left[T interface{ Kind() K }, K ~int]() *SyntaxSpec {
	s.levels = append(s.levels, precedenceLevel{terminals: []terminalSymbol{terminalOf[T]()}})
	return s
}

// Right declares a right-associative precedence level above earlier levels.
func (s *SyntaxSpec) Right[T interface{ Kind() K }, K ~int]() *SyntaxSpec {
	s.levels = append(s.levels, precedenceLevel{right: true, terminals: []terminalSymbol{terminalOf[T]()}})
	return s
}

// SamePrecedence adds a token to the preceding precedence level.
func (s *SyntaxSpec) SamePrecedence[T interface{ Kind() K }, K ~int]() *SyntaxSpec {
	if len(s.levels) == 0 {
		s.err = fmt.Errorf("SamePrecedence requires a preceding Left or Right level")
		return s
	}
	level := &s.levels[len(s.levels)-1]
	level.terminals = append(level.terminals, terminalOf[T]())
	return s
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
	for _, rule := range s.rules {
		stmt := syntaxgenvalue.Statement{Left: rule.head.name, Variant: rule.variant}
		for position, symbol := range rule.symbols {
			field := syntaxgenvalue.Field{Name: symbol.field, Position: position}
			if symbol.terminal == nil {
				name := symbol.nonterminal.name
				if !sorts[name] {
					return g, fmt.Errorf("%s production refers to undefined nonterminal %q", rule.head.name, name)
				}
				stmt.Right = append(stmt.Right, name)
			} else {
				term := *symbol.terminal
				if err := term.validate(); err != nil {
					return g, err
				}
				name := term.terminal.Name
				if previous, exists := terminals[name]; exists {
					if previous != term.terminal {
						return g, fmt.Errorf("conflicting terminals named %q", name)
					}
				} else {
					terminals[name] = term.terminal
					g.Terminals = append(g.Terminals, term.terminal)
				}
				stmt.Right = append(stmt.Right, name)
				if symbol.bound {
					var err error
					field, err = term.payload(field)
					if err != nil {
						return g, err
					}
				}
			}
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

// AST returns the builder for the modeled AST package.
func (s *SyntaxSpec) AST() Builder { return syntaxBuilder{spec: s} }

// Parser returns the ordinary Go parser builder. astStage must be a direct dependency.
func (s *SyntaxSpec) Parser(astStage string) Builder {
	return syntaxBuilder{spec: s, astStage: astStage, parser: true}
}

type syntaxBuilder struct {
	spec     *SyntaxSpec
	astStage string
	parser   bool
}

func (b syntaxBuilder) Generate(ctx StageContext) ([]SourceFile, error) {
	grammar, err := b.spec.compileGrammar()
	if err != nil {
		return nil, err
	}
	app := emit.NewApp()
	grammar.Package, grammar.Import = ctx.Package, ctx.ImportPath
	if b.parser {
		ast, ok := ctx.Dependencies[b.astStage]
		if !ok {
			return nil, fmt.Errorf("parser requires AST stage %q as a direct dependency", b.astStage)
		}
		grammar.Package, grammar.Import = ast.Package, ast.ImportPath
		body, err := app.EmitParser(ctx.Package, grammar)
		if err != nil {
			return nil, err
		}
		return []SourceFile{{Filename: "parser_gen.go", Source: body}}, nil
	}
	body, err := app.EmitAst(grammar)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "ast_gen.go", Source: body}}, nil
}
