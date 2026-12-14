package lexgen

import (
	"encoding/binary"

	"github.com/frederik-jatzkowski/gosetta/internal/domain/lexgen/value"
)

func determinize(nfa []lexgenvalue.NFAState, starts []int) []lexgenvalue.State {
	initial := closure(nfa, starts)
	subsets := [][]int{nil, initial}
	dfa := make([]lexgenvalue.State, len(subsets))
	indices := map[string]int{subsetKey(initial): 1}
	for index := 1; index < len(subsets); index++ {
		subset := subsets[index]
		var targets [256][]int
		for _, position := range subset {
			state := nfa[position]
			if state.Accept != 0 && (dfa[index].Accept == 0 || state.Accept < dfa[index].Accept) {
				dfa[index].Accept = state.Accept
			}
			for char, matches := range state.Bytes {
				if matches {
					targets[char] = append(targets[char], position+1)
					if state.Repeat {
						targets[char] = append(targets[char], position)
					}
				}
			}
		}
		for char, positions := range targets {
			if len(positions) == 0 {
				continue
			}
			next := closure(nfa, positions)
			key := subsetKey(next)
			target, found := indices[key]
			if !found {
				target = len(subsets)
				indices[key] = target
				subsets = append(subsets, next)
				dfa = append(dfa, lexgenvalue.State{})
			}
			dfa[index].Next[char] = target
		}
	}
	return dfa
}

func closure(nfa []lexgenvalue.NFAState, positions []int) []int {
	members := make([]bool, len(nfa))
	for _, position := range positions {
		for !members[position] {
			members[position] = true
			if !nfa[position].Optional {
				break
			}
			position++
		}
	}
	closed := make([]int, 0, len(positions))
	for position, member := range members {
		if member {
			closed = append(closed, position)
		}
	}
	return closed
}

func subsetKey(subset []int) string {
	var encoded []byte
	for _, position := range subset {
		encoded = binary.AppendUvarint(encoded, uint64(position))
	}
	return string(encoded)
}
