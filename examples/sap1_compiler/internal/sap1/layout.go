package sap1

func successors(end terminator) []label {
	switch end.op {
	case halt:
		return nil
	case jump:
		return []label{end.taken}
	default:
		return []label{end.otherwise, end.taken}
	}
}

func layout(p *Program, followFallthrough bool) {
	byLabel := make(map[label]int, len(p.blocks))
	for i, block := range p.blocks {
		byLabel[block.label] = i
	}
	redirects := jumpRedirects(p.blocks, byLabel)
	entry := redirects[p.blocks[0].label]
	for i := range p.blocks {
		end := &p.blocks[i].end
		if end.op != halt {
			end.taken = redirects[end.taken]
			if end.op != jump {
				end.otherwise = redirects[end.otherwise]
			}
		}
	}

	reachable := make(map[label]bool, len(p.blocks))
	order := make([]block, 0, len(p.blocks))
	work := []label{entry}
	for len(work) > 0 {
		next := work[len(work)-1]
		work = work[:len(work)-1]
		if reachable[next] {
			continue
		}
		reachable[next] = true
		block := p.blocks[byLabel[next]]
		order = append(order, block)
		targets := successors(block.end)
		for i := len(targets) - 1; i >= 0; i-- {
			work = append(work, targets[i])
		}
	}
	if !followFallthrough {
		order = order[:1]
		for _, block := range p.blocks {
			if block.label != entry && reachable[block.label] {
				order = append(order, block)
			}
		}
	}
	p.blocks = order
	p.fallthroughs = true
}

// An empty jump cycle can be represented by one empty block jumping to itself.
func jumpRedirects(blocks []block, byLabel map[label]int) map[label]label {
	redirects := make(map[label]label, len(blocks))
	for _, block := range blocks {
		var path []label
		seen := make(map[label]bool)
		next := block.label
		for {
			if target, ok := redirects[next]; ok {
				next = target
				break
			}
			current := blocks[byLabel[next]]
			if seen[next] || len(current.code) != 0 || current.end.op != jump {
				break
			}
			seen[next] = true
			path = append(path, next)
			next = current.end.taken
		}
		redirects[next] = next
		for _, from := range path {
			redirects[from] = next
		}
	}
	return redirects
}
