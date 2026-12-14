package lexgen

import (
	"fmt"
	"go/token"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

// Service constructs deterministic scanner tables.
type Service struct{}

// Compile validates the rules and constructs a DFA. The initial state is 1.
func (Service) Compile(rules []lexgenvalue.Rule) ([]lexgenvalue.State, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("a lexer requires at least one rule")
	}

	var states []lexgenvalue.NFAState
	starts := make([]int, 0, len(rules))
	names := make(map[string]bool)
	declarations := make(map[string]bool)
	for index, rule := range rules {
		if !token.IsIdentifier(rule.Name) || !token.IsExported(rule.Name) {
			return nil, fmt.Errorf("invalid token rule name %q: expected an exported identifier", rule.Name)
		}
		if names[rule.Name] {
			return nil, fmt.Errorf("duplicate token rule %q", rule.Name)
		}
		names[rule.Name] = true
		if !rule.Skip {
			for _, name := range []string{"TokenKind" + rule.Name, rule.Name + "Token"} {
				if declarations[name] {
					return nil, fmt.Errorf("token rule %s would redeclare %q", rule.Name, name)
				}
				declarations[name] = true
			}
		}
		if err := validatePayload(rule); err != nil {
			return nil, fmt.Errorf("token rule %s: %w", rule.Name, err)
		}
		atoms, err := parse(rule)
		if err != nil {
			return nil, fmt.Errorf("token rule %s: %w", rule.Name, err)
		}
		starts = append(starts, len(states))
		nullable := true
		for _, atom := range atoms {
			optional := atom.Quantifier == '?' || atom.Quantifier == '*'
			nullable = nullable && optional
			states = append(states, lexgenvalue.NFAState{
				Bytes:    atom.Bytes,
				Repeat:   atom.Quantifier == '+' || atom.Quantifier == '*',
				Optional: optional,
			})
		}
		if nullable {
			return nil, fmt.Errorf("token rule %s can match empty input", rule.Name)
		}
		states = append(states, lexgenvalue.NFAState{Accept: index + 1})
	}
	return determinize(states, starts), nil
}

func validatePayload(rule lexgenvalue.Rule) error {
	if rule.FieldType == "" {
		return nil
	}
	if rule.FieldType != "string" && rule.FieldType != "int64" {
		return fmt.Errorf("unknown payload type %q", rule.FieldType)
	}
	if !token.IsIdentifier(rule.Field) || !token.IsExported(rule.Field) || rule.Field == "Kind" {
		return fmt.Errorf("payload field %q must be an exported identifier other than Kind", rule.Field)
	}
	return nil
}
