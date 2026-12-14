package gosetta

import (
	"fmt"

	"github.com/frederik-jatzkowski/gosetta/internal/application/emit"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

// TokenSpec builds the lexer for a Go package.
type TokenSpec struct {
	rules []lexgenvalue.Rule
	err   error
}

// NewTokenSpec starts a lexer specification.
func NewTokenSpec() *TokenSpec {
	return &TokenSpec{}
}

// Pattern adds a named pattern with no payload by default.
func (s *TokenSpec) Pattern(name, pattern string) *TokenSpec {
	s.rules = append(s.rules, lexgenvalue.Rule{Name: name, Pattern: pattern})
	return s
}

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

// String gives the preceding Pattern a string field containing the matched text.
func (s *TokenSpec) String(field string) *TokenSpec {
	return s.payload(field, "string")
}

// Int64 gives the preceding Pattern an int64 field parsed in base ten.
func (s *TokenSpec) Int64(field string) *TokenSpec {
	return s.payload(field, "int64")
}

func (s *TokenSpec) payload(field, fieldType string) *TokenSpec {
	if s.err != nil {
		return s
	}
	if len(s.rules) == 0 {
		s.err = fmt.Errorf("a payload must follow Pattern")
		return s
	}
	last := &s.rules[len(s.rules)-1]
	if last.Literal || last.Skip || last.FieldType != "" {
		s.err = fmt.Errorf("rule %s: a payload must follow Pattern and may only be set once", last.Name)
		return s
	}
	last.Field, last.FieldType = field, fieldType
	return s
}

// Generate renders tokens_gen.go for a composer stage.
func (s *TokenSpec) Generate(ctx StageContext) ([]SourceFile, error) {
	if s.err != nil {
		return nil, s.err
	}
	source, err := emit.NewApp().EmitTokens(ctx.Package, s.rules)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "tokens_gen.go", Source: source}}, nil
}
