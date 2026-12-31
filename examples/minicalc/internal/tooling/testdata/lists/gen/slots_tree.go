//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/slots/tree"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/tickets/tree"
)

func main() {
	for _, generate := range []func() error{
		slotstree.Spec().Generate,
		ticketstree.Spec().Generate,
	} {
		if err := generate(); err != nil {
			log.Fatal(err)
		}
	}
}
