package lalr

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lalr/value"
)

// Service constructs deterministic LALR(1) parse tables.
type Service struct{}

// Compile builds the LR(0) automaton, propagates lookaheads, and resolves
// shift/reduce conflicts using the grammar's precedence declarations.
func (Service) Compile(g lalrvalue.Grammar) (lalrvalue.Table, error) {
	rules := append(slices.Clone(g.Rules), lalrvalue.Rule{Left: len(g.Names), Right: []int{g.Start}})
	byLeft := make([][]int, len(g.Names))
	for index, rule := range g.Rules {
		byLeft[rule.Left] = append(byLeft[rule.Left], index)
	}
	states, edges := automaton(g, rules, byLeft)
	first, nullable := firstSets(g, rules[:len(g.Rules)])
	look := make([]map[lalrvalue.Item][]bool, len(states))
	for state, items := range states {
		look[state] = make(map[lalrvalue.Item][]bool, len(items))
		for _, item := range items {
			look[state][item] = make([]bool, g.Terminals)
		}
	}
	look[0][lalrvalue.Item{Rule: len(g.Rules), Dot: 0}][0] = true
	for changed := true; changed; {
		changed = false
		for state, items := range states {
			for _, item := range items {
				rule := rules[item.Rule]
				if item.Dot == len(rule.Right) {
					continue
				}
				source := look[state][item]
				symbol := rule.Right[item.Dot]
				next := lalrvalue.Item{Rule: item.Rule, Dot: item.Dot + 1}
				changed = join(look[edges[state][symbol]][next], source) || changed
				if symbol < g.Terminals || !slices.Contains(source, true) {
					continue
				}
				for _, ruleIndex := range byLeft[symbol] {
					target := look[state][lalrvalue.Item{Rule: ruleIndex}]
					changed = propagate(target, rule.Right[item.Dot+1:], first, nullable, source) || changed
				}
			}
		}
	}
	table := lalrvalue.Table{Actions: make([][]int, len(states)), Gotos: make([][]int, len(states))}
	for state, items := range states {
		actions := make([]int, g.Terminals)
		gotos := make([]int, len(g.Names)-g.Terminals)
		for symbol, target := range edges[state] {
			if target < 0 {
				continue
			}
			if symbol < g.Terminals {
				actions[symbol] = target + 1
			} else {
				gotos[symbol-g.Terminals] = target + 1
			}
		}
		reductions := make([]int, g.Terminals)
		for _, item := range items {
			if item.Dot != len(rules[item.Rule].Right) {
				continue
			}
			for term, ok := range look[state][item] {
				if !ok {
					continue
				}
				reduce := -item.Rule - 2
				if item.Rule == len(g.Rules) {
					reduce = -1
				}
				if reductions[term] != 0 {
					return lalrvalue.Table{}, fmt.Errorf("state %d on %s: reduce/reduce or accept conflict", state, g.Names[term])
				}
				reductions[term] = reduce
			}
		}
		for term, reduce := range reductions {
			if reduce == 0 {
				continue
			}
			if actions[term] == 0 {
				actions[term] = reduce
				continue
			}
			if reduce == -1 {
				return lalrvalue.Table{}, fmt.Errorf("state %d on %s: shift/accept conflict", state, g.Names[term])
			}
			shiftPrec := g.Precedence[term]
			reducePrec := rulePrecedence(g, rules[-reduce-2])
			if shiftPrec.Level == 0 || reducePrec.Level == 0 {
				return lalrvalue.Table{}, fmt.Errorf("state %d on %s: unresolved shift/reduce conflict reducing %s", state, g.Names[term], g.Names[rules[-reduce-2].Left])
			}
			if reducePrec.Level > shiftPrec.Level || (reducePrec.Level == shiftPrec.Level && !shiftPrec.Right) {
				actions[term] = reduce
			}
		}
		table.Actions[state], table.Gotos[state] = actions, gotos
	}
	return table, nil
}

