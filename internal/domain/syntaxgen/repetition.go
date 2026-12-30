package syntaxgen

import (
	"fmt"

	lalrvalue "github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"
	"github.com/frederik-jatzkowski/gosetta/internal/domain/syntaxgen/value"
)

type helperRule struct {
	left   string
	right  []string
	helper syntaxgenvalue.Helper
}

// expand returns the rules of a repetition. Lists are left recursive, so the
// parser stack does not grow with the list.
func expand(r syntaxgenvalue.Repetition) []helperRule {
	name, items := r.Name(), r.ItemsName()
	rule := func(left string, kind syntaxgenvalue.HelperKind, position int, right ...string) helperRule {
		return helperRule{left: left, right: right, helper: syntaxgenvalue.Helper{Kind: kind, Element: r.Element, Position: position}}
	}
	join := func(first string, rest ...string) []string { return append([]string{first}, rest...) }
	if r.Optional {
		return []helperRule{
			rule(name, syntaxgenvalue.NoPart, 0),
			rule(name, syntaxgenvalue.SomePart, 0, r.Element),
		}
	}
	var rules []helperRule
	if !r.NonEmpty {
		rules = append(rules, rule(name, syntaxgenvalue.EmptyList, 0))
	}
	rules = append(rules, rule(name, syntaxgenvalue.FinishList, 0, items))
	if r.Trailing == syntaxgenvalue.AllowTrailing {
		rules = append(rules, rule(name, syntaxgenvalue.FinishList, 0, join(items, r.Delimiter...)...))
	}
	if r.Trailing == syntaxgenvalue.RequireTrailing {
		terminated := join(r.Element, r.Delimiter...)
		return append(rules,
			rule(items, syntaxgenvalue.FirstItem, 0, terminated...),
			rule(items, syntaxgenvalue.NextItem, 1, join(items, terminated...)...))
	}
	return append(rules,
		rule(items, syntaxgenvalue.FirstItem, 0, r.Element),
		rule(items, syntaxgenvalue.NextItem, len(r.Delimiter)+1, append(join(items, r.Delimiter...), r.Element)...))
}

// checkDelimiters rejects delimiters that can match empty input, since the
// parser could not tell where an element ends.
func checkDelimiters(repetitions []syntaxgenvalue.Repetition, rules []lalrvalue.Rule, ids map[string]int) error {
	nullable := map[int]bool{}
	empty := func(symbols []int) bool {
		for _, symbol := range symbols {
			if !nullable[symbol] {
				return false
			}
		}
		return true
	}
	for changed := true; changed; {
		changed = false
		for _, rule := range rules {
			if !nullable[rule.Left] && empty(rule.Right) {
				nullable[rule.Left], changed = true, true
			}
		}
	}
	for _, r := range repetitions {
		if len(r.Delimiter) == 0 {
			continue
		}
		symbols := make([]int, len(r.Delimiter))
		for i, name := range r.Delimiter {
			symbols[i] = ids[name]
		}
		if empty(symbols) {
			return fmt.Errorf("%s: the delimiter can match empty input", r.Name())
		}
	}
	return nil
}
