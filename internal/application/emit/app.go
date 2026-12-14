package emit

import (
	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/syntaxgen"
)

// App emits Go source for compiler stage specifications.
type App struct {
	lexer  lexgen.Service
	syntax syntaxgen.Service
}

func NewApp() App {
	return App{}
}