func rulePrecedence(g lalrvalue.Grammar, rule lalrvalue.Rule) lalrvalue.Precedence {
	if rule.Neutral {
		return lalrvalue.Precedence{}
	}
	for i := len(rule.Right) - 1; i >= 0; i-- {
		if rule.Right[i] < g.Terminals {
			return g.Precedence[rule.Right[i]]
		}
	}
	return lalrvalue.Precedence{}
}

func automaton(g lalrvalue.Grammar, rules []lalrvalue.Rule, byLeft [][]int) ([][]lalrvalue.Item, [][]int) {
	states := [][]lalrvalue.Item{closure([]lalrvalue.Item{{Rule: len(g.Rules)}}, g.Terminals, rules, byLeft)}
	index := map[string]int{itemKey(states[0]): 0}
	var edges [][]int
	for i := 0; i < len(states); i++ {
		items := states[i]
		transitions := make([]int, len(g.Names))
		for symbol := range transitions {
			transitions[symbol] = -1
		}
		targets := make([][]lalrvalue.Item, len(g.Names))
		for _, item := range items {
			rule := rules[item.Rule]
			if item.Dot < len(rule.Right) {
				symbol := rule.Right[item.Dot]
				targets[symbol] = append(targets[symbol], lalrvalue.Item{Rule: item.Rule, Dot: item.Dot + 1})
			}
		}
		for symbol, seed := range targets {
			if len(seed) == 0 {
				continue
			}
			next := closure(seed, g.Terminals, rules, byLeft)
			key := itemKey(next)
			target, ok := index[key]
			if !ok {
				target = len(states)
				index[key] = target
				states = append(states, next)
			}
			transitions[symbol] = target
		}
		edges = append(edges, transitions)
	}
	return states, edges
}

func closure(items []lalrvalue.Item, terminals int, rules []lalrvalue.Rule, byLeft [][]int) []lalrvalue.Item {
	seen := make(map[lalrvalue.Item]bool)
	for _, item := range items {
		seen[item] = true
	}
	for i := 0; i < len(items); i++ {
		item := items[i]
		right := rules[item.Rule].Right
		if item.Dot == len(right) || right[item.Dot] < terminals {
			continue
		}
		for _, rule := range byLeft[right[item.Dot]] {
			next := lalrvalue.Item{Rule: rule}
			if !seen[next] {
				items = append(items, next)
				seen[next] = true
			}
		}
	}
	slices.SortFunc(items, func(a, b lalrvalue.Item) int {
		if a.Rule != b.Rule {
			return a.Rule - b.Rule
		}
		return a.Dot - b.Dot
	})
	return items
}

func itemKey(items []lalrvalue.Item) string {
	var key strings.Builder
	for _, item := range items {
		key.WriteString(strconv.Itoa(item.Rule))
		key.WriteByte(':')
		key.WriteString(strconv.Itoa(item.Dot))
		key.WriteByte(';')
	}
	return key.String()
}

func firstSets(g lalrvalue.Grammar, rules []lalrvalue.Rule) ([][]bool, []bool) {
	first := make([][]bool, len(g.Names))
	nullable := make([]bool, len(g.Names))
	for i := range first {
		first[i] = make([]bool, g.Terminals)
		if i < g.Terminals {
			first[i][i] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, rule := range rules {
			prefixNullable := true
			for _, symbol := range rule.Right {
				changed = join(first[rule.Left], first[symbol]) || changed
				if !nullable[symbol] {
					prefixNullable = false
					break
				}
			}
			if prefixNullable && !nullable[rule.Left] {
				nullable[rule.Left] = true
				changed = true
			}
		}
	}
	return first, nullable
}

func propagate(target []bool, suffix []int, first [][]bool, nullable, source []bool) bool {
	changed := false
	for _, symbol := range suffix {
		changed = join(target, first[symbol]) || changed
		if !nullable[symbol] {
			return changed
		}
	}
	return join(target, source) || changed
}

func join(target, source []bool) bool {
	changed := false
	for i, present := range source {
		if present && !target[i] {
			target[i] = true
			changed = true
		}
	}
	return changed
}
