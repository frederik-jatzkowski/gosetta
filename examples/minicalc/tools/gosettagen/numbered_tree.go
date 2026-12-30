//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/numbered/tree"
)

func main() {
	if err := numberedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
