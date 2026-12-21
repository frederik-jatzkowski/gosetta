//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/tree"
	"log"
)

func main() {
	if err := inferredtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
