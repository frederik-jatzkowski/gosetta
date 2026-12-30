package tokens

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/internal/diagnosticstest"

	"reflect"
	"strings"
	"testing"
)

func TestLexMiniCalc(t *testing.T) {
	src := []byte("let x: int = 10;\r\nlet y: int = x + 20;\n(y * 2)")
	want := []Token{
		LetToken{}, IdentToken{Name: "x"}, ColonToken{}, TypeIntToken{Name: "int"}, AssignToken{}, IntToken{Val: 10}, SemicolonToken{},
		LetToken{}, IdentToken{Name: "y"}, ColonToken{}, TypeIntToken{Name: "int"}, AssignToken{}, IdentToken{Name: "x"}, PlusToken{}, IntToken{Val: 20}, SemicolonToken{},
		LParenToken{}, IdentToken{Name: "y"}, StarToken{}, IntToken{Val: 2}, RParenToken{},
	}
	result := Lex(src)
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	found := tokensOf(result.Value().UnwrapOr(nil))
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("Lex() = %#v, want %#v", found, want)
	}
	if found[0].Kind() != TokenKindLet || found[1].Kind() != TokenKindIdent {
		t.Fatalf("unexpected kinds for %T and %T", found[0], found[1])
	}
}

func TestLexPrefersLongerIdentifiersAndThenEarlierKeywords(t *testing.T) {
	result := Lex([]byte("let letter int integer int1"))
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	found := tokensOf(result.Value().UnwrapOr(nil))
	want := []Token{LetToken{}, IdentToken{Name: "letter"}, TypeIntToken{Name: "int"}, IdentToken{Name: "integer"}, IdentToken{Name: "int1"}}
	if !reflect.DeepEqual(found, want) {
		t.Fatalf("Lex() = %#v, want %#v", found, want)
	}
}

func tokensOf(lexemes []Lexeme) []Token {
	var tokens []Token
	for _, lexeme := range lexemes {
		tokens = append(tokens, lexeme.Token)
	}
	return tokens
}

func TestLexSpans(t *testing.T) {
	const source = "  let\n x1:=  42"
	result := Lex([]byte(source))
	if result.IsErr() {
		t.Fatal(result.Error().UnwrapOr(build.Diagnostics{}))
	}
	var texts []string
	for _, lexeme := range result.Value().UnwrapOr(nil) {
		texts = append(texts, source[lexeme.Span.Start:lexeme.Span.End])
	}
	if want := []string{"let", "x1", ":", "=", "42"}; !reflect.DeepEqual(texts, want) {
		t.Fatalf("spans cover %q, want %q", texts, want)
	}
}

func TestLexErrors(t *testing.T) {
	for _, test := range []struct {
		source  string
		start   uint
		end     uint
		code    string
		message string
	}{
		{"let @", 4, 5, "lex.unexpected_byte", "unexpected byte '@'"},
		{"1 + 9223372036854775808", 4, 23, "lex.invalid_integer", ""},
	} {
		result := Lex([]byte(test.source))
		failure := diagnosticstest.First(result.Error().UnwrapOr(build.Diagnostics{}))
		if result.Value().IsSome() || !result.IsErr() || failure.Span.UnwrapOr(build.SourceSpan{}) != (build.SourceSpan{Start: test.start, End: test.end}) || failure.Code != test.code ||
			strings.HasPrefix(failure.Message, "byte ") || !strings.Contains(failure.Message, test.message) {
			t.Errorf("Lex(%q) = %#v, want %+v", test.source, failure, test)
		}
	}
	empty := Lex([]byte(" \n\t"))
	if empty.IsErr() || len(empty.Value().UnwrapOr(nil)) != 0 {
		t.Fatalf("Lex(whitespace) = %v", empty)
	}
}

func TestTokenKindText(t *testing.T) {
	text, err := TokenKindInt.MarshalText()
	if err != nil || string(text) != "Int" {
		t.Fatalf("MarshalText() = %q, %v", text, err)
	}
	var kind TokenKind
	if err := kind.UnmarshalText(text); err != nil || kind != TokenKindInt {
		t.Fatalf("UnmarshalText() = %v, kind = %v", err, kind)
	}
	if err := kind.UnmarshalText([]byte("Invalid")); err == nil || kind != TokenKindInt {
		t.Fatalf("UnmarshalText(Invalid) = %v, kind = %v", err, kind)
	}
}
