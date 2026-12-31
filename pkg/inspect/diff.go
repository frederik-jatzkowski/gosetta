package inspect

import "slices"

type change int

const (
	same change = iota
	added
	removed
	modified // a scalar with another value
	within   // only something below the node changed
)

// diffNode is a node of the new tree, or a removed node of the old one.
type diffNode struct {
	*node
	change   change
	before   string // old value of a modified scalar
	children []*diffNode
}

// diffNodes compares two trees by the names of types and fields.
func diffNodes(old, new *node) *diffNode {
	if old.hash == new.hash {
		return whole(new, same)
	}
	if new.kind == scalar {
		return &diffNode{node: new, change: modified, before: old.text}
	}
	result := &diffNode{node: new, change: within}
	if new.kind == list {
		result.children = diffLists(old.children, new.children)
		return result
	}
	fields := map[string]*node{}
	for _, child := range old.children {
		fields[child.label] = child
	}
	for _, child := range new.children {
		previous := fields[child.label]
		delete(fields, child.label)
		result.children = append(result.children, pair(previous, child)...)
	}
	for _, child := range old.children {
		if fields[child.label] != nil {
			result.children = append(result.children, whole(child, removed))
		}
	}
	return result
}

// whole marks a node with everything below it.
func whole(n *node, change change) *diffNode {
	result := &diffNode{node: n, change: change}
	for _, child := range n.children {
		result.children = append(result.children, whole(child, change))
	}
	return result
}

func alike(a, b *node) bool { return a.kind == b.kind && a.typ == b.typ }

// pair compares two nodes in the same place. Either can be missing.
func pair(old, new *node) []*diffNode {
	switch {
	case old == nil:
		return []*diffNode{whole(new, added)}
	case new == nil:
		return []*diffNode{whole(old, removed)}
	case !alike(old, new):
		return []*diffNode{whole(old, removed), whole(new, added)}
	}
	return []*diffNode{diffNodes(old, new)}
}

// maxTable limits the comparison of two lists.
const maxTable = 4_000_000

func diffLists(old, new []*node) []*diffNode {
	var start, end []*diffNode
	for len(old) != 0 && len(new) != 0 && old[0].hash == new[0].hash {
		start = append(start, whole(new[0], same))
		old, new = old[1:], new[1:]
	}
	for len(old) != 0 && len(new) != 0 && old[len(old)-1].hash == new[len(new)-1].hash {
		end = append(end, whole(new[len(new)-1], same))
		old, new = old[:len(old)-1], new[:len(new)-1]
	}
	if len(old)*len(new) > maxTable || !shareItem(old, new) {
		start = append(start, diffGap(old, new)...)
	} else {
		start = append(start, diffLongest(old, new)...)
	}
	for i := len(end) - 1; i >= 0; i-- {
		start = append(start, end[i])
	}
	return start
}

func shareItem(old, new []*node) bool {
	hashes := map[uint64]bool{}
	for _, n := range old {
		hashes[n.hash] = true
	}
	return slices.ContainsFunc(new, func(n *node) bool { return hashes[n.hash] })
}

// diffLongest keeps the longest common subsequence of equal items.
func diffLongest(old, new []*node) []*diffNode {
	width := len(new) + 1
	lengths := make([]int32, (len(old)+1)*width)
	for i := len(old) - 1; i >= 0; i-- {
		for j := len(new) - 1; j >= 0; j-- {
			if old[i].hash == new[j].hash {
				lengths[i*width+j] = lengths[(i+1)*width+j+1] + 1
			} else {
				lengths[i*width+j] = max(lengths[(i+1)*width+j], lengths[i*width+j+1])
			}
		}
	}
	var result []*diffNode
	i, j, gapOld, gapNew := 0, 0, 0, 0
	for i < len(old) && j < len(new) {
		switch {
		case old[i].hash == new[j].hash:
			result = append(result, diffGap(old[gapOld:i], new[gapNew:j])...)
			result = append(result, whole(new[j], same))
			i, j = i+1, j+1
			gapOld, gapNew = i, j
		case lengths[(i+1)*width+j] >= lengths[i*width+j+1]:
			i++
		default:
			j++
		}
	}
	return append(result, diffGap(old[gapOld:], new[gapNew:])...)
}

// diffGap compares lists without common items in order.
func diffGap(old, new []*node) []*diffNode {
	var result []*diffNode
	if len(old) == len(new) {
		for i := range new {
			result = append(result, pair(old[i], new[i])...)
		}
		return result
	}
	for len(old) != 0 && len(new) != 0 {
		switch {
		case alike(old[0], new[0]):
			result = append(result, diffNodes(old[0], new[0]))
			old, new = old[1:], new[1:]
		case len(old) > len(new):
			result = append(result, whole(old[0], removed))
			old = old[1:]
		default:
			result = append(result, whole(new[0], added))
			new = new[1:]
		}
	}
	for _, n := range old {
		result = append(result, whole(n, removed))
	}
	for _, n := range new {
		result = append(result, whole(n, added))
	}
	return result
}
