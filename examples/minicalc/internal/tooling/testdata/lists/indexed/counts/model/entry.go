package countsmodel

import "github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/bindings/model"

type Entry struct {
	Key  bindingsmodel.Key
	Fact uint64
}
