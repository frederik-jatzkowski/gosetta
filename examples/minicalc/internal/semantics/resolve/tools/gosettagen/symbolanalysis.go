//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/semantics/resolve/internal/symbolanalysis"
)

func main() {
	if err := symbolanalysis.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
