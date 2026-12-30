package syntaxgen

import (
	"fmt"
	"go/token"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lalr"
	lalrvalue "github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/syntaxgen/value"
)

// Service validates grammar schemas and compiles parser tables.
type Service struct {
	lalr lalr.Service
}

// Compile resolves symbol names, validates production shapes, and lowers the grammar.
func (s Service) Compile(g syntaxgenvalue.Grammar) (syntaxgenvalue.Model, error) {
	if err := g.Validate(); err != nil {
		return syntaxgenvalue.Model{}, err
	}
	m := syntaxgenvalue.Model{Grammar: g, Variants: make(map[string][]syntaxgenvalue.Statement)}
	names := []string{"end of input"}
	ids := make(map[string]int)
	terminals := make(map[string]syntaxgenvalue.Terminal)
	kinds := make(map[int]bool)
	for _, term := range g.Terminals {
		if ids[term.Name] != 0 || kinds[term.Kind] {
			return m, fmt.Errorf("invalid or duplicate terminal %q with kind %d", term.Name, term.Kind)
		}
		if m.Lexer != "" && m.Lexer != term.Import {
			return m, fmt.Errorf("terminals must come from one lexer package")
		}
		m.Lexer = term.Import
		kinds[term.Kind] = true
		terminals[term.Name] = term
		ids[term.Name] = len(names)
		names = append(names, term.Name)
	}
	termCount := len(names)
	if termCount == 1 {
		return m, fmt.Errorf("syntax requires at least one terminal")
	}
	for _, sort := range g.Sorts {
		if ids[sort.Name] != 0 {
			return m, fmt.Errorf("invalid or duplicate sort %q", sort.Name)
		}
		ids[sort.Name] = len(names)
		names = append(names, sort.Name)
	}
	var helpers []helperRule
	for _, repetition := range g.Repetitions {
		for _, symbol := range append([]string{repetition.Element}, repetition.Delimiter...) {
			if ids[symbol] == 0 {
				return m, fmt.Errorf("%s refers to unknown symbol %q", repetition.Name(), symbol)
			}
		}
		if ids[repetition.Name()] != 0 {
			return m, fmt.Errorf("duplicate %s", repetition.Name())
		}
	}
	for _, repetition := range g.Repetitions {
		expanded := expand(repetition)
		if !repetition.Optional && ids[repetition.ItemsName()] != 0 {
			// Another form of the same list already defines the elements.
			expanded = expanded[:len(expanded)-2]
		}
		for _, rule := range expanded {
			if ids[rule.left] == 0 {
				ids[rule.left] = len(names)
				names = append(names, rule.left)
			}
		}
		helpers = append(helpers, expanded...)
	}
	if ids[g.Start] < termCount {
		return m, fmt.Errorf("start %q must be an AST sort", g.Start)
	}

	variants := make(map[string]bool)
	for _, statement := range g.Statements {
		rule := lalrvalue.Rule{Left: ids[statement.Left]}
		if rule.Left < termCount {
			return m, fmt.Errorf("unknown production sort %q", statement.Left)
		}
		for _, name := range statement.Right {
			if ids[name] == 0 {
				return m, fmt.Errorf("%s production refers to unknown symbol %q", statement.Left, name)
			}
			rule.Right = append(rule.Right, ids[name])
		}
		if err := validate(statement, ids, terminals, variants); err != nil {
			return m, fmt.Errorf("%s production: %w", statement.Left, err)
		}
		m.Variants[statement.Left] = append(m.Variants[statement.Left], statement)
		m.Rules = append(m.Rules, rule)
	}

	for _, helper := range helpers {
		rule := lalrvalue.Rule{Left: ids[helper.left], Neutral: true}
		for _, name := range helper.right {
			rule.Right = append(rule.Right, ids[name])
		}
		m.Rules = append(m.Rules, rule)
		m.Helpers = append(m.Helpers, helper.helper)
	}
	if err := checkDelimiters(g.Repetitions, m.Rules, ids); err != nil {
		return m, err
	}

	precedence := make(map[int]lalrvalue.Precedence)
	for level, group := range g.Precedence {
		for _, name := range group.Names {
			id := ids[name]
			if id == 0 || id >= termCount || precedence[id].Level != 0 {
				return m, fmt.Errorf("invalid or duplicate precedence terminal %q", name)
			}
			precedence[id] = lalrvalue.Precedence{Level: level + 1, Right: group.Right}
		}
	}
	table, err := s.lalr.Compile(lalrvalue.Grammar{Terminals: termCount, Names: names, Start: ids[g.Start], Rules: m.Rules, Precedence: precedence})
	m.Table = table
	return m, err
}

func validate(stmt syntaxgenvalue.Statement, ids map[string]int, terminals map[string]syntaxgenvalue.Terminal, variants map[string]bool) error {
	if !token.IsIdentifier(stmt.Variant) || !token.IsExported(stmt.Variant) ||
		ids[stmt.Variant] != 0 || stmt.Variant == "CompileError" || variants[stmt.Variant] {
		return fmt.Errorf("invalid or duplicate AST variant %q", stmt.Variant)
	}
	variants[stmt.Variant] = true
	fields := make(map[string]bool)
	for _, field := range stmt.Fields {
		if fields[field.Name] {
			return fmt.Errorf("invalid or duplicate field %q", field.Name)
		}
		fields[field.Name] = true
		if field.Name == "Span" || field.Name == "UseSpan" {
			return fmt.Errorf("field name %q is reserved for the generated source span", field.Name)
		}
		if field.Position < 0 || field.Position >= len(stmt.Right) {
			return fmt.Errorf("field %s refers to an invalid position", field.Name)
		}
		symbol := stmt.Right[field.Position]
		term, isTerminal := terminals[symbol]
		if field.TokenField != "" {
			if !isTerminal || term.Variant != field.TokenType || term.Import != field.TokenImport {
				return fmt.Errorf("field %s selects a different token type than %s", field.Name, symbol)
			}
		} else if isTerminal {
			return fmt.Errorf("field %s requires a payload binding for terminal %s", field.Name, symbol)
		}
	}
	return nil
}
