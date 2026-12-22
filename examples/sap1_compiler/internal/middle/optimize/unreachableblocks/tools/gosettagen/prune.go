//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/unreachableblocks/internal/prune"
	"log"
)

func main() {
	if err := prune.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
