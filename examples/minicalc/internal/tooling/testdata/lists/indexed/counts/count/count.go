package count

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/indexed/counts/model"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/usegraph/model"
)

// Uses counts how often each binding is read.
//
//golean:opaque
func Uses(graph usegraphmodel.Graph) lean.List[countsmodel.Entry] {
	counts := make([]uint64, graph.Bindings().Size())
	for i := range graph.Uses().Size() {
		counts[graph.Uses().Get(i).Get()]++
	}
	var entries []countsmodel.Entry
	for i, count := range counts {
		entries = append(entries, countsmodel.Entry{Key: graph.Bindings().Get(uint(i)).Get().Key, Fact: count})
	}
	return lean.ListFromSlice(entries)
}
