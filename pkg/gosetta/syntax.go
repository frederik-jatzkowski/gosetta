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

type productionRule struct {
	head    NonTerminalSymbol
	variant string
	symbols []occurrence
}

func (syntaxFactory) Productions(rules ...productionRule) productionsBlock {
	return productionsBlock{rules: rules}
}

func (syntaxFactory) Production(sort NonTerminalSymbol, variant string, symbols ...occurrence) productionRule {
	return productionRule{head: sort, variant: variant, symbols: symbols}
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
