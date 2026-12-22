//go:build ignore

package main

import (
	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/unreachableblocks/internal/reachabilitypipeline"
	"log"
)

func main() {
	if err := reachabilitypipeline.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
