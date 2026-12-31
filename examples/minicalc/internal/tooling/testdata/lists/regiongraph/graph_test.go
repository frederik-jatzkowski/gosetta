package regiongraph

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/build"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/regiongraph/model"
)

// TestNewGraphMeetsItsLaw checks the assumed law resolvesKeys on random graphs.
// It also checks the order of the entries and that only invalid graphs fail.
func TestNewGraphMeetsItsLaw(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	valid, invalid := 0, 0
	for range 20_000 {
		in := randomInput(random)
		result := NewGraph(GraphInput{
			Regions: lean.ListFromSlice(in.regions), Blocks: lean.ListFromSlice(in.blocks),
			Contains: lean.ListFromSlice(in.contains), Successor: lean.ListFromSlice(in.successor),
			Entry: lean.ListFromSlice(in.entry),
		})
		if err := in.problem(); err != "" {
			invalid++
			if got := message(result); got != err {
				t.Fatalf("got message %q, want %q for %+v", got, err, in)
			}
			continue
		}
		valid++
		if result.IsErr() {
			t.Fatalf("valid graph failed with %q: %+v", message(result), in)
		}
		graph := result.Value().UnwrapOr(Graph{})
		equal(t, values(graph.Regions()), in.regions)
		equal(t, values(graph.Blocks()), in.blocks)
		if graph.ContainsData.Size() != uint(len(in.regions)) || graph.SuccessorData.Size() != uint(len(in.blocks)) {
			t.Fatalf("wrong number of rows for %+v", in)
		}
		for i, region := range in.regions {
			var got, want []regiongraphmodel.BlockID
			for _, index := range values(graph.ContainsFrom(RegionIndex(i)).UnwrapOr(lean.Array[BlockIndex]{})) {
				got = append(got, in.blocks[index].ID)
			}
			for _, edge := range in.contains {
				if edge.From == region.Name {
					want = append(want, edge.To)
				}
			}
			equal(t, got, want)
		}
		for i, block := range in.blocks {
			var got, want []regiongraphmodel.BlockID
			for _, index := range values(graph.SuccessorFrom(BlockIndex(i)).UnwrapOr(lean.Array[BlockIndex]{})) {
				got = append(got, in.blocks[index].ID)
			}
			for _, edge := range in.successor {
				if edge.From == block.ID {
					want = append(want, edge.To)
				}
			}
			equal(t, got, want)
		}
		var entry []regiongraphmodel.BlockID
		for _, index := range values(graph.Entry()) {
			entry = append(entry, in.blocks[index].ID)
		}
		equal(t, entry, in.entry)
	}
	if valid < 1000 || invalid < 1000 {
		t.Fatalf("got %d valid and %d invalid graphs", valid, invalid)
	}
}

type input struct {
	regions   []Region
	blocks    []Block
	contains  []ContainsEdge
	successor []SuccessorEdge
	entry     []regiongraphmodel.BlockID
}

// problem returns the first expected message, or "" for a valid graph.
func (in input) problem() string {
	regions, blocks := []regiongraphmodel.Name{}, []regiongraphmodel.BlockID{}
	for _, region := range in.regions {
		if slices.Contains(regions, region.Name) {
			return fmt.Sprintf("duplicate Region key %v", region.Name)
		}
		regions = append(regions, region.Name)
	}
	for _, block := range in.blocks {
		if slices.Contains(blocks, block.ID) {
			return fmt.Sprintf("duplicate Block key %v", block.ID)
		}
		blocks = append(blocks, block.ID)
	}
	for _, edge := range in.contains {
		if !slices.Contains(regions, edge.From) {
			return fmt.Sprintf("Contains source key %v is undeclared", edge.From)
		}
		if !slices.Contains(blocks, edge.To) {
			return fmt.Sprintf("Contains target key %v is undeclared", edge.To)
		}
	}
	for _, edge := range in.successor {
		if !slices.Contains(blocks, edge.From) {
			return fmt.Sprintf("Successor source key %v is undeclared", edge.From)
		}
		if !slices.Contains(blocks, edge.To) {
			return fmt.Sprintf("Successor target key %v is undeclared", edge.To)
		}
	}
	for _, key := range in.entry {
		if !slices.Contains(blocks, key) {
			return fmt.Sprintf("Entry root key %v is undeclared", key)
		}
	}
	return ""
}

func randomInput(random *rand.Rand) input {
	name := func() regiongraphmodel.Name { return regiongraphmodel.Name(rune('a' + random.IntN(4))) }
	id := func() regiongraphmodel.BlockID { return regiongraphmodel.BlockID(10 * random.IntN(5)) }
	var in input
	for _, i := range random.Perm(4)[:random.IntN(5)] {
		in.regions = append(in.regions, Region{Name: regiongraphmodel.Name(rune('a' + i))})
	}
	for _, i := range random.Perm(5)[:random.IntN(6)] {
		in.blocks = append(in.blocks, Block{ID: regiongraphmodel.BlockID(10 * i), Weight: random.Int64()})
	}
	if random.IntN(8) == 0 {
		in.regions = append(in.regions, Region{Name: name()})
	}
	if random.IntN(8) == 0 {
		in.blocks = append(in.blocks, Block{ID: id(), Weight: random.Int64()})
	}
	for range random.IntN(5) {
		in.contains = append(in.contains, ContainsEdge{From: name(), To: id()})
	}
	for range random.IntN(6) {
		in.successor = append(in.successor, SuccessorEdge{From: id(), To: id()})
	}
	for range random.IntN(3) {
		in.entry = append(in.entry, id())
	}
	return in
}

func message(result lean.Result[Graph, build.Diagnostics]) string {
	return lean.FoldList(result.Error().UnwrapOr(build.Diagnostics{}), "", func(item build.Diagnostic, all string) string {
		return all + item.Message
	})
}

func values[T any](items lean.Array[T]) []T {
	var zero T
	var result []T
	for i := range items.Size() {
		result = append(result, items.Get(i).UnwrapOr(zero))
	}
	return result
}

func equal[T comparable](t *testing.T, got, want []T) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
