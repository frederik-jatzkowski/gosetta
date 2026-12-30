//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/compiler"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/loop"
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/tooling/testdata/lists/abstract/maybe"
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
