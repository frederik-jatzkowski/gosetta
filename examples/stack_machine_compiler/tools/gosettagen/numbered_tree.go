//go:build ignore

package main

import (
	"log"

	"github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/numbered/tree"
)

func main() {
	if err := numberedtree.Spec().Generate(); err != nil {
		log.Fatal(err)
	}
}
