//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/unreachableblocks"
	"log"
)

func main() {
	if err := unreachableblocks.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
