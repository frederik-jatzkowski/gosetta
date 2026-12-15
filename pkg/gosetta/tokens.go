package gosetta

import (
	"github.com/frederik-jatzkowski/gosetta/internal/application/emit"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

// TokenSpec builds the lexer for a Go package.
type TokenSpec struct {
	rules []lexgenvalue.Rule
}

// NewTokenSpec starts a lexer specification.
func NewTokenSpec() *TokenSpec {
	return &TokenSpec{}
}

type PatternRule struct {
	spec *TokenSpec
	rule lexgenvalue.Rule
}

type PatternEnd struct{ pattern PatternRule }

// Pattern opens a named token pattern.
func (s *TokenSpec) Pattern(name, pattern string) PatternRule {
	return PatternRule{s, lexgenvalue.Rule{Name: name, Pattern: pattern}}
}

func (p PatternRule) EndPattern() *TokenSpec {
	p.spec.rules = append(p.spec.rules, p.rule)
	return p.spec
}

func (p PatternEnd) EndPattern() *TokenSpec { return p.pattern.EndPattern() }

// Symbol adds a token that matches an exact string.
func (s *TokenSpec) Symbol(name, literal string) *TokenSpec {
	s.rules = append(s.rules, lexgenvalue.Rule{Name: name, Pattern: literal, Literal: true})
	return s
}

// Skip adds a pattern that consumes input without emitting a token.
func (s *TokenSpec) Skip(name, pattern string) *TokenSpec {
	s.rules = append(s.rules, lexgenvalue.Rule{Name: name, Pattern: pattern, Skip: true})
	return s
}

// String binds the matched text.
func (p PatternRule) String(field string) PatternEnd {
	p.rule.Field, p.rule.FieldType = field, "string"
	return PatternEnd{p}
}

// Int64 binds the matched base-ten integer.
func (p PatternRule) Int64(field string) PatternEnd {
	p.rule.Field, p.rule.FieldType = field, "int64"
	return PatternEnd{p}
}

// Generate renders tokens_gen.go for a composer stage.
func (s *TokenSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	source, err := emit.NewApp().EmitTokens(ctx.Package, s.rules)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "tokens_gen.go", Source: source}}, nil
}
