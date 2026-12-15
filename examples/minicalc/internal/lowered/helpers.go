package lowered

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/symbols"
)

func loadSlot(key symbols.Key) ir.Op  { return ir.MakeLoad(key.ID) }
func storeSlot(key symbols.Key) ir.Op { return ir.MakeStore(key.ID) }
