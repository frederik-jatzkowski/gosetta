package diagnosticstest

import (
	"github.com/frederik-jatzkowski/go-lean/pkg/lean"
)

func First[D any](items lean.List[D]) D {
	var zero D
	return lean.FoldListUntil(items, zero, func(item D, _ D) lean.FoldControl[D] {
		return lean.FoldControl[D]{State: item, Stop: true}
	}).State
}
