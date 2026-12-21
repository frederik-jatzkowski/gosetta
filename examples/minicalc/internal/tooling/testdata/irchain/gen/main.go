//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/annotated"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/checked"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/mapped"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/spliced"
	"log"
)

func main() {
	for _, generate := range []func() error{
		annotated.Spec().Generate,
		checked.Spec().Generate,
		mapped.Spec().Generate,
		spliced.Spec().Generate,
	} {
		if err := generate(); err != nil {
			log.Fatal(err)
		}
	}
}
