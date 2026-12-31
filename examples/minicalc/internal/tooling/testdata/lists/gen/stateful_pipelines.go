//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/loop"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/stateful/maybe"
)

func main() {
	for _, generate := range []func() error{
		maybe.Spec().Generate,
		loop.Spec().Generate,
		compiler.Spec().Generate,
	} {
		if err := generate(); err != nil {
			log.Fatal(err)
		}
	}
}
