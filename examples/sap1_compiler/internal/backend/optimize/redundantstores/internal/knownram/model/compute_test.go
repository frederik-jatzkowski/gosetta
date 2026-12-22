package knownrammodel

import (
	"slices"
	"testing"

	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/backend/optimize/redundantstores/internal/graph/model"
)

func TestCompute(t *testing.T) {
	entry := graphmodel.Point{Kind: graphmodel.PointEntry}
	zero := graphmodel.Point{Kind: graphmodel.PointImmediate}
	one := graphmodel.Point{Kind: graphmodel.PointImmediate, Value: 1}
	store := graphmodel.Point{Kind: graphmodel.PointStore}
	for _, tt := range []struct {
		name   string
		points []graphmodel.Point
		edges  [][]graphmodel.PointIndex
		want   []uint64
	}{
		{"startup initialization", []graphmodel.Point{zero, store}, [][]graphmodel.PointIndex{{1}, {}}, []uint64{1}},
		{"loop-invariant byte", []graphmodel.Point{zero, store}, [][]graphmodel.PointIndex{{1}, {0}}, []uint64{1}},
		{"join disagrees on RAM", []graphmodel.Point{entry, one, store, zero, store},
			[][]graphmodel.PointIndex{{1, 3}, {2}, {3}, {4}, {}}, nil},
		{"join disagrees on accumulator", []graphmodel.Point{entry, one, zero, store},
			[][]graphmodel.PointIndex{{1, 2}, {3}, {3}, {}}, nil},
		{"back edge changes RAM", []graphmodel.Point{zero, store, one, store},
			[][]graphmodel.PointIndex{{1}, {2}, {3}, {0}}, nil},
		{"arithmetic invalidates accumulator", []graphmodel.Point{zero, {Kind: graphmodel.PointArithmetic}, store},
			[][]graphmodel.PointIndex{{1}, {2}, {}}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			graph := graphmodel.EmptyGraph()
			graph.EntryData = graph.EntryData.Push(0)
			graph.CellsData = graph.CellsData.Push(graphmodel.Cell{})
			for i, point := range tt.points {
				point.ID = uint64(i)
				graph.PointsData = graph.PointsData.Push(point)
				var edges lean.Array[graphmodel.PointIndex]
				for _, target := range tt.edges[i] {
					edges = edges.Push(target)
				}
				graph.SuccessorData = graph.SuccessorData.Push(edges)
			}
			got := lean.FoldList(Compute(graph), []uint64(nil), func(entry Entry, keys []uint64) []uint64 {
				return append(keys, entry.Key)
			})
			if !slices.Equal(got, tt.want) {
				t.Fatalf("redundant stores = %v, want %v", got, tt.want)
			}
		})
	}
}
