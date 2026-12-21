package sap1

import "maps"

func readsData(op opcode) bool {
	return op == loadMemory || op == add || op == sub
}

func usesData(op opcode) bool {
	return op == store || readsData(op)
}

type slotSet map[slot]bool

func liveAfter(end terminator, liveIn map[label]slotSet) slotSet {
	live := make(slotSet)
	for _, target := range successors(end) {
		maps.Copy(live, liveIn[target])
	}
	return live
}

func transfer(inst instruction, live slotSet) {
	if inst.op == store {
		delete(live, inst.data)
	} else if readsData(inst.op) {
		live[inst.data] = true
	}
}

func findLiveIn(p *Program) map[label]slotSet {
	liveIn := make(map[label]slotSet, len(p.blocks))
	for {
		changed := false
		for i := len(p.blocks) - 1; i >= 0; i-- {
			block := p.blocks[i]
			live := liveAfter(block.end, liveIn)
			for j := len(block.code) - 1; j >= 0; j-- {
				transfer(block.code[j], live)
			}
			if !maps.Equal(live, liveIn[block.label]) {
				liveIn[block.label] = live
				changed = true
			}
		}
		if !changed {
			return liveIn
		}
	}
}

func optimizeStorage(p *Program, readOnly slotSet) {
	liveIn := findLiveIn(p)
	conflicts := make([]slotSet, len(p.data))
	used := make(slotSet)
	addConflicts := func(addr slot, live slotSet) {
		for other := range live {
			if addr == other || readOnly[addr] || readOnly[other] {
				continue
			}
			if conflicts[addr] == nil {
				conflicts[addr] = make(slotSet)
			}
			if conflicts[other] == nil {
				conflicts[other] = make(slotSet)
			}
			conflicts[addr][other] = true
			conflicts[other][addr] = true
		}
	}

	entryLive := liveIn[p.blocks[0].label]
	for addr := range entryLive {
		addConflicts(addr, entryLive)
	}
	for i := range p.blocks {
		block := &p.blocks[i]
		live := liveAfter(block.end, liveIn)
		write := len(block.code)
		for j := len(block.code) - 1; j >= 0; j-- {
			inst := block.code[j]
			if inst.op == store {
				if !live[inst.data] {
					continue
				}
				addConflicts(inst.data, live)
			}
			transfer(inst, live)
			if usesData(inst.op) {
				used[inst.data] = true
			}
			write--
			block.code[write] = inst
		}
		block.code = block.code[write:]
	}

	// Each color is represented by one of its original slots. Prefer its
	// entry-live member for the initial byte when the color has one.
	var colors []slot
	aliases := make([]slot, len(p.data))
	for i := range p.data {
		addr := slot(i)
		aliases[i] = addr
		if !used[addr] || readOnly[addr] {
			continue
		}
		unavailable := make(slotSet)
		for other := range conflicts[addr] {
			if other < addr {
				unavailable[aliases[other]] = true
			}
		}
		for _, color := range colors {
			if !unavailable[color] {
				aliases[addr] = color
				break
			}
		}
		if aliases[addr] == addr {
			colors = append(colors, addr)
		}
		if entryLive[addr] {
			p.data[aliases[addr]] = p.data[addr]
		}
	}
	compactData(p, aliases)
}

func compactData(p *Program, aliases []slot) {
	used := make(slotSet)
	for i := range p.blocks {
		for j := range p.blocks[i].code {
			inst := &p.blocks[i].code[j]
			if usesData(inst.op) {
				if aliases != nil {
					inst.data = aliases[inst.data]
				}
				used[inst.data] = true
			}
		}
	}
	var data []uint8
	addresses := make(map[slot]slot, len(used))
	for i, value := range p.data {
		if used[slot(i)] {
			addresses[slot(i)] = slot(len(data))
			data = append(data, value)
		}
	}
	for i := range p.blocks {
		for j := range p.blocks[i].code {
			inst := &p.blocks[i].code[j]
			if usesData(inst.op) {
				inst.data = addresses[inst.data]
			}
		}
	}
	p.data = data
}
