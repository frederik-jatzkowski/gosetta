//go:build gosetta

package gosetta

import (
	"fmt"
	"github.com/frederik-jatzkowski/gosetta/internal/application/emit"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

// TokenSpec builds the lexer for a Go package.
type TokenSpec struct {
	specSource
	rules []lexgenvalue.Rule
	err   error
}

type tokenFactory struct{ compiler compilerBinding }

type tokenPayload struct{ field, kind string }

type tokenRule struct {
	rule lexgenvalue.Rule
	err  error
}

// TokenFactory creates a factory for ordered lexer specifications.
func (SyntaxFactories) TokenFactory(compiler compilerBinding) tokenFactory {
	return tokenFactory{compiler: compiler}
}

func (f tokenFactory) Spec(rules ...tokenRule) *TokenSpec {
	spec := &TokenSpec{specSource: captureSpecSource().withCompiler(f.compiler)}
	for _, rule := range rules {
		if spec.err == nil {
			spec.err = rule.err
		}
		spec.rules = append(spec.rules, rule.rule)
	}
	return spec
}

func (tokenFactory) Pattern(name, pattern string, payload ...tokenPayload) tokenRule {
	rule := tokenRule{rule: lexgenvalue.Rule{Name: name, Pattern: pattern}}
	switch len(payload) {
	case 0:
	case 1:
		rule.rule.Field, rule.rule.FieldType = payload[0].field, payload[0].kind
	default:
		rule.err = fmt.Errorf("token pattern %s accepts at most one payload", name)
	}
	return rule
}

func (tokenFactory) Symbol(name, literal string) tokenRule {
	return tokenRule{rule: lexgenvalue.Rule{Name: name, Pattern: literal, Literal: true}}
}

func (tokenFactory) Skip(name, pattern string) tokenRule {
	return tokenRule{rule: lexgenvalue.Rule{Name: name, Pattern: pattern, Skip: true}}
}

func (tokenFactory) String(field string) tokenPayload { return tokenPayload{field, "string"} }
func (tokenFactory) Int64(field string) tokenPayload  { return tokenPayload{field, "int64"} }

// Generate renders tokens_gen.go for a composer stage.
func (s *TokenSpec) render(ctx stageContext) ([]SourceFile, error) {
	if s.err != nil {
		return nil, s.err
	}
	source, err := emit.NewApp().EmitTokens(ctx.Package, s.rules)
	if err != nil {
		return nil, err
	}
	return []SourceFile{{Filename: "tokens_gen.go", Source: source}}, nil
}

// Generate writes the artifacts owned by this spec.
func (s *TokenSpec) Generate() error { return generateOwned(s) }
