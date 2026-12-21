//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/analysis/deadcode/internal/defgraph"
)

func main() {
	if err := defgraph.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
