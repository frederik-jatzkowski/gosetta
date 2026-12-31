//go:build gosetta

package gosetta

// TokenSpec builds the lexer for a Go package.
type TokenSpec struct{}

type tokenFactory struct{}
type tokenPayload struct{}
type tokenRule struct{}

// TokenFactory creates a factory for ordered lexer specifications.
func (SyntaxFactories) TokenFactory(compiler compilerBinding) tokenFactory { panic(notRun) }

func (tokenFactory) Spec(rules ...tokenRule) *TokenSpec { panic(notRun) }

func (tokenFactory) Pattern(name, pattern string, payload ...tokenPayload) tokenRule { panic(notRun) }

func (tokenFactory) Symbol(name, literal string) tokenRule { panic(notRun) }

func (tokenFactory) Skip(name, pattern string) tokenRule { panic(notRun) }

func (tokenFactory) String(field string) tokenPayload { panic(notRun) }
