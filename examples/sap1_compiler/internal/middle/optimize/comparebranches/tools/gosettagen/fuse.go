//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/sap1_compiler/internal/middle/optimize/comparebranches/internal/fuse"
)

func main() {
	if err := fuse.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
