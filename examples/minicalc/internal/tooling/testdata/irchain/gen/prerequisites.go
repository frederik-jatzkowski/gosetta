//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/bindings"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/irchain/fromsource"
	"log"
)

func main() {
	for _, generate := range []func() error{
		fromsource.Spec().Generate,
		bindings.Spec().Generate,
	} {
		if err := generate(); err != nil {
			log.Fatal(err)
		}
	}
}
